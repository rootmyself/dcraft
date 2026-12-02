package restore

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

	"github.com/rootmyself/dcraft/internal/backup"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/state"
)

// ProjectNameReader is the published read-only effective-name lookup.
type ProjectNameReader interface {
	ReadProjectName(ctx context.Context, target core.Target) (string, error)
}

// Config are the shared services this feature consumes. Backend must implement
// both restore capabilities (volume/bind and image); the same Controller is
// used by CLI and TUI.
type Config struct {
	Backend data.RestoreBackend
	Names   ProjectNameReader
	Locks   state.Locker
	Clock   core.Clock
	Tool    backup.Tool
	PID     int
	Space   SpaceChecker
}

// Controller owns the volume restore command and the shared destination
// selection used by the wizard and plan.
type Controller struct {
	cfg  Config
	exec *Executor

	mu   sync.Mutex
	last reportHolder

	wizardMu    sync.Mutex
	wizardCache *wizardCache
}

// New builds the controller.
func New(cfg Config) *Controller {
	if cfg.Clock == nil {
		cfg.Clock = core.SystemClock{}
	}
	if cfg.PID == 0 {
		cfg.PID = os.Getpid()
	}
	return &Controller{
		cfg: cfg,
		exec: &Executor{
			Backend: cfg.Backend, Locks: cfg.Locks, Clock: cfg.Clock,
			Tool: cfg.Tool, PID: cfg.PID, Space: cfg.Space,
		},
	}
}

// Report is the machine-readable data under data.restore.
type Report struct {
	ExecutionReport
	SafetyManifestPath string `json:"safety_manifest_path,omitempty"`
}

// Payload is the feature payload.
type Payload struct {
	Restore Report `json:"restore"`
}

// LastReport returns the most recent execution report. It is used for the
// honest cancellation diagnostic.
func (c *Controller) LastReport() ExecutionReport { return c.last.get() }

// CanceledDiagnostic implements core.CanceledReporter.
func (c *Controller) CanceledDiagnostic() core.Diagnostic {
	rep := c.last.get()
	stage := rep.Stage
	if stage == "" {
		stage = "validate_artifact"
	}
	state := string(rep.DataState)
	// An image restore makes no safety backup by design. The volume wording
	// would print an empty path and claim a recovery source that never
	// existed, so the image path states its own honest partial effect.
	if rep.TargetKind == data.KindImage {
		if rep.ImageLoaded {
			return core.Diagnostic{
				Message:     fmt.Sprintf(text(msgCanceledImageLoaded), fmt.Sprintf(text(msgStageLabel), stage), fmt.Sprintf(text(msgDataStateLabel), state), rep.ImageID),
				NextActions: []string{text(msgCanceledActionOne), text(msgCanceledActionTwo)},
			}
		}
		return core.Diagnostic{
			Message:     fmt.Sprintf(text(msgCanceledImageNoLoad), fmt.Sprintf(text(msgStageLabel), stage), fmt.Sprintf(text(msgDataStateLabel), state)),
			NextActions: []string{text(msgCanceledActionOne), text(msgCanceledActionTwo)},
		}
	}
	switch rep.DataState {
	case DataUntouched:
		if rep.SafetyBackup != "" {
			return core.Diagnostic{
				Message:     fmt.Sprintf(text(msgCanceledUntouched), fmt.Sprintf(text(msgStageLabel), stage), fmt.Sprintf(text(msgDataStateLabel), state)),
				NextActions: []string{text(msgCanceledActionOne), text(msgCanceledActionTwo)},
			}
		}
		return core.Diagnostic{
			Message:     fmt.Sprintf(text(msgCanceledNoSafety), fmt.Sprintf(text(msgStageLabel), stage), fmt.Sprintf(text(msgDataStateLabel), state)),
			NextActions: []string{text(msgCanceledActionOne), text(msgCanceledActionTwo)},
		}
	case DataReplaced:
		return core.Diagnostic{
			Message:     fmt.Sprintf(text(msgCanceledReplaced), fmt.Sprintf(text(msgStageLabel), stage), fmt.Sprintf(text(msgDataStateLabel), state), rep.SafetyBackup),
			NextActions: []string{text(msgCanceledActionOne), text(msgCanceledActionTwo)},
		}
	default:
		if rep.SafetyBackup != "" {
			return core.Diagnostic{
				Message:     fmt.Sprintf(text(msgCanceledWithSafety), fmt.Sprintf(text(msgStageLabel), stage), fmt.Sprintf(text(msgDataStateLabel), state), rep.SafetyBackup),
				NextActions: []string{text(msgCanceledActionOne), text(msgCanceledActionTwo)},
			}
		}
		return core.Diagnostic{
			Message:     fmt.Sprintf(text(msgCanceledNoSafety), fmt.Sprintf(text(msgStageLabel), stage), fmt.Sprintf(text(msgDataStateLabel), state)),
			NextActions: []string{text(msgCanceledActionOne), text(msgCanceledActionTwo)},
		}
	}
}

