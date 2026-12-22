package backup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/state"
)

// ProjectNameReader is the published effective-name lookup (internal/identity
// implements it). The backup feature is a mutating operation, so it resolves
// the same name read-only instead of allocating a new one.
type ProjectNameReader interface {
	ReadProjectName(ctx context.Context, target core.Target) (string, error)
}

// Config are the shared services this feature consumes.
type Config struct {
	Backend data.Backend
	Names   ProjectNameReader
	Locks   state.Locker
	Clock   core.Clock
	Tool    Tool
	PID     int
	// Space checks free bytes on the output filesystem before an image save.
	// nil uses the host `df` implementation.
	Space SpaceChecker
}

// Controller owns the backup operation and the shared discovery used by plan,
// interactive selection and later tickets.
type Controller struct {
	cfg Config

	wizardMu         sync.Mutex
	wizardCacheValue *wizardPreviewCache
}

// New builds the controller. A nil clock uses the system clock; a zero PID is
// replaced by the process id.
func New(cfg Config) *Controller {
	if cfg.Clock == nil {
		cfg.Clock = core.SystemClock{}
	}
	if cfg.PID == 0 {
		cfg.PID = os.Getpid()
	}
	return &Controller{cfg: cfg}
}

// Report is the machine-readable data under data.backup.
type Report struct {
	ProjectName      string           `json:"project_name"`
	OutputDir        string           `json:"output_dir"`
	Sources          []Source         `json:"sources"`
	AffectedServices []string         `json:"affected_services"`
	RunningBefore    []string         `json:"running_before"`
	Stopped          []string         `json:"stopped"`
	Restarted        []string         `json:"restarted"`
	Artifacts        []ArtifactReport `json:"artifacts"`
	// TotalBytes is the sum of every artifact's payload plus its manifest, so
	// one number answers "how big was this backup". ImageCount counts the
	// published image artifacts, which carry no entries.
	TotalBytes    int64    `json:"total_bytes"`
	ImageCount    int      `json:"image_count"`
	SensitiveData bool     `json:"sensitive_data"`
	Notices       []string `json:"notices"`
}

// Payload is the feature payload. JSON consumers read data.backup.
type Payload struct {
	Backup Report `json:"backup"`
}

// ArtifactReport describes one published backup.
type ArtifactReport struct {
	Source            Source `json:"source"`
	Path              string `json:"path"`
	ManifestPath      string `json:"manifest_path"`
	SizeBytes         int64  `json:"size_bytes"`
	ArtifactSizeBytes int64  `json:"artifact_size_bytes"`
	SHA256            string `json:"sha256"`
	Entries           int    `json:"entries"`
	Complete          bool   `json:"complete"`
}