// Run implements the restore command.
func (c *Controller) Run(ctx context.Context, in core.Invocation) (any, error) {
	if c.cfg.Backend == nil || c.cfg.Names == nil || c.cfg.Locks == nil {
		return nil, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(msgNoBackend),
			NextActions: []string{text(msgNoBackendAction)},
		})
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(msgWorkingDirFailed),
			NextActions: []string{text(msgWorkingDirFailedAct)},
		})
	}

	var artifact Artifact
	err = core.RunStage(in.Reporter, "validate_artifact", text(msgStageValidate), func() error {
		a, verifyErr := ValidateArtifact(in.Option("backup"), cwd)
		if verifyErr != nil {
			return artifactError(verifyErr)
		}
		artifact = a
		return nil
	})
	if err != nil {
		return nil, err
	}
	c.last.set(ExecutionReport{
		ArtifactPath: artifact.Path,
		DataState:    DataUntouched,
		Stage:        "validate_artifact",
		Warnings:     []string{},
		Notices:      []string{},
	})

	// An image artifact is a separate restore path: it has no destination
	// folder, no safety backup and no service to stop. It reuses the
	// validation above, the lock and the approval, nothing else.
	if artifact.Manifest.Source.Kind == data.KindImage {
		return c.runImage(ctx, in, artifact)
	}
	// --replace-image only means something for an image tag. Ignoring it for a
	// volume or bind restore would hide the caller's mistaken intent.
	if in.BoolOption("replace-image") {
		return nil, invalidOptionError(text(msgImageFlagReplaceImage))
	}

	var lock *state.StackLock
	err = core.RunStage(in.Reporter, "coordinate", text(msgStageCoordinate), func() error {
		acquired, lockErr := c.cfg.Locks.AcquireStackLock(ctx, in.Target, state.LockHolder{
			Action: "restore", PID: c.cfg.PID, StartedAt: c.cfg.Clock.Now(),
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

	c.last.set(ExecutionReport{
		ProjectName:  projectName,
		ArtifactPath: artifact.Path,
		DataState:    DataUntouched,
		Stage:        "select_target",
		Warnings:     []string{},
		Notices:      []string{},
	})
	selection, err := c.selectTarget(ctx, in, target, projectName, artifact, cwd, true)
	if err != nil {
		return nil, err
	}

	err = core.RunStage(in.Reporter, "preview", text(msgStagePreview), func() error {
		return nil
	})
	if err != nil {
		return nil, err
	}

	report, execErr := c.exec.Execute(ctx, in, ExecutionRequest{
		Target: target, ProjectName: projectName, Artifact: artifact,
		Destination: selection.dest, SafetyDir: selection.safetyDir,
		Affected:     selection.discovery.AffectedServices([]data.DataSource{selection.source}),
		Running:      selection.discovery.RunningAmong(selection.discovery.AffectedServices([]data.DataSource{selection.source})),
		Explicit:     selection.explicit,
		Warnings:     selection.warnings,
		Locked:       true,
		ExplicitPath: selection.explicitPath,
	})
	c.last.set(report)
	if execErr != nil {
		return nil, execErr
	}
	out := Report{ExecutionReport: report}
	if report.SafetyBackup != "" {
		out.SafetyManifestPath = filepath.Join(report.SafetyBackup, backup.ManifestFile)
	}
	return Payload{Restore: out}, nil
}

// Plan is the read-only preview. It verifies the artifact and mapping but takes
// no lock, stops nothing and creates no safety directory.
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
		return core.Plan{}, err
	}
	artifact, err := ValidateArtifact(in.Option("backup"), cwd)
	if err != nil {
		return core.Plan{}, artifactError(err)
	}
	if artifact.Manifest.Source.Kind == data.KindImage {
		return c.planImage(ctx, in, artifact)
	}
	// The plan is the first screen a caller sees, so the same flag rule runs
	// there; otherwise the refusal would only arrive after the preview.
	if in.BoolOption("replace-image") {
		return core.Plan{}, invalidOptionError(text(msgImageFlagReplaceImage))
	}
	target := in.Target
	name, err := c.effectiveName(ctx, target)
	if err != nil {
		return core.Plan{}, err
	}
	target.ProjectName = name
	selection, err := c.selectTarget(ctx, in, target, name, artifact, cwd, false)
	if err != nil {
		return core.Plan{}, err
	}
	text := buildPreview(name, artifact, selection, c.cfg.Clock.Now())
	return core.Plan{Text: i18n.Raw(text)}, nil
}

type targetSelection struct {
	discovery    backup.Discovery
	source       data.DataSource
	dest         Destination
	safetyDir    string
	explicit     bool
	explicitPath bool
	warnings     []string
	current      ContentSummary
}

func (c *Controller) selectTarget(ctx context.Context, in core.Invocation, target core.Target, projectName string, artifact Artifact, cwd string, create bool) (targetSelection, error) {
	switch artifact.Manifest.Source.Kind {
	case data.KindVolume:
		return c.selectVolumeTarget(ctx, in, target, projectName, artifact, cwd, create)
	case data.KindBind:
		return c.selectBindTarget(ctx, in, target, projectName, artifact, cwd, create)
	default:
		return targetSelection{}, targetError(fmt.Errorf("%w: %s artifact", ErrTargetUnsupported, artifact.Manifest.Source.Kind))
	}
}

func (c *Controller) selectVolumeTarget(ctx context.Context, in core.Invocation, target core.Target, projectName string, artifact Artifact, cwd string, create bool) (targetSelection, error) {
	cwdErr := ctx.Err()
	if cwdErr != nil {
		return targetSelection{}, cwdErr
	}
	var sel targetSelection
	err := core.RunStage(in.Reporter, "select_target", text(msgStageSelect), func() error {
		if strings.TrimSpace(in.Option("bind")) != "" {
			return targetError(fmt.Errorf("%w: %s", ErrTargetMismatch, text(msgVolumeBackupNeedsVolume)))
		}
		discovery, err := backup.Discover(ctx, c.cfg.Backend, target, projectName)
		if err != nil {
			return err
		}
		source, err := selectVolumeSource(discovery.Sources, in.Option("volume"), artifact.Manifest)
		if err != nil {
			return err
		}
		// Project/environment mismatch is always refused. Only the bind host
		// path may be explicitly remapped, because host paths are machine
		// specific.
		dest := NewVolumeDestination(c.cfg.Backend, source, target, projectName)
		warnings, err := dest.Match(artifact.Manifest, false)
		if err != nil {
			return targetError(err)
		}
		safetyDir, err := resolveSafetyDir(in.Option("safety-output"), projectName, artifact.Path, cwd, create)
		if err != nil {
			return safetyLocationError(err)
		}
		if err := ValidateLocation(dest, artifact.Path, safetyDir); err != nil {
			return locationError(err)
		}
		if err := dest.Prepare(ctx); err != nil {
			return targetError(err)
		}
		unsafe, err := dest.UnsafeConsumers(ctx)
		if err != nil {
			return err
		}
		if len(unsafe) > 0 {
			return outsideConsumerError(unsafe)
		}
		runtime, err := c.cfg.Backend.ServiceRuntime(ctx, target)
		if err != nil {
			return err
		}
		affected := discovery.AffectedServices([]data.DataSource{source})
		if paused := pausedServices(runtime, affected); len(paused) > 0 {
			return pausedServiceError(paused)
		}
		usage, usageErr := dest.Usage(ctx)
		if usageErr != nil {
			sel.warnings = append(sel.warnings, fmt.Sprintf(text(msgDataSizeFailed), usageErr.Error()))
		} else {
			sel.current = usage
		}
		sel.discovery = discovery
		sel.source = source
		sel.dest = dest
		sel.safetyDir = safetyDir
		sel.explicit = false
		sel.warnings = append(sel.warnings, warnings...)
		if err := c.checkSpace(ctx, sel.current, safetyDir); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return targetSelection{}, err
	}
	return sel, nil
}

// selectBindTarget resolves a bind artifact against the current stack's
// declared bind sources. The archived host path is machine-specific, so the
// target defaults to the declared source with the same path; selecting another
// declared folder is an explicit path mapping. Undeclared paths are refused.
func (c *Controller) selectBindTarget(ctx context.Context, in core.Invocation, target core.Target, projectName string, artifact Artifact, cwd string, create bool) (targetSelection, error) {
	if err := ctx.Err(); err != nil {
		return targetSelection{}, err
	}
	var sel targetSelection
	err := core.RunStage(in.Reporter, "select_target", text(msgStageSelect), func() error {
		if strings.TrimSpace(in.Option("volume")) != "" {
			return targetError(fmt.Errorf("%w: %s", ErrTargetMismatch, text(msgBindBackupNeedsBind)))
		}
		discovery, err := backup.Discover(ctx, c.cfg.Backend, target, projectName)
		if err != nil {
			return err
		}
		source, err := selectBindSource(discovery, in.Option("bind"), artifact.Manifest)
		if err != nil {
			return err
		}
		explicitPath := in.BoolOption("allow-path-mismatch")
		dest := NewBindDestination(c.cfg.Backend, source, target, projectName)
		dest.explicitPath = explicitPath
		warnings, err := dest.Match(artifact.Manifest, false)
		if err != nil {
			return targetError(err)
		}
		// Resolve the safety location lexically first: an invalid location must
		// not be created inside the target before containment is checked.
		safetyDir, err := resolveSafetyDir(in.Option("safety-output"), projectName, artifact.Path, cwd, false)
		if err != nil {
			return safetyLocationError(err)
		}
		if err := ValidateLocation(dest, artifact.Path, safetyDir); err != nil {
			return locationError(err)
		}
		if within(artifact.Path, dest.currentPath()) {
			return targetError(fmt.Errorf("%w: %s", ErrTargetMismatch, text(msgTargetInsideBackup)))
		}
		if within(safetyDir, dest.currentPath()) {
			return safetyLocationError(fmt.Errorf("%w: %s", ErrSafetyInvalid, text(msgTargetInsideSafety)))
		}
		if create {
			safetyDir, err = resolveSafetyDir(in.Option("safety-output"), projectName, artifact.Path, cwd, true)
			if err != nil {
				return safetyLocationError(err)
			}
			if err := ValidateLocation(dest, artifact.Path, safetyDir); err != nil {
				return locationError(err)
			}
		}
		if err := dest.Prepare(ctx); err != nil {
			return targetError(err)
		}
		unsafe, err := dest.UnsafeConsumers(ctx)
		if err != nil {
			return err
		}
		if len(unsafe) > 0 {
			return outsideConsumerError(unsafe)
		}
		runtime, err := c.cfg.Backend.ServiceRuntime(ctx, target)
		if err != nil {
			return err
		}
		affected := discovery.AffectedServices([]data.DataSource{source})
		if paused := pausedServices(runtime, affected); len(paused) > 0 {
			return pausedServiceError(paused)
		}
		usage, usageErr := dest.Usage(ctx)
		if usageErr != nil {
			sel.warnings = append(sel.warnings, fmt.Sprintf(text(msgFolderSizeFailed), usageErr.Error()))
		} else {
			sel.current = usage
		}
		sel.discovery = discovery
		sel.source = source
		sel.dest = dest
		sel.safetyDir = safetyDir
		sel.explicit = false
		sel.explicitPath = explicitPath
		sel.warnings = append(sel.warnings, warnings...)
		if err := c.checkSpace(ctx, sel.current, safetyDir); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return targetSelection{}, err
	}
	return sel, nil
}

// selectBindSource resolves --bind against the declared sources, or uses the
// artifact's recorded path when it matches a declared spelling. It never adds
// an arbitrary host folder and never guesses between different paths.
func selectBindSource(discovery backup.Discovery, requested string, manifest backup.Manifest) (data.DataSource, error) {
	requested = strings.TrimSpace(requested)
	if requested != "" {
		selected, err := discovery.Select(nil, []string{requested})
		if err != nil {
			return data.DataSource{}, bindSelectionError(err)
		}
		if len(selected) != 1 || selected[0].Kind != data.KindBind {
			return data.DataSource{}, targetError(fmt.Errorf("%w: --bind %q is not a declared bind folder", ErrTargetMismatch, requested))
		}
		return selected[0], nil
	}
	archived := manifest.Source.HostPath
	var declared []string
	for _, src := range discovery.Sources {
		if src.Kind != data.KindBind {
			continue
		}
		declared = append(declared, src.Name)
		spellings := append([]string{src.Name, src.Declared}, src.DeclaredPaths...)
		for _, spelling := range spellings {
			if sameHostPath(archived, spelling) {
				return src, nil
			}
		}
	}
	sort.Strings(declared)
	return data.DataSource{}, targetError(fmt.Errorf("%w: %s", ErrTargetMismatch, text(msgFolderNotDeclared, archived, strings.Join(declared, ", "))))
}

func bindSelectionError(err error) error {
	var unknown *backup.UnknownBindError
	var ambiguous *backup.AmbiguousBindError
	var bindAsVolume *backup.BindAsVolumeError
	switch {
	case errors.As(err, &unknown):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryRestoreBindUnknown,
			Severity:    core.SeverityError,
			Message:     text(msgBindUnknown),
			Detail:      unknown.Error(),
			NextActions: []string{text(msgBindUnknownAction)},
		})
	case errors.As(err, &ambiguous):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryRestoreBindUnknown,
			Severity:    core.SeverityError,
			Message:     text(msgBindUnknown),
			Detail:      ambiguous.Error(),
			NextActions: []string{text(msgBindUnknownAction)},
		})
	case errors.As(err, &bindAsVolume):
		return targetError(fmt.Errorf("%w: %v", ErrTargetMismatch, err))
	default:
		return targetError(fmt.Errorf("%w: %v", ErrTargetMismatch, err))
	}
}

// ParseWizardTarget splits the TUI target answer into volume keys and bind
// paths. Values are prefixed so a host path can never be mistaken for a Compose
// volume key; an unprefixed legacy value remains a volume key.
func ParseWizardTarget(raw string) (volumes, binds []string) {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "volume:"):
			if value := strings.TrimSpace(strings.TrimPrefix(line, "volume:")); value != "" {
				volumes = append(volumes, value)
			}
		case strings.HasPrefix(line, "bind:"):
			if value := strings.TrimSpace(strings.TrimPrefix(line, "bind:")); value != "" {
				binds = append(binds, value)
			}
		default:
			volumes = append(volumes, line)
		}
	}
	return volumes, binds
}

func (c *Controller) checkSpace(ctx context.Context, current ContentSummary, safetyDir string) error {
	checker := c.cfg.Space
	if checker == nil {
		checker = DiskSpace{}
	}
	available, err := checker.AvailableBytes(safetyDir)
	if err != nil {
		return nil
	}
	if needed := requiredSpace(current); available < needed {
		return spaceError(needed, available)
	}
	return nil
}

// selectVolumeSource resolves --volume, or the artifact's recorded volume when
// the flag is absent. An explicit unknown key is caller input (exit 2); a
// recorded key missing from this stack is a target mismatch (exit 1).
func selectVolumeSource(sources []data.DataSource, requested string, manifest backup.Manifest) (data.DataSource, error) {
	requested = strings.TrimSpace(requested)
	if requested != "" {
		selected, err := backup.SelectVolumeSources(sources, []string{requested})
		if err != nil {
			return data.DataSource{}, volumeSelectionError(err)
		}
		return selected[0], nil
	}
	for _, src := range backup.SelectableVolumes(sources) {
		if src.Key == manifest.Source.VolumeKey || src.Name == manifest.Source.VolumeName {
			return src, nil
		}
	}
	return data.DataSource{}, core.Fail(core.Diagnostic{
		Category:    core.CategoryRestoreTargetMismatch,
		Severity:    core.SeverityError,
		Message:     text(msgTargetMismatch),
		Detail:      fmt.Sprintf(text(msgVolumeNotInStack), manifest.Source.VolumeKey, manifest.Source.VolumeName),
		NextActions: []string{text(msgTargetMismatchAction)},
	})
}