// Run implements the backup command. It validates the output location, takes
// the stack lock, identifies the stack, refuses unsafe consumers, stops only
// the running services that consume the selected volumes, archives each
// volume through the root helper, extracts and verifies the archive, writes
// the completion manifest last, publishes atomically, and then starts only the
// services it stopped. No part of this is bypassed on failure.
func (c *Controller) Run(ctx context.Context, in core.Invocation) (payload any, err error) {
	if c.cfg.Backend == nil || c.cfg.Names == nil || c.cfg.Locks == nil {
		return nil, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(msgNoBackend),
			NextActions: []string{text(msgNoBackendAction)},
		})
	}
	clock := c.cfg.Clock
	if in.Clock != nil {
		clock = in.Clock
	}
	redact := func(text string) string {
		return c.cfg.Backend.Redact(ctx, in.Target, text)
	}

	// 1. Resolve the user-chosen output path before anything is stopped. The
	// directory is not created yet: bind containment must be checked first so
	// dcraft never writes the backup store inside a source folder.
	var outputPlan string
	err = core.RunStage(in.Reporter, "output", text(msgStageOutput), func() error {
		cwd, cwdErr := os.Getwd()
		if cwdErr != nil {
			return outputError(cwdErr)
		}
		dir, dirErr := ResolveOutputPath(in.Option("output"), cwd)
		if dirErr != nil {
			return outputError(dirErr)
		}
		outputPlan = dir
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 2. Coordinate with the same per-stack lock used by up/stop/down/restart.
	var lock *state.StackLock
	err = core.RunStage(in.Reporter, "coordinate", text(msgStageCoordinate), func() error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		acquired, lockErr := c.cfg.Locks.AcquireStackLock(ctx, in.Target, state.LockHolder{
			Action: "backup", PID: c.cfg.PID, StartedAt: clock.Now(),
		})
		if lockErr == nil {
			lock = acquired
			return nil
		}
		var busy *state.BusyError
		if errors.As(lockErr, &busy) {
			return busyError(busy)
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return core.FailCause(lockErr, stateError(lockErr))
	})
	if err != nil {
		return nil, err
	}
	defer func() { _ = lock.Release() }()

	// 3. Identify the same stack status/lifecycle use and pin it on every call.
	target := in.Target
	var projectName string
	err = core.RunStage(in.Reporter, "resolve_project", text(msgStageResolve), func() error {
		name, nameErr := c.effectiveName(ctx, target)
		if nameErr != nil {
			return nameErr
		}
		projectName = name
		target.ProjectName = name
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 4. Discover data sources, observed states and the user's selection. Image
	// sources are opt-in and are read only when the caller asked for one, so a
	// volume or bind backup never depends on image discovery.
	var discovery Discovery
	var selected []data.DataSource
	err = core.RunStage(in.Reporter, "discover", text(msgStageDiscover), func() error {
		d, dErr := Discover(ctx, c.cfg.Backend, target, projectName)
		if dErr != nil {
			return dErr
		}
		if len(in.OptionList("image")) > 0 {
			if imageErr := d.DiscoverImages(ctx, c.cfg.Backend); imageErr != nil {
				return imageInspectError(imageErr)
			}
		}
		discovery = d
		sources, sErr := d.SelectAll(in.OptionList("volume"), in.OptionList("bind"), in.OptionList("image"))
		if sErr != nil {
			return selectionError(sErr, d.Sources)
		}
		selected = sources
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 5. Re-resolve immediately before any stop. A plan or interactive preview
	// is only advisory; a changed volume, bind folder or image identity must
	// never be archived or attributed to the stack the user saw.
	err = core.RunStage(in.Reporter, "recheck_selection", text(msgStageRecheck), func() error {
		fresh, freshErr := Discover(ctx, c.cfg.Backend, target, projectName)
		if freshErr != nil {
			return freshErr
		}
		if len(in.OptionList("image")) > 0 {
			if imageErr := fresh.DiscoverImages(ctx, c.cfg.Backend); imageErr != nil {
				return imageInspectError(imageErr)
			}
		}
		freshSelected, selectErr := fresh.SelectAll(in.OptionList("volume"), in.OptionList("bind"), in.OptionList("image"))
		if selectErr != nil {
			return selectionError(selectErr, fresh.Sources)
		}
		if !sameSelection(selected, freshSelected) {
			return selectionChangedError(selected, freshSelected)
		}
		discovery = fresh
		selected = freshSelected
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 5.1 Validate host folders and prove the output location does not lie
	// inside a selected source. The output directory is created only after the
	// containment check, still before any service is stopped.
	var outputDir string
	err = core.RunStage(in.Reporter, "check_paths", text(msgStageCheckPaths), func() error {
		cwd, cwdErr := os.Getwd()
		if cwdErr != nil {
			return outputError(cwdErr)
		}
		if bindErr := CheckBindSources(selected, outputPlan); bindErr != nil {
			return bindSelectionError(bindErr)
		}
		dir, dirErr := ValidateOutputDir(outputPlan, cwd)
		if dirErr != nil {
			return outputError(dirErr)
		}
		outputDir = dir
		// Recheck after creation with the final symlink-resolved path.
		if bindErr := CheckBindSources(selected, outputDir); bindErr != nil {
			return bindSelectionError(bindErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 5.2 Free-space preflight. Image payloads are sized from the inspected
	// image, so a huge save fails here instead of midway through the run. It
	// reads the output filesystem only and touches no source.
	err = core.RunStage(in.Reporter, "preflight_space", text(msgStageSpace), func() error {
		return c.checkImageSpace(ctx, selected, outputDir)
	})
	if err != nil {
		return nil, err
	}

	// Services that consume volumes or bind folders. Image sources never
	// justify a stop: docker save is read-only, so an image-only run leaves the
	// stack running and a mixed run keeps the existing volume/bind rules.
	consumerSources := dataSourcesOfKind(selected, data.KindVolume, data.KindBind)
	affected := discovery.AffectedServices(consumerSources)
	running := discovery.RunningAmong(affected)

	// 6. Refuse anything that cannot be stopped or restored safely. Image
	// sources have no volume or host path, so they are excluded from the
	// consumer query instead of being mistaken for a volume.
	err = core.RunStage(in.Reporter, "inspect_consumers", text(msgStageConsumers), func() error {
		report, cErr := discovery.CheckConsumers(ctx, c.cfg.Backend, consumerSources)
		if cErr != nil {
			return cErr
		}
		if len(report.Outside) > 0 {
			return outsideConsumerError(report.Outside)
		}
		if paused := discovery.ServicesInState(affected, "paused"); len(paused) > 0 {
			return pausedServiceError(paused)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	stopped := []string{}
	restarted := []string{}
	artifacts := []ArtifactReport{}
	restored := false
	restore := func() error {
		if restored || len(stopped) == 0 {
			restored = true
			return nil
		}
		restored = true
		return c.restoreState(ctx, in, target, stopped, artifacts, &restarted)
	}
	// Every failure path returns through this defer, so a panic or an early
	// error still restores the services this operation stopped.
	defer func() {
		if restored || len(stopped) == 0 {
			return
		}
		if restoreErr := restore(); restoreErr != nil {
			err = mergeErrors(err, restoreErr)
		}
	}()

	// 7. Archive images first. docker save does not stop a container, so this is
	// safe before the volume/bind stop and is skipped entirely by an
	// image-only run's no-stop rule.
	for _, src := range dataSourcesOfKind(selected, data.KindImage) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		artifact, archiveErr := c.archiveImage(ctx, in, target, outputDir, src, projectName, affected, running, clock)
		if archiveErr != nil {
			return nil, annotatePublished(archiveErr, artifacts)
		}
		artifacts = append(artifacts, artifact)
	}

	// 8. Stop only the affected services that were running.
	if len(running) > 0 {
		stopped = append(stopped, running...)
		err = core.RunStage(in.Reporter, "stop_consumers", text(msgStageStop), func() error {
			res, stopErr := c.cfg.Backend.StopServices(ctx, target, running)
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			if stopErr != nil {
				return stopError(errors.New(redact(stopErr.Error())), redact(res.Output))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	// 9. Archive each selected volume or bind folder. One failure stops the run;
	// earlier published artifacts are kept and named in the failure.
	for _, src := range dataSourcesOfKind(selected, data.KindVolume, data.KindBind) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		artifact, archiveErr := c.archiveOne(ctx, in, target, outputDir, src, projectName, affected, running, stopped, clock)
		if archiveErr != nil {
			return nil, annotatePublished(archiveErr, artifacts)
		}
		artifacts = append(artifacts, artifact)
	}

	// 10. Restore only the services this operation stopped.
	if restoreErr := restore(); restoreErr != nil {
		return nil, restoreErr
	}

	sources := make([]Source, 0, len(selected))
	for _, src := range selected {
		sources = append(sources, SourceFrom(src, projectName, target.Environment, target.ProjectDir))
	}
	var anyVolume, anyBind, anyImage bool
	for _, src := range selected {
		switch src.Kind {
		case data.KindBind:
			anyBind = true
		case data.KindImage:
			anyImage = true
		default:
			anyVolume = true
		}
	}
	notices := []string{}
	if anyVolume {
		notices = append(notices, text(msgHelperImageNotice, c.cfg.Backend.HelperImage()))
	}
	if anyBind {
		notices = append(notices, text(msgBindHostArchiveNotice))
	}
	if anyImage {
		notices = append(notices, text(msgImageNoStopNotice), text(msgImageNoBuildNotice))
	}
	notices = append(notices, text(msgSensitiveNotice))
	if anyVolume {
		notices = append(notices, text(msgOwnershipNote))
	}
	if anyBind {
		notices = append(notices, text(msgBindOwnershipNote))
	}
	if anyImage {
		notices = append(notices, text(msgImageOwnershipNote))
	}
	notices = append(notices, text(msgExcludedNotice), text(msgNoAutoDeleteNote))
	if len(stopped) == 0 {
		notices = append(notices, text(msgStoppedOnlyOurs))
	}
	return Payload{Backup: Report{
		ProjectName:      projectName,
		OutputDir:        outputDir,
		Sources:          sources,
		AffectedServices: affected,
		RunningBefore:    running,
		Stopped:          stopped,
		Restarted:        restarted,
		Artifacts:        artifacts,
		TotalBytes:       totalArtifactBytes(artifacts),
		ImageCount:       imageArtifactCount(artifacts),
		SensitiveData:    true,
		Notices:          notices,
	}}, nil
}

// Plan implements core.Planner. It performs the same read-only discovery and
// refuses the same unsafe consumers, but creates no directory, takes no lock
// and changes nothing.
func (c *Controller) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	if c.cfg.Backend == nil || c.cfg.Names == nil {
		return core.Plan{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(msgNoBackend),
			NextActions: []string{text(msgNoBackendAction)},
		})
	}
	cwd, err := os.Getwd()
	if err != nil {
		return core.Plan{}, outputError(err)
	}
	outputDir, exists, err := resolveOutputDir(in.Option("output"), cwd)
	if err != nil {
		return core.Plan{}, outputError(err)
	}

	target := in.Target
	name, err := c.effectiveName(ctx, target)
	if err != nil {
		return core.Plan{}, err
	}
	target.ProjectName = name

	discovery, err := Discover(ctx, c.cfg.Backend, target, name)
	if err != nil {
		return core.Plan{}, err
	}
	if len(in.OptionList("image")) > 0 {
		if imageErr := discovery.DiscoverImages(ctx, c.cfg.Backend); imageErr != nil {
			return core.Plan{}, imageInspectError(imageErr)
		}
	}
	selected, err := discovery.SelectAll(in.OptionList("volume"), in.OptionList("bind"), in.OptionList("image"))
	if err != nil {
		return core.Plan{}, selectionError(err, discovery.Sources)
	}
	if err := CheckBindSources(selected, outputDir); err != nil {
		return core.Plan{}, bindSelectionError(err)
	}
	consumerSources := dataSourcesOfKind(selected, data.KindVolume, data.KindBind)
	report, err := discovery.CheckConsumers(ctx, c.cfg.Backend, consumerSources)
	if err != nil {
		return core.Plan{}, err
	}
	if len(report.Outside) > 0 {
		return core.Plan{}, outsideConsumerError(report.Outside)
	}
	// Only volume and bind consumers are stopped; an image save is read-only.
	affected := discovery.AffectedServices(consumerSources)
	if paused := discovery.ServicesInState(affected, "paused"); len(paused) > 0 {
		return core.Plan{}, pausedServiceError(paused)
	}
	running := discovery.RunningAmong(affected)
	stoppedAlready := difference(affected, running)

	var b strings.Builder
	b.WriteString(text(msgPlanHeader))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s\n", text(msgPlanProject, name))
	fmt.Fprintf(&b, "%s\n", text(msgPlanOutput, outputDir))
	b.WriteString(text(msgPlanFormat))
	b.WriteString("\n\n")
	b.WriteString(text(msgPlanSources))
	b.WriteString("\n")
	for _, src := range selected {
		fmt.Fprintf(&b, "  - %s\n", DescribeSource(src))
	}
	var anyVolume, anyBind, anyImage bool
	for _, src := range selected {
		switch src.Kind {
		case data.KindBind:
			anyBind = true
		case data.KindImage:
			anyImage = true
		default:
			anyVolume = true
		}
	}
	if anyBind {
		b.WriteString(text(msgPlanSharedNone))
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "%s\n", text(msgPlanServices, joinOrNone(affected)))
	fmt.Fprintf(&b, "%s\n", text(msgPlanRunning, joinOrNone(running)))
	fmt.Fprintf(&b, "%s\n", text(msgPlanStopped, joinOrNone(stoppedAlready)))
	if anyVolume {
		fmt.Fprintf(&b, "%s\n", text(msgPlanHelper, c.cfg.Backend.HelperImage()))
	}
	if anyBind {
		b.WriteString(text(msgPlanHostTar))
		b.WriteString("\n")
		b.WriteString(text(msgPlanBindOwnership))
		b.WriteString("\n")
	}
	if anyImage {
		b.WriteString(text(msgImagePlanLine))
		b.WriteString("\n")
	}
	b.WriteString(planStepLine(anyVolume, anyBind, anyImage))
	b.WriteString("\n")
	b.WriteString(text(msgPlanLock))
	b.WriteString("\n")
	if exists {
		b.WriteString(text(msgPlanOutputExists))
	} else {
		b.WriteString(text(msgPlanCreateDir))
	}
	b.WriteString("\n")
	b.WriteString(text(msgPlanSensitive))
	b.WriteString("\n")
	b.WriteString(text(msgPlanNoAutoDelete))
	return core.Plan{Text: i18n.Raw(b.String())}, nil
}

// totalArtifactBytes is the backup's on-disk size: every payload plus its
// manifest.
func totalArtifactBytes(artifacts []ArtifactReport) int64 {
	var total int64
	for _, art := range artifacts {
		total += art.ArtifactSizeBytes
	}
	return total
}

// imageArtifactCount is the number of published image artifacts.
func imageArtifactCount(artifacts []ArtifactReport) int {
	count := 0
	for _, art := range artifacts {
		if art.Source.Kind == data.KindImage {
			count++
		}
	}
	return count
}

// planStepLine states the stages this selection will pass through. An
// image-only run stops nothing, so it must not print the stop step; a mixed
// run saves the image before the volume/bind stop.
func planStepLine(hasVolume, hasBind, hasImage bool) string {
	switch {
	case hasImage && !hasVolume && !hasBind:
		return text(msgPlanStepImageOnly)
	case hasImage:
		return text(msgPlanStopStep)
	default:
		return text(msgPlanStepNoStop)
	}
}

func (c *Controller) effectiveName(ctx context.Context, target core.Target) (string, error) {
	name, err := c.cfg.Names.ReadProjectName(ctx, target)
	if err != nil {
		return "", identityError(err)
	}
	name = strings.TrimSpace(name)
	if name != "" {
		return name, nil
	}
	name, err = c.cfg.Backend.ProjectName(ctx, target)
	if err != nil {
		return "", err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", core.Fail(core.Diagnostic{
			Category:    core.CategoryBackupFailed,
			Severity:    core.SeverityError,
			Message:     text(msgIdentityFailed),
			NextActions: []string{text(msgIdentityFailedAction)},
		})
	}
	return name, nil
}

func (c *Controller) archiveOne(ctx context.Context, in core.Invocation, target core.Target, outputDir string, src data.DataSource, projectName string, affected, running, stopped []string, clock core.Clock) (ArtifactReport, error) {
	redact := func(text string) string {
		return c.cfg.Backend.Redact(ctx, target, text)
	}
	base := ArtifactName(SourceFrom(src, projectName, target.Environment, target.ProjectDir), clock.Now())
	final, err := UniqueArtifactPath(outputDir, base)
	if err != nil {
		return ArtifactReport{}, outputError(err)
	}
	partial := final + PartialSuffix
	if err := os.Mkdir(partial, 0o700); err != nil {
		return ArtifactReport{}, archiveFailure("", err, partial)
	}
	cleanup := func() string {
		if removeErr := os.RemoveAll(partial); removeErr != nil {
			return fmt.Sprintf(text(msgPartialLocation)+" ("+text(msgPartialKept)+")", partial)
		}
		return text(msgPartialCleaned)
	}

	archiveTitle := text(msgStageArchive) + ": " + src.Key
	if src.Kind == data.KindBind {
		archiveTitle = text(msgStageArchiveBind) + ": " + src.Name
	}
	err = core.RunStage(in.Reporter, "archive", archiveTitle, func() error {
		var archiveErr error
		var output string
		if src.Kind == data.KindBind {
			archiveErr = ArchiveHostDir(ctx, src.Name, filepath.Join(partial, DataFile))
		} else {
			var res data.OpResult
			res, archiveErr = c.cfg.Backend.ArchiveVolume(ctx, target, src.Name, partial)
			output = res.Output
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if archiveErr != nil {
			if src.Kind == data.KindBind {
				return bindArchiveError(errors.New(redact(archiveErr.Error())), partial)
			}
			return archiveFailure(redact(output), errors.New(redact(archiveErr.Error())), partial)
		}
		return nil
	})
	if err != nil {
		return ArtifactReport{}, decoratePartial(err, cleanup())
	}

	var manifest Manifest
	var size int64
	var sum string
	err = core.RunStage(in.Reporter, "verify_archive", text(msgStageVerifyArchive), func() error {
		inspected, inspectErr := InspectArchive(filepath.Join(partial, DataFile))
		if inspectErr != nil {
			return integrityError(errors.New(redact(inspectErr.Error())), partial)
		}
		var hashErr error
		size, sum, hashErr = fileSHA256(filepath.Join(partial, DataFile))
		if hashErr != nil {
			return integrityError(errors.New(redact(hashErr.Error())), partial)
		}
		if syncErr := syncFile(filepath.Join(partial, DataFile)); syncErr != nil {
			return archiveFailure("", syncErr, partial)
		}
		ownershipNote := text(msgOwnershipNote)
		if src.Kind == data.KindBind {
			ownershipNote = text(msgBindOwnershipNote)
		}
		manifest = Manifest{
			Schema:        Schema,
			FormatVersion: FormatVersion,
			// The completion marker is written only after the artifact is
			// published. A partial directory is never marked complete.
			Complete:  false,
			CreatedAt: clock.Now().UTC(),
			Tool:      c.cfg.Tool,
			Source:    SourceFrom(src, projectName, target.Environment, target.ProjectDir),
			Stack: StackState{
				ProjectName:      projectName,
				Services:         append([]string{}, affected...),
				RunningBefore:    append([]string{}, running...),
				StoppedForBackup: append([]string{}, stopped...),
			},
			Data: ArchiveInfo{
				File: DataFile, Format: DataFormatTarGz, SizeBytes: size, SHA256: sum,
			},
			Entries:       inspected.Entries,
			Totals:        inspected.Totals,
			Sensitive:     true,
			OwnershipNote: ownershipNote,
		}
		if writeErr := WriteManifest(partial, manifest); writeErr != nil {
			return archiveFailure("", writeErr, partial)
		}
		if syncErr := syncDir(partial); syncErr != nil {
			return archiveFailure("", syncErr, partial)
		}
		return nil
	})
	if err != nil {
		return ArtifactReport{}, decoratePartial(err, cleanup())
	}

	published := false
	err = core.RunStage(in.Reporter, "publish", text(msgStagePublish), func() error {
		if _, statErr := os.Lstat(final); statErr == nil {
			return outputError(fmt.Errorf("%w: %s already exists", ErrOutputInvalid, final))
		}
		if renameErr := os.Rename(partial, final); renameErr != nil {
			return core.FailCause(renameErr, core.Diagnostic{
				Category:    core.CategoryBackupFailed,
				Severity:    core.SeverityError,
				Message:     text(msgPublishFailed),
				Detail:      fmt.Sprintf("%s\n%s", renameErr.Error(), text(msgPartialLocation, partial)),
				NextActions: []string{text(msgPublishFailedAction)},
			})
		}
		published = true
		if syncErr := syncDir(outputDir); syncErr != nil {
			return core.FailCause(syncErr, core.Diagnostic{
				Category:    core.CategoryBackupFailed,
				Severity:    core.SeverityError,
				Message:     text(msgPublishFailed),
				Detail:      fmt.Sprintf("%s\n%s", syncErr.Error(), text(msgPartialLocation, final)),
				NextActions: []string{text(msgPublishFailedAction)},
			})
		}
		return nil
	})
	if err != nil {
		if published {
			return ArtifactReport{}, decoratePublished(err, final)
		}
		return ArtifactReport{}, decoratePartial(err, cleanup())
	}

	// Write the completion marker last, in the final location, then re-verify.
	// A failure here demotes the artifact back to `.partial` so it can never be
	// mistaken for a complete backup.
	err = core.RunStage(in.Reporter, "complete", text(msgStageComplete), func() error {
		manifest.Complete = true
		if writeErr := WriteManifest(final, manifest); writeErr != nil {
			return invalidatePublished(final, writeErr)
		}
		if syncErr := syncDir(final); syncErr != nil {
			return invalidatePublished(final, syncErr)
		}
		if _, verifyErr := Verify(final); verifyErr != nil {
			return invalidatePublished(final, errors.New(redact(verifyErr.Error())))
		}
		return nil
	})
	if err != nil {
		return ArtifactReport{}, err
	}

	artifactSize := size
	if info, statErr := os.Stat(filepath.Join(final, ManifestFile)); statErr == nil {
		artifactSize += info.Size()
	}
	return ArtifactReport{
		Source:            manifest.Source,
		Path:              final,
		ManifestPath:      filepath.Join(final, ManifestFile),
		SizeBytes:         size,
		ArtifactSizeBytes: artifactSize,
		SHA256:            sum,
		Entries:           manifest.Totals.Entries,
		Complete:          true,
	}, nil
}

// dataSourcesOfKind keeps only the named kinds, preserving the selection order.
func dataSourcesOfKind(sources []data.DataSource, kinds ...data.Kind) []data.DataSource {
	var out []data.DataSource
	for _, src := range sources {
		for _, kind := range kinds {
			if src.Kind == kind {
				out = append(out, src)
				break
			}
		}
	}
	return out
}

// checkImageSpace proves the output filesystem can hold every selected image
// payload before the first byte is written. It reads only the output location;
// an unreadable filesystem is skipped instead of failing a legitimate backup.
func (c *Controller) checkImageSpace(ctx context.Context, selected []data.DataSource, outputDir string) error {
	images := dataSourcesOfKind(selected, data.KindImage)
	if len(images) == 0 || strings.TrimSpace(outputDir) == "" {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var needed int64
	for _, src := range images {
		bytes := src.ImageBytes
		if bytes <= 0 && src.ImageID != "" {
			// Discovery may not have inspected this image; do it now so the
			// check uses the real payload size instead of an assumption.
			info, err := c.cfg.Backend.InspectImage(ctx, src.ImageID)
			if err != nil {
				return imageInspectError(err)
			}
			bytes = info.Bytes
		}
		if bytes <= 0 {
			continue
		}
		needed += requiredImageSpace(bytes)
	}
	if needed == 0 {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	checker := c.cfg.Space
	if checker == nil {
		checker = DiskSpace{}
	}
	available, err := checker.AvailableBytes(ctx, outputDir)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		// A canceled check must stop the run; a timeout or other df failure is
		// still skipped like an unreadable filesystem.
		if errors.Is(err, context.Canceled) {
			return err
		}
		return nil
	}
	if available < needed {
		return imageSpaceError(needed, available)
	}
	return nil
}

func imageSpaceError(needed, available int64) error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryBackupImageSpace,
		Severity:    core.SeverityError,
		Message:     text(msgImageSpaceInsufficient),
		Detail:      text(msgImageSpaceDetail, needed, available),
		NextActions: []string{text(msgImageSpaceAction)},
	})
}

// imageInspectError keeps the backend's own diagnostic when it has one and
// otherwise wraps a read-only image discovery/inspection failure, so a missing
// image never becomes a volume or bind error.
func imageInspectError(err error) error {
	if err == nil {
		return nil
	}
	var ce *core.Error
	if errors.As(err, &ce) {
		return err
	}
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryBackupImageFailed,
		Severity:    core.SeverityError,
		Message:     text(msgImageInspectFailed),
		Detail:      err.Error(),
		NextActions: []string{text(msgImageInspectFailedAct)},
	})
}

// archiveImage writes one image artifact. The `docker save` stream goes into
// `<name>.partial/image.tar`; BuildImageArtifact records size/SHA-256 and
// writes the completion marker last; then the directory is renamed into its
// final name and re-verified. The stack is never stopped by this path.
func (c *Controller) archiveImage(ctx context.Context, in core.Invocation, target core.Target, outputDir string, src data.DataSource, projectName string, affected, running []string, clock core.Clock) (ArtifactReport, error) {
	redact := func(text string) string {
		return c.cfg.Backend.Redact(ctx, target, text)
	}
	source := SourceFrom(src, projectName, target.Environment, target.ProjectDir)
	base := ArtifactName(source, clock.Now())
	final, err := UniqueArtifactPath(outputDir, base)
	if err != nil {
		return ArtifactReport{}, outputError(err)
	}
	partial := final + PartialSuffix
	if err := os.Mkdir(partial, 0o700); err != nil {
		return ArtifactReport{}, archiveFailure("", err, partial)
	}
	cleanup := func() string {
		if removeErr := os.RemoveAll(partial); removeErr != nil {
			return fmt.Sprintf(text(msgPartialLocation)+" ("+text(msgPartialKept)+")", partial)
		}
		return text(msgPartialCleaned)
	}

	ref := src.ImageID
	if ref == "" && len(src.ImageRefs) > 0 {
		ref = src.ImageRefs[0]
	}
	err = core.RunStage(in.Reporter, "archive", text(msgStageArchiveImage)+": "+src.Key, func() error {
		res, saveErr := c.cfg.Backend.SaveImage(ctx, target, ref, partial)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if saveErr != nil {
			return imageSaveError(errors.New(redact(saveErr.Error())), redact(res.Output), partial)
		}
		return nil
	})
	if err != nil {
		return ArtifactReport{}, decoratePartial(err, cleanup())
	}

	var manifest Manifest
	var size int64
	var sum string
	err = core.RunStage(in.Reporter, "verify_archive", text(msgStageVerifyArchive), func() error {
		payload := filepath.Join(partial, ImageFile)
		var hashErr error
		size, sum, hashErr = fileSHA256(payload)
		if hashErr != nil {
			return integrityError(errors.New(redact(hashErr.Error())), partial)
		}
		if syncErr := syncFile(payload); syncErr != nil {
			return archiveFailure("", syncErr, partial)
		}
		stack := StackState{
			ProjectName:      projectName,
			Services:         append([]string{}, affected...),
			RunningBefore:    append([]string{}, running...),
			StoppedForBackup: []string{},
		}
		built, buildErr := BuildImageArtifact(partial, source, stack, c.cfg.Tool, clock.Now())
		if buildErr != nil {
			return integrityError(errors.New(redact(buildErr.Error())), partial)
		}
		manifest = built
		return nil
	})
	if err != nil {
		return ArtifactReport{}, decoratePartial(err, cleanup())
	}

	published := false
	err = core.RunStage(in.Reporter, "publish", text(msgStagePublish), func() error {
		if _, statErr := os.Lstat(final); statErr == nil {
			return outputError(fmt.Errorf("%w: %s already exists", ErrOutputInvalid, final))
		}
		if renameErr := os.Rename(partial, final); renameErr != nil {
			return core.FailCause(renameErr, core.Diagnostic{
				Category:    core.CategoryBackupFailed,
				Severity:    core.SeverityError,
				Message:     text(msgPublishFailed),
				Detail:      fmt.Sprintf("%s\n%s", renameErr.Error(), text(msgPartialLocation, partial)),
				NextActions: []string{text(msgPublishFailedAction)},
			})
		}
		published = true
		if syncErr := syncDir(outputDir); syncErr != nil {
			return core.FailCause(syncErr, core.Diagnostic{
				Category:    core.CategoryBackupFailed,
				Severity:    core.SeverityError,
				Message:     text(msgPublishFailed),
				Detail:      fmt.Sprintf("%s\n%s", syncErr.Error(), text(msgPartialLocation, final)),
				NextActions: []string{text(msgPublishFailedAction)},
			})
		}
		return nil
	})
	if err != nil {
		if published {
			return ArtifactReport{}, decoratePublished(err, final)
		}
		return ArtifactReport{}, decoratePartial(err, cleanup())
	}

	// Re-verify in the final location. A failure here demotes the artifact back
	// to `.partial` so it can never be mistaken for a complete backup.
	err = core.RunStage(in.Reporter, "complete", text(msgStageComplete), func() error {
		if _, verifyErr := Verify(final); verifyErr != nil {
			return invalidatePublished(final, errors.New(redact(verifyErr.Error())))
		}
		if syncErr := syncDir(final); syncErr != nil {
			return invalidatePublished(final, syncErr)
		}
		return nil
	})
	if err != nil {
		return ArtifactReport{}, err
	}

	artifactSize := size
	if info, statErr := os.Stat(filepath.Join(final, ManifestFile)); statErr == nil {
		artifactSize += info.Size()
	}
	return ArtifactReport{
		Source:            manifest.Source,
		Path:              final,
		ManifestPath:      filepath.Join(final, ManifestFile),
		SizeBytes:         size,
		ArtifactSizeBytes: artifactSize,
		SHA256:            sum,
		Entries:           0,
		Complete:          true,
	}, nil
}

func imageSaveError(err error, output, location string) error {
	detail := strings.TrimSpace(output)
	if err != nil {
		if detail != "" {
			detail += "\n"
		}
		detail += err.Error()
	}
	if location != "" {
		detail += "\n" + text(msgPartialLocation, location)
	}
	lower := strings.ToLower(output + " " + err.Error())
	message := text(msgImageSaveFailed)
	actions := []string{text(msgImageSaveFailedAction)}
	if strings.Contains(lower, "no space left") || strings.Contains(lower, "write error") {
		message = text(msgArchiveDiskFull)
		actions = []string{text(msgArchiveDiskFullNext)}
	}
	diag := core.Diagnostic{
		Category:    core.CategoryBackupImageFailed,
		Severity:    core.SeverityError,
		Message:     message,
		Detail:      detail,
		NextActions: actions,
	}
	return core.FailCause(err, diag)
}

func (c *Controller) restoreState(ctx context.Context, in core.Invocation, target core.Target, services []string, artifacts []ArtifactReport, restarted *[]string) error {
	// The restore must run even when the operation context was canceled.
	restoreCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
	defer cancel()
	return core.RunStage(in.Reporter, "restore_state", text(msgStageRestoreState), func() error {
		res, err := c.cfg.Backend.StartServices(restoreCtx, target, services)
		if err != nil {
			redactedOutput := c.cfg.Backend.Redact(ctx, target, res.Output)
			return restoreError(errors.New(c.cfg.Backend.Redact(ctx, target, err.Error())), services, artifacts, redactedOutput)
		}
		*restarted = append(*restarted, services...)
		return nil
	})
}

func resolveOutputDir(raw, cwd string) (string, bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false, ErrOutputRequired
	}
	if strings.HasPrefix(raw, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false, fmt.Errorf("%w: %v", ErrOutputInvalid, err)
		}
		if raw == "~" {
			raw = home
		} else if strings.HasPrefix(raw, "~/") || strings.HasPrefix(raw, `~\`) {
			raw = filepath.Join(home, raw[2:])
		}
	}
	abs := raw
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(cwd, abs)
	}
	abs = filepath.Clean(abs)
	info, err := os.Stat(abs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return abs, false, nil
		}
		return "", false, fmt.Errorf("%w: %v", ErrOutputInvalid, err)
	}
	if !info.IsDir() {
		return "", false, fmt.Errorf("%w: %s is not a directory", ErrOutputInvalid, abs)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", false, fmt.Errorf("%w: %v", ErrOutputInvalid, err)
	}
	return resolved, true, nil
}

func outputError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrOutputRequired) {
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryBackupOutputRequired,
			Severity:    core.SeverityError,
			Message:     text(msgOutputRequired),
			NextActions: []string{text(msgOutputRequiredAction), text(msgOutputUsageAction)},
		})
	}
	diag := core.Diagnostic{
		Category:    core.CategoryBackupOutputInvalid,
		Severity:    core.SeverityError,
		Message:     text(msgOutputInvalid),
		Detail:      err.Error(),
		NextActions: []string{text(msgOutputInvalidAction)},
	}
	if strings.Contains(strings.ToLower(err.Error()), "no space left") {
		diag.Message = text(msgArchiveDiskFull)
		diag.NextActions = []string{text(msgArchiveDiskFullNext)}
	}
	return core.FailCause(err, diag)
}

func selectionError(err error, sources []DataSource) error {
	if err == nil {
		return nil
	}
	var unknown *UnknownVolumeError
	var unsupported *UnsupportedSourceError
	var invalid *InvalidVolumeNameError
	var unknownBind *UnknownBindError
	var ambiguous *AmbiguousBindError
	var bindAsVolume *BindAsVolumeError
	var unknownImage *UnknownImageError
	var buildOnly *BuildOnlyImageError
	switch {
	case errors.Is(err, ErrVolumeRequired):
		available := []string{}
		for _, src := range SelectableSources(sources) {
			if src.Kind == data.KindBind {
				available = append(available, src.Name)
			} else {
				available = append(available, src.Key)
			}
		}
		diag := core.Diagnostic{
			Category:    core.CategoryBackupVolumeRequired,
			Severity:    core.SeverityError,
			Message:     text(msgSourceRequired),
			NextActions: []string{text(msgSourceRequiredAction), text(msgSourceListAction)},
		}
		if len(available) > 0 {
			diag.Detail = text(msgAvailableSources) + strings.Join(available, ", ")
		}
		return core.Fail(diag)
	case errors.As(err, &unknownImage):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryBackupImageUnknown,
			Severity:    core.SeverityError,
			Message:     text(msgImageUnknown),
			Detail:      unknownImage.Error(),
			NextActions: []string{text(msgImageUnknownAction)},
		})
	case errors.As(err, &buildOnly):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryBackupImageBuildOnly,
			Severity:    core.SeverityError,
			Message:     text(msgImageBuildOnly),
			Detail:      buildOnly.Error(),
			NextActions: []string{text(msgImageBuildOnlyAction)},
		})
	case errors.As(err, &unknown):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryBackupVolumeUnknown,
			Severity:    core.SeverityError,
			Message:     text(msgVolumeUnknown),
			Detail:      unknown.Error(),
			NextActions: []string{text(msgVolumeUnknownAction)},
		})
	case errors.As(err, &unknownBind):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryBackupBindUnknown,
			Severity:    core.SeverityError,
			Message:     text(msgBindUnknown),
			Detail:      unknownBind.Error(),
			NextActions: []string{text(msgBindUnknownAction)},
		})
	case errors.As(err, &ambiguous):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryBackupBindUnknown,
			Severity:    core.SeverityError,
			Message:     text(msgBindAmbiguous),
			Detail:      ambiguous.Error(),
			NextActions: []string{text(msgBindAmbiguousAction)},
		})
	case errors.As(err, &bindAsVolume):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryBackupVolumeUnknown,
			Severity:    core.SeverityError,
			Message:     text(msgVolumeUnknown),
			Detail:      bindAsVolume.Error(),
			NextActions: []string{text(msgBindInsteadOfVolumeAction)},
		})
	case errors.As(err, &unsupported), errors.As(err, &invalid):
		return core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryBackupVolumeUnsupported,
			Severity:    core.SeverityError,
			Message:     text(msgVolumeUnsupported),
			Detail:      err.Error(),
			NextActions: []string{text(msgVolumeUnsupportedAction)},
		})
	default:
		return err
	}
}

// bindSelectionError maps a host-folder path failure to a stable category. An
// unsafe selection (filesystem root or output inside the source) is refused
// before any stop and never touches the source.
func bindSelectionError(err error) error {
	var pathErr *BindPathError
	if errors.As(err, &pathErr) {
		if pathErr.Reason == BindReasonOutputInside {
			return core.FailCause(err, core.Diagnostic{
				Category:    core.CategoryBackupBindUnsafe,
				Severity:    core.SeverityError,
				Message:     text(msgBindOutputInside),
				Detail:      err.Error(),
				NextActions: []string{text(msgBindOutputInsideAction), text(msgBindOutputInsideNoStop)},
			})
		}
		if pathErr.Reason == BindReasonFilesystemRoot {
			return core.FailCause(err, core.Diagnostic{
				Category:    core.CategoryBackupBindUnsafe,
				Severity:    core.SeverityError,
				Message:     text(msgBindRootUnsafe),
				Detail:      err.Error(),
				NextActions: []string{text(msgBindRootUnsafeAction)},
			})
		}
		return core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryBackupBindInvalid,
			Severity:    core.SeverityError,
			Message:     text(msgBindInvalid),
			Detail:      err.Error(),
			NextActions: []string{text(msgBindInvalidAction), text(msgBindInvalidPermissions)},
		})
	}
	if errors.Is(err, ErrOutputInvalid) {
		return outputError(err)
	}
	return err
}

func outsideConsumerError(outside []data.ContainerConsumer) error {
	var lines []string
	for _, c := range outside {
		project := c.Project
		if project == "" {
			project = text(msgComposeOutside)
		}
		service := c.Service
		if service == "" {
			service = "-"
		}
		lines = append(lines, text(msgConsumerSummary, c.Name, project, service, c.State))
	}
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryBackupConsumerUnsafe,
		Severity:    core.SeverityError,
		Message:     text(msgConsumerUnsafe),
		Detail:      strings.Join(lines, "\n"),
		NextActions: []string{text(msgConsumerUnsafeAction), text(msgConsumerUnsafeNoStop), text(msgConsumerUnsafeRetry)},
	})
}

func pausedServiceError(services []string) error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryBackupConsumerUnsafe,
		Severity:    core.SeverityError,
		Message:     text(msgPausedUnsafe),
		Detail:      strings.Join(services, ", "),
		NextActions: []string{text(msgPausedUnsafeAction), text(msgPausedUnsafeNoStop)},
	})
}

func stopError(err error, output string) error {
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryBackupFailed,
		Severity:    core.SeverityError,
		Message:     text(msgStopFailed),
		Detail:      strings.TrimSpace(output + "\n" + err.Error()),
		NextActions: []string{text(msgStopFailedAction), text(msgStopFailedNoData)},
	})
}

func archiveFailure(output string, err error, location string) error {
	message := text(msgArchiveFailed)
	actions := []string{text(msgArchiveFailedAction)}
	lower := strings.ToLower(output + " " + err.Error())
	if strings.Contains(lower, "no space left") || strings.Contains(lower, "write error") {
		message = text(msgArchiveDiskFull)
		actions = []string{text(msgArchiveDiskFullNext)}
	} else if strings.Contains(lower, "permission denied") && !strings.Contains(lower, "/backup/") {
		message = text(msgArchiveReadFailed)
		actions = []string{text(msgArchiveReadRead), text(msgArchiveFailedAction)}
	}
	detail := strings.TrimSpace(output)
	if err != nil {
		if detail != "" {
			detail += "\n"
		}
		detail += err.Error()
	}
	if location != "" {
		detail += "\n" + text(msgPartialLocation, location)
	}
	diag := core.Diagnostic{
		Category:    core.CategoryBackupFailed,
		Severity:    core.SeverityError,
		Message:     message,
		Detail:      detail,
		NextActions: actions,
	}
	if err != nil {
		return core.FailCause(err, diag)
	}
	return core.Fail(diag)
}

func bindArchiveError(err error, location string) error {
	detail := err.Error()
	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, "no space left") || strings.Contains(lower, "write error") {
		detail += "\n" + text(msgPartialLocation, location)
		return core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryBackupFailed,
			Severity:    core.SeverityError,
			Message:     text(msgArchiveDiskFull),
			Detail:      detail,
			NextActions: []string{text(msgArchiveDiskFullNext)},
		})
	}
	detail += "\n" + text(msgPartialLocation, location)
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryBackupBindInvalid,
		Severity:    core.SeverityError,
		Message:     text(msgBindArchiveFailed),
		Detail:      detail,
		NextActions: []string{text(msgBindInvalidAction), text(msgBindInvalidPermissions)},
	})
}

func integrityError(err error, location string) error {
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryBackupIntegrityFailed,
		Severity:    core.SeverityError,
		Message:     text(msgIntegrityFailed),
		Detail:      fmt.Sprintf("%s\n%s", err.Error(), text(msgPartialLocation, location)),
		NextActions: []string{text(msgIntegrityFailedAction)},
	})
}

func restoreError(err error, services []string, artifacts []ArtifactReport, output string) error {
	var paths []string
	for _, a := range artifacts {
		paths = append(paths, a.Path)
	}
	detail := strings.TrimSpace(output + "\n" + err.Error())
	detail += text(msgServiceListPrefix, strings.Join(services, ", "))
	if len(paths) > 0 {
		detail += "\n" + text(msgRestoreFailedData) + "\n" + strings.Join(paths, "\n")
	}
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryBackupStateRestoreFailed,
		Severity:    core.SeverityError,
		Message:     text(msgRestoreFailed),
		Detail:      detail,
		NextActions: []string{text(msgRestoreFailedAction)},
	})
}

func decoratePartial(err error, cleanup string) error {
	var ce *core.Error
	if errors.As(err, &ce) && len(ce.Diagnostics) > 0 {
		ce.Diagnostics[0].Detail = strings.TrimSpace(ce.Diagnostics[0].Detail + "\n" + cleanup)
		return ce
	}
	return err
}

func mergeErrors(base, extra error) error {
	if extra == nil {
		return base
	}
	if base == nil {
		return extra
	}
	var baseErr, extraErr *core.Error
	if errors.As(base, &baseErr) && errors.As(extra, &extraErr) {
		baseErr.Diagnostics = append(baseErr.Diagnostics, extraErr.Diagnostics...)
		return baseErr
	}
	return core.FailCause(base, core.Diagnostic{
		Category: core.CategoryBackupFailed,
		Severity: core.SeverityError,
		Message:  base.Error() + "; " + extra.Error(),
	})
}

func identityError(err error) error {
	var ce *core.Error
	if errors.As(err, &ce) {
		return err
	}
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryBackupFailed,
		Severity:    core.SeverityError,
		Message:     text(msgIdentityFailed),
		Detail:      err.Error(),
		NextActions: []string{text(msgIdentityFailedAction)},
	})
}

func busyError(busy *state.BusyError) error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryStackBusy,
		Severity:    core.SeverityError,
		Message:     text(msgStackBusy),
		Detail:      busy.Error(),
		NextActions: []string{text(msgStackBusyActOne), text(msgStackBusyActTwo)},
	})
}

func stateError(err error) core.Diagnostic {
	return core.Diagnostic{
		Category:    core.CategoryStateFailed,
		Severity:    core.SeverityError,
		Message:     text(msgLockFailed),
		Detail:      err.Error(),
		NextActions: []string{text(msgLockFailedAct)},
	}
}

func difference(all, remove []string) []string {
	drop := map[string]bool{}
	for _, v := range remove {
		drop[v] = true
	}
	var out []string
	for _, v := range all {
		if !drop[v] {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

func joinOrNone(values []string) string {
	if len(values) == 0 {
		return text(msgPlanNoneRunning)
	}
	return strings.Join(values, ", ")
}

// WizardSteps implements the read-only first half of the interactive flow. It
// lists named volumes and declared bind folders in one keyboard-driven multi
// selection and asks for one output directory. It creates nothing and never
// stops a service.
func (c *Controller) WizardSteps(ctx context.Context, in core.Invocation) (core.WizardSpec, error) {
	if c.cfg.Backend == nil || c.cfg.Names == nil {
		return core.WizardSpec{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(msgNoBackend),
			NextActions: []string{text(msgNoBackendAction)},
		})
	}
	target := in.Target
	name, err := c.effectiveName(ctx, target)
	if err != nil {
		return core.WizardSpec{}, err
	}
	target.ProjectName = name
	discovery, err := Discover(ctx, c.cfg.Backend, target, name)
	if err != nil {
		return core.WizardSpec{}, err
	}
	selectable := SelectableSources(discovery.Sources)
	// Image sources are offered after the volume and bind entries. A discovery
	// failure is not fatal here: the step lists what it can and the apply run
	// reports the image problem with its own category.
	var images []data.DataSource
	imageErr := discovery.DiscoverImages(ctx, c.cfg.Backend)
	if imageErr == nil {
		images = discovery.Images
	}
	if len(selectable) == 0 && len(images) == 0 {
		return core.WizardSpec{}, selectionError(ErrVolumeRequired, discovery.Sources)
	}
	shared := map[string][]data.ContainerConsumer{}
	options := make([]core.WizardOption, 0, len(selectable)+len(images))
	for _, src := range selectable {
		value := "volume:" + src.Key
		label := text(msgVolumeOptionPrefix) + DescribeSource(src)
		if src.Kind == data.KindBind {
			value = "bind:" + src.Name
			label = DescribeSource(src)
			if _, statErr := os.Lstat(src.Name); statErr != nil {
				label += text(msgPathUnreadable)
			}
			outside, consumerErr := discovery.OutsideConsumers(ctx, c.cfg.Backend, src)
			if consumerErr != nil {
				return core.WizardSpec{}, consumerErr
			}
			shared[src.Name] = outside
			if len(outside) > 0 {
				label += text(msgSharedSome) + consumerNames(outside)
			} else {
				label += text(msgSharedNone)
			}
		}
		options = append(options, core.WizardOption{Value: value, Label: i18n.Raw(label)})
	}
	for _, src := range images {
		options = append(options, core.WizardOption{
			Value: "image:" + src.Key,
			Label: i18n.Raw(imageOptionLabel(src)),
		})
	}
	c.cacheWizardPreview(discovery, shared)
	return core.WizardSpec{
		Title: msgWizardTitle,
		Steps: []core.WizardStep{
			{
				Name:    "sources",
				Title:   msgWizardSourceTitle,
				Prompt:  msgWizardSourcePrompt,
				Options: options,
				Multi:   true,
			},
			{
				Name:        "output",
				Title:       msgWizardOutputTitle,
				Prompt:      msgWizardOutputPrompt,
				AllowCustom: true,
				CustomHint:  msgWizardOutputHint,
				Default:     text(msgWizardOutputDefault),
			},
		},
	}, nil
}

// WizardPreview describes the collected answers using the last read-only
// discovery. It is a preview only: Run re-resolves everything and refuses a
// changed selection before stopping anything.
func (c *Controller) WizardPreview(answers map[string]string) string {
	text, _ := c.wizardPreview(answers)
	return text
}

func (c *Controller) wizardPreview(answers map[string]string) (string, error) {
	var hasBind, hasVolume, hasImage bool
	output := strings.TrimSpace(answers["output"])
	if output == "" {
		output = text(msgWizardOutputDefault)
	}
	volumes, binds, images := ParseWizardSelection(answers["sources"])
	var b strings.Builder
	b.WriteString(text(msgPlanHeader))
	b.WriteString("\n\n")
	cached := c.wizardCache()
	var selected []DataSource
	if cached != nil {
		chosen, err := cached.discovery.SelectAll(volumes, binds, images)
		if err != nil {
			return "", selectionError(err, cached.discovery.Sources)
		}
		selected = chosen
		cwd, cwdErr := os.Getwd()
		if cwdErr != nil {
			return "", outputError(cwdErr)
		}
		outputPath, resolveErr := ResolveOutputPath(output, cwd)
		if resolveErr != nil {
			return "", outputError(resolveErr)
		}
		if bindErr := CheckBindSources(selected, outputPath); bindErr != nil {
			return "", bindSelectionError(bindErr)
		}
	}
	if cached != nil && len(selected) > 0 {
		fmt.Fprintf(&b, "%s", text(msgHeaderProject, cached.discovery.ProjectName))
	}
	b.WriteString(text(msgPlanSources))
	b.WriteString("\n")
	if len(selected) == 0 {
		for _, key := range volumes {
			fmt.Fprintf(&b, "%s", text(msgHeaderVolume, key))
		}
		for _, path := range binds {
			fmt.Fprintf(&b, "%s", text(msgHeaderFolder, path))
		}
		for _, service := range images {
			fmt.Fprintf(&b, "  - "+text(msgWizardImagePrefix)+"%s\n", service)
		}
		b.WriteString(text(msgWizardRecheck))
		b.WriteString("\n")
	} else {
		for _, src := range selected {
			switch src.Kind {
			case data.KindBind:
				hasBind = true
			case data.KindImage:
				hasImage = true
			default:
				hasVolume = true
			}
			fmt.Fprintf(&b, "  - %s\n", DescribeSource(src))
			if src.Kind == data.KindBind && cached != nil {
				outside := cached.shared[src.Name]
				if len(outside) > 0 {
					fmt.Fprintf(&b, "    "+text(msgPlanSharedSome)+"\n", consumerNames(outside))
				} else {
					b.WriteString("    " + text(msgPlanSharedNone) + "\n")
				}
			}
			if src.Kind == data.KindImage {
				if id := shortImageID(src.ImageID); id != "" {
					fmt.Fprintf(&b, "    "+text(msgImagePlanRef)+"\n", id)
				}
				if src.ImageBytes > 0 {
					fmt.Fprintf(&b, "    "+text(msgImagePlanSize)+"\n", humanBytes(src.ImageBytes))
				}
				b.WriteString("    " + text(msgWizardImageNoStop) + "\n")
			}
		}
		affected := cached.discovery.AffectedServices(dataSourcesOfKind(selected, data.KindVolume, data.KindBind))
		running := cached.discovery.RunningAmong(affected)
		stopped := difference(affected, running)
		fmt.Fprintf(&b, "%s\n", text(msgPlanServices, joinOrNone(affected)))
		fmt.Fprintf(&b, "%s\n", text(msgPlanRunning, joinOrNone(running)))
		fmt.Fprintf(&b, "%s\n", text(msgPlanStopped, joinOrNone(stopped)))
		if hasVolume {
			fmt.Fprintf(&b, "%s\n", text(msgPlanHelper, c.cfg.Backend.HelperImage()))
		}
		if hasBind {
			b.WriteString(text(msgPlanHostTar))
			b.WriteString("\n")
			b.WriteString(text(msgPlanBindOwnership))
			b.WriteString("\n")
		}
		if hasImage {
			b.WriteString(text(msgImagePlanLine))
			b.WriteString("\n")
		}
	}
	fmt.Fprintf(&b, "%s\n", text(msgPlanOutput, output))
	b.WriteString(planStepLine(hasVolume, hasBind, hasImage))
	b.WriteString("\n")
	b.WriteString(text(msgPlanSensitive))
	b.WriteString("\n")
	b.WriteString(text(msgPlanNoAutoDelete))
	return b.String(), nil
}

// ParseWizardSelection splits the mixed TUI answer into volume keys, bind paths
// and image service names. Values are prefixed so a host path can never be
// mistaken for a Compose volume key and an image service never for a volume.
func ParseWizardSelection(raw string) (volumes, binds, images []string) {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "volume:"):
			if value := strings.TrimSpace(strings.TrimPrefix(line, "volume:")); value != "" {
				volumes = append(volumes, value)
			}
		case strings.HasPrefix(line, "bind:"):
			if value := strings.TrimSpace(strings.TrimPrefix(line, "bind:")); value != "" {
				binds = append(binds, value)
			}
		case strings.HasPrefix(line, "image:"):
			if value := strings.TrimSpace(strings.TrimPrefix(line, "image:")); value != "" {
				images = append(images, value)
			}
		}
	}
	return volumes, binds, images
}

// imageOptionLabel is the wizard list text for one image: service, the first
// repository reference, a short content ID and the inspected size, followed by
// the no-stop fact. It never claims the image will be built or pushed.
func imageOptionLabel(src data.DataSource) string {
	parts := []string{text(msgWizardImagePrefix) + src.Key}
	if len(src.ImageRefs) > 0 {
		parts = append(parts, src.ImageRefs[0])
	}
	if id := shortImageID(src.ImageID); id != "" {
		parts = append(parts, id)
	}
	if src.ImageBytes > 0 {
		parts = append(parts, humanBytes(src.ImageBytes))
	}
	if src.BuildOnly || src.ImageID == "" {
		return strings.Join(parts, " · ") + text(msgWizardImageBuildOnly)
	}
	parts = append(parts, text(msgWizardImageNoStop))
	return strings.Join(parts, " · ")
}

// shortImageID trims the "sha256:" prefix and keeps the first 12 hex digits so
// the list stays readable; the manifest records the full ID.
func shortImageID(id string) string {
	id = strings.TrimPrefix(strings.TrimSpace(id), "sha256:")
	if len(id) > 12 {
		id = id[:12]
	}
	return id
}

func consumerNames(consumers []data.ContainerConsumer) string {
	var names []string
	for _, consumer := range consumers {
		name := consumer.Name
		if consumer.Project != "" {
			name += " (" + consumer.Project + ")"
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

type wizardPreviewCache struct {
	discovery Discovery
	shared    map[string][]data.ContainerConsumer
}

func (c *Controller) cacheWizardPreview(d Discovery, shared map[string][]data.ContainerConsumer) {
	c.wizardMu.Lock()
	defer c.wizardMu.Unlock()
	c.wizardCacheValue = &wizardPreviewCache{discovery: d, shared: shared}
}

func (c *Controller) wizardCache() *wizardPreviewCache {
	c.wizardMu.Lock()
	defer c.wizardMu.Unlock()
	return c.wizardCacheValue
}

func sameSelection(a, b []DataSource) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Key != b[i].Key || a[i].Name != b[i].Name || a[i].Declared != b[i].Declared ||
			a[i].Kind != b[i].Kind || a[i].Anonymous != b[i].Anonymous ||
			a[i].External != b[i].External ||
			a[i].ImageID != b[i].ImageID ||
			a[i].BuildOnly != b[i].BuildOnly ||
			a[i].ImageBytes != b[i].ImageBytes ||
			!sameStrings(a[i].Services, b[i].Services) ||
			!sameStrings(a[i].DeclaredPaths, b[i].DeclaredPaths) ||
			!sameStrings(a[i].MountTargets, b[i].MountTargets) ||
			!sameStrings(a[i].ImageRefs, b[i].ImageRefs) {
			return false
		}
	}
	return true
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func selectionChangedError(before, after []DataSource) error {
	describe := func(sources []DataSource) string {
		var parts []string
		for _, src := range sources {
			parts = append(parts, src.Key+"="+src.Name)
		}
		return strings.Join(parts, ", ")
	}
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryBackupSelectionChanged,
		Severity:    core.SeverityError,
		Message:     text(msgSelectionChanged),
		Detail:      text(msgSelectionChangedBefore) + describe(before) + "\n" + text(msgSelectionChangedAfter) + describe(after),
		NextActions: []string{text(msgSelectionChangedAction)},
	})
}

// annotatePublished keeps already valid artifacts visible when a later volume
// fails. They are never deleted to make the run look atomic.
func annotatePublished(err error, artifacts []ArtifactReport) error {
	if len(artifacts) == 0 {
		return err
	}
	var ce *core.Error
	if !errors.As(err, &ce) || len(ce.Diagnostics) == 0 {
		return err
	}
	paths := make([]string, 0, len(artifacts))
	for _, artifact := range artifacts {
		paths = append(paths, artifact.Path)
	}
	ce.Diagnostics[0].Detail = strings.TrimSpace(ce.Diagnostics[0].Detail + "\n" + text(msgPublishedRemain) + "\n" + strings.Join(paths, "\n"))
	return ce
}

func decoratePublished(err error, final string) error {
	var ce *core.Error
	if errors.As(err, &ce) && len(ce.Diagnostics) > 0 {
		ce.Diagnostics[0].Detail = strings.TrimSpace(ce.Diagnostics[0].Detail + "\n" + text(msgPublishedInvalid, final))
		return ce
	}
	return err
}