func volumeSelectionError(err error) error {
	var unknown *backup.UnknownVolumeError
	var unsupported *backup.UnsupportedSourceError
	var invalid *backup.InvalidVolumeNameError
	switch {
	case errors.As(err, &unknown):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryRestoreVolumeUnknown,
			Severity:    core.SeverityError,
			Message:     text(msgVolumeUnknown),
			Detail:      unknown.Error(),
			NextActions: []string{text(msgVolumeUnknownAction)},
		})
	case errors.As(err, &unsupported), errors.As(err, &invalid):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryRestoreTargetUnsupported,
			Severity:    core.SeverityError,
			Message:     text(msgTargetUnsupported),
			Detail:      err.Error(),
			NextActions: []string{text(msgTargetUnsupportedAction)},
		})
	default:
		return err
	}
}

func (c *Controller) effectiveName(ctx context.Context, target core.Target) (string, error) {
	name, err := c.cfg.Names.ReadProjectName(ctx, target)
	if err != nil {
		return "", core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryRestoreFailed,
			Severity:    core.SeverityError,
			Message:     text(msgIdentityFailed),
			Detail:      err.Error(),
			NextActions: []string{text(msgIdentityFailedAction)},
		})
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
			Category:    core.CategoryRestoreFailed,
			Severity:    core.SeverityError,
			Message:     text(msgIdentityFailed),
			NextActions: []string{text(msgIdentityFailedAction)},
		})
	}
	return name, nil
}

func artifactError(err error) error {
	switch {
	case errors.Is(err, ErrBackupRequired):
		return core.Fail(core.Diagnostic{
			Category:    core.CategoryRestoreBackupRequired,
			Severity:    core.SeverityError,
			Message:     text(msgBackupRequired),
			NextActions: []string{text(msgBackupRequiredAction), text(msgBackupUsageAction)},
		})
	case errors.Is(err, backup.ErrIncomplete):
		return core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryRestoreIntegrityFailed,
			Severity:    core.SeverityError,
			Message:     text(msgIntegrityFailed),
			Detail:      err.Error(),
			NextActions: []string{text(msgIntegrityFailedAction)},
		})
	case errors.Is(err, backup.ErrUnsupported), errors.Is(err, backup.ErrIntegrity), errors.Is(err, backup.ErrUnsafePath), errors.Is(err, ErrUnsafeLink), errors.Is(err, ErrArtifactInvalid):
		return core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryRestoreIntegrityFailed,
			Severity:    core.SeverityError,
			Message:     text(msgIntegrityFailed),
			Detail:      err.Error(),
			NextActions: []string{text(msgIntegrityFailedAction)},
		})
	case errors.Is(err, ErrTargetUnsupported):
		return targetError(err)
	default:
		return core.FailCause(err, core.Diagnostic{
			Category:    core.CategoryRestoreArtifactInvalid,
			Severity:    core.SeverityError,
			Message:     text(msgArtifactInvalid),
			Detail:      err.Error(),
			NextActions: []string{text(msgArtifactInvalidAction)},
		})
	}
}

// locationError classifies the shared containment check: a target/artifact
// overlap is a target mismatch, while an unusable or overlapping safety folder
// is a safety failure.
func locationError(err error) error {
	if errors.Is(err, ErrTargetMismatch) {
		return targetError(err)
	}
	return safetyLocationError(err)
}

func safetyLocationError(err error) error {
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryRestoreSafetyFailed,
		Severity:    core.SeverityError,
		Message:     text(msgSafetyDirInvalid),
		Detail:      err.Error(),
		NextActions: []string{text(msgSafetyDirInvalidAction)},
	})
}

func resolveSafetyDir(raw, project, artifactPath, cwd string, create bool) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return filepath.Join(filepath.Dir(artifactPath), "dcraft-safety"), nil
	}
	abs, err := expandPath(raw, cwd)
	if err != nil {
		return "", err
	}
	if create {
		return backup.ValidateOutputDir(abs, cwd)
	}
	if info, statErr := os.Stat(abs); statErr == nil {
		if !info.IsDir() {
			return "", fmt.Errorf("%w: %s is not a directory", ErrSafetyInvalid, abs)
		}
		resolved, evalErr := filepath.EvalSymlinks(abs)
		if evalErr != nil {
			return "", evalErr
		}
		return resolved, nil
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return "", statErr
	}
	return resolvePath(abs), nil
}

func buildPreview(project string, artifact Artifact, sel targetSelection, now time.Time) string {
	var b strings.Builder
	b.WriteString(text(msgPreviewHeader))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s\n", text(msgPreviewProject, project))
	fmt.Fprintf(&b, "%s\n", text(msgPreviewArtifact, artifact.Path, artifact.Manifest.CreatedAt.Local().Format("2006-01-02 15:04:05")))
	fmt.Fprintf(&b, "%s\n", text(msgPreviewBackup, artifact.Manifest.Totals.Entries, humanBytes(artifact.Manifest.Totals.Bytes)))
	if sel.source.Kind == data.KindBind {
		fmt.Fprintf(&b, "%s\n", text(msgPreviewBindTarget, sel.source.Name))
		if declared := strings.TrimSpace(sel.source.Declared); declared != "" && declared != sel.source.Name {
			fmt.Fprintf(&b, "%s\n", text(msgPreviewBindDeclared, declared))
		}
	} else {
		fmt.Fprintf(&b, "%s\n", text(msgPreviewTarget, sel.source.Key, sel.source.Name))
	}
	if sel.current.Entries > 0 || sel.current.Bytes > 0 {
		fmt.Fprintf(&b, "%s\n", text(msgPreviewCurrent, sel.current.Entries, humanBytes(sel.current.Bytes)))
	} else {
		b.WriteString(text(msgPreviewCurrentNone))
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "%s\n", text(msgPreviewSafety, sel.safetyDir))
	affected := sel.discovery.AffectedServices([]data.DataSource{sel.source})
	running := sel.discovery.RunningAmong(affected)
	fmt.Fprintf(&b, "%s\n", text(msgPreviewServices, joinOrNone(affected)))
	fmt.Fprintf(&b, "%s\n", text(msgPreviewRunning, joinOrNone(running)))
	fmt.Fprintf(&b, "%s\n", text(msgPreviewStopped, joinOrNone(difference(affected, running))))
	if sel.explicit {
		b.WriteString(text(msgPreviewExplicit))
		b.WriteString("\n")
	}
	if sel.explicitPath {
		b.WriteString(text(msgPreviewExplicitPath))
		b.WriteString("\n")
	}
	if len(sel.warnings) > 0 {
		b.WriteString(text(msgPreviewWarnings))
		b.WriteString("\n")
		for _, warning := range sel.warnings {
			fmt.Fprintf(&b, "  - %s\n", warning)
		}
	}
	b.WriteString(text(msgPreviewSteps))
	b.WriteString("\n")
	b.WriteString(text(msgPreviewLock))
	b.WriteString("\n")
	b.WriteString(text(msgOverwrite))
	b.WriteString("\n")
	if sel.source.Kind == data.KindBind {
		b.WriteString(text(msgBindReplace))
		b.WriteString("\n")
	}
	b.WriteString(text(msgInterrupt))
	b.WriteString("\n")
	b.WriteString(text(msgSafetyNotice))
	b.WriteString("\n")
	if sel.source.Kind == data.KindBind {
		b.WriteString(text(msgBindOwnershipNotice))
	} else {
		b.WriteString(text(msgOwnership))
	}
	return strings.TrimRight(b.String(), "\n")
}

func joinOrNone(values []string) string {
	if len(values) == 0 {
		return text(msgPreviewNone)
	}
	return strings.Join(values, ", ")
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

// WizardSteps lists complete artifacts found in the current folder and the
// conventional ./dcraft-backups folder, plus the current stack's volume keys.
// It changes nothing.
func (c *Controller) WizardSteps(ctx context.Context, in core.Invocation) (core.WizardSpec, error) {
	if c.cfg.Backend == nil || c.cfg.Names == nil {
		return core.WizardSpec{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(msgNoBackend),
			NextActions: []string{text(msgNoBackendAction)},
		})
	}
	cwd, err := os.Getwd()
	if err != nil {
		return core.WizardSpec{}, err
	}
	target := in.Target
	name, err := c.effectiveName(ctx, target)
	if err != nil {
		return core.WizardSpec{}, err
	}
	target.ProjectName = name
	discovery, err := backup.Discover(ctx, c.cfg.Backend, target, name)
	if err != nil {
		return core.WizardSpec{}, err
	}
	selectable := backup.SelectableSources(discovery.Sources)
	artifacts, _ := discoverArtifacts(cwd)
	// A stack with no volume or bind folder used to be a dead end here. It is
	// only a dead end when there is also no image artifact to restore: an image
	// is host-global and needs no target.
	if len(selectable) == 0 && !hasImageArtifact(artifacts) {
		return core.WizardSpec{}, core.Fail(core.Diagnostic{
			Category:    core.CategoryRestoreVolumeUnknown,
			Severity:    core.SeverityError,
			Message:     text(msgVolumeUnknown),
			Detail:      text(msgNoDataTargets),
			NextActions: []string{text(msgVolumeUnknownAction)},
		})
	}

	artifactStep := core.WizardStep{
		Name: "backup", Title: msgWizardArtifact, Prompt: msgWizardArtifactWhy,
	}
	if len(artifacts) == 0 {
		artifactStep.AllowCustom = true
		artifactStep.CustomHint = i18n.Msg("feature.restore.wizard.artifact.hint")
		artifactStep.Default = text(msgWizardArtifactDef)
	} else {
		for _, art := range artifacts {
			switch art.Manifest.Source.Kind {
			case data.KindImage:
				artifactStep.Options = append(artifactStep.Options, core.WizardOption{
					Value: art.Path,
					Label: i18n.Raw(fmt.Sprintf(text(msgTargetImageSummary), filepath.Base(art.Path), shortID(art.Manifest.Source.ImageID), art.Manifest.CreatedAt.Local().Format("2006-01-02 15:04"))),
				})
			case data.KindBind:
				artifactStep.Options = append(artifactStep.Options, core.WizardOption{
					Value: art.Path,
					Label: i18n.Raw(fmt.Sprintf(text(msgTargetFolderSummary), filepath.Base(art.Path), art.Manifest.Source.HostPath, art.Manifest.CreatedAt.Local().Format("2006-01-02 15:04"))),
				})
			default:
				artifactStep.Options = append(artifactStep.Options, core.WizardOption{
					Value: art.Path,
					Label: i18n.Raw(fmt.Sprintf(text(msgTargetVolumeSummary), filepath.Base(art.Path), art.Manifest.Source.VolumeKey, art.Manifest.Source.VolumeName, art.Manifest.CreatedAt.Local().Format("2006-01-02 15:04"))),
				})
			}
		}
	}

	targetStep := core.WizardStep{
		Name: "target", Title: msgWizardTarget, Prompt: msgWizardTargetWhy,
		// The automatic row is a real row so it can be described and read like
		// the others. It carries no value, which is what "nothing selected"
		// means, so checking nothing keeps the artifact's recorded target.
		Options: []core.WizardOption{{Value: "", Label: msgWizardTargetAuto}},
		Multi:   true,
	}
	for _, src := range selectable {
		if src.Kind == data.KindBind {
			targetStep.Options = append(targetStep.Options, core.WizardOption{
				Value: "bind:" + src.Name,
				Label: i18n.Raw(backup.DescribeSource(src)),
			})
			continue
		}
		targetStep.Options = append(targetStep.Options, core.WizardOption{
			Value: "volume:" + src.Key,
			Label: i18n.Msg(msgVolumeOption, src.Key, src.Name),
		})
	}
	c.cacheWizard(wizardCache{projectName: name, target: target, discovery: discovery})
	return core.WizardSpec{
		Title: msgWizardTitle,
		Steps: []core.WizardStep{
			artifactStep,
			targetStep,
			{
				Name: "safety", Title: msgWizardSafety, Prompt: msgWizardSafetyWhy,
				AllowCustom: true, CustomHint: msgWizardRecheck, Default: text(msgWizardSafetyDef),
			},
		},
	}, nil
}

// WizardPreview describes the effect of the collected answers without creating
// anything or stopping a service. Run re-resolves everything.
func (c *Controller) WizardPreview(answers map[string]string) (string, error) {
	cache := c.cachedWizard()
	if cache == nil {
		return "", core.Fail(core.Diagnostic{
			Category:    core.CategoryInternal,
			Severity:    core.SeverityError,
			Message:     text(msgReloadFailed),
			NextActions: []string{text(msgReloadFailedAct)},
		})
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	artifact, err := ValidateArtifact(answers["backup"], cwd)
	if err != nil {
		return "", artifactError(err)
	}
	if artifact.Manifest.Source.Kind == data.KindImage {
		return c.previewImage(context.Background(), artifact, cache)
	}
	targetAnswer := answers["target"]
	if strings.TrimSpace(targetAnswer) == "" {
		targetAnswer = answers["volume"]
	}
	volumes, binds := ParseWizardTarget(targetAnswer)
	var source data.DataSource
	switch artifact.Manifest.Source.Kind {
	case data.KindVolume:
		if len(binds) > 0 {
			return "", targetError(fmt.Errorf("%w: %s", ErrTargetMismatch, text(msgWizardVolumeBackup)))
		}
		requested := ""
		if len(volumes) > 0 {
			requested = volumes[0]
		}
		source, err = selectVolumeSource(cache.discovery.Sources, requested, artifact.Manifest)
	case data.KindBind:
		if len(volumes) > 0 {
			return "", targetError(fmt.Errorf("%w: %s", ErrTargetMismatch, text(msgWizardBindBackup)))
		}
		requested := ""
		if len(binds) > 0 {
			requested = binds[0]
		}
		source, err = selectBindSource(cache.discovery, requested, artifact.Manifest)
	default:
		err = targetError(fmt.Errorf("%w: %s artifact", ErrTargetUnsupported, artifact.Manifest.Source.Kind))
	}
	if err != nil {
		return "", err
	}
	explicit := false
	explicitPath := answers["allow-path-mismatch"] == "true"
	var dest Destination
	var warnings []string
	if source.Kind == data.KindBind {
		bind := NewBindDestination(c.cfg.Backend, source, cache.target, cache.projectName)
		bind.explicitPath = explicitPath
		warnings, err = bind.Match(artifact.Manifest, explicit)
		dest = bind
	} else {
		volume := NewVolumeDestination(c.cfg.Backend, source, cache.target, cache.projectName)
		warnings, err = volume.Match(artifact.Manifest, explicit)
		dest = volume
	}
	if err != nil {
		return "", targetError(err)
	}
	safetyDir, err := resolveSafetyDir(answers["safety"], cache.projectName, artifact.Path, cwd, false)
	if err != nil {
		return "", safetyLocationError(err)
	}
	if err := ValidateLocation(dest, artifact.Path, safetyDir); err != nil {
		return "", locationError(err)
	}
	if source.Kind == data.KindBind {
		if within(artifact.Path, dest.Name()) {
			return "", targetError(fmt.Errorf("%w: %s", ErrTargetMismatch, text(msgTargetInsideBackup)))
		}
		if within(safetyDir, dest.Name()) {
			return "", safetyLocationError(fmt.Errorf("%w: %s", ErrSafetyInvalid, text(msgTargetInsideSafety)))
		}
	}
	sel := targetSelection{
		discovery: cache.discovery, source: source, dest: dest, safetyDir: safetyDir,
		explicit: explicit, explicitPath: explicitPath, warnings: warnings,
	}
	return buildPreview(cache.projectName, artifact, sel, c.cfg.Clock.Now()), nil
}

type wizardCache struct {
	projectName string
	target      core.Target
	discovery   backup.Discovery
}

func (c *Controller) cacheWizard(cache wizardCache) {
	c.wizardMu.Lock()
	defer c.wizardMu.Unlock()
	c.wizardCache = &cache
}

func (c *Controller) cachedWizard() *wizardCache {
	c.wizardMu.Lock()
	defer c.wizardMu.Unlock()
	return c.wizardCache
}

// discoverArtifacts scans the current folder and the conventional backup
// folder. Only complete, supported artifacts are offered; both named-volume
// and bind-folder backups are valid restore inputs.
func discoverArtifacts(cwd string) ([]backup.Artifact, error) {
	var all []backup.Artifact
	seen := map[string]bool{}
	for _, root := range []string{cwd, filepath.Join(cwd, "dcraft-backups")} {
		artifacts, err := backup.List(root)
		if err != nil {
			continue
		}
		for _, art := range artifacts {
			if seen[art.Path] {
				continue
			}
			switch art.Manifest.Source.Kind {
			case data.KindVolume, data.KindBind, data.KindImage:
			default:
				continue
			}
			seen[art.Path] = true
			all = append(all, art)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Manifest.CreatedAt.After(all[j].Manifest.CreatedAt) })
	if len(all) > 20 {
		all = all[:20]
	}
	return all, nil
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for n/div >= unit && exp < 4 {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
