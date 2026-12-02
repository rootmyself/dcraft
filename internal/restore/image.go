package restore

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/rootmyself/dcraft/internal/backup"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/state"
)

// Stable image stage names. They are published in the report, the reporter
// and the failure detail, so one constant keeps them in step.
const (
	stageLoadImage   = "load_image"
	stageApplyTags   = "apply_tags"
	stageVerifyImage = "verify_image"
	stageSelectImage = "select_image"
	stageCoordinate  = "coordinate"
)

// imageTarget is the resolved image restore input: the artifact's recorded
// identity plus the observed host state. It is deliberately not a Destination:
// an image has no folder to empty, no safety backup and no service to stop.
type imageTarget struct {
	source       backup.Source
	currentID    string
	projectName  string
	conflictRefs []string
	sameID       bool
	warnings     []string
}

// hasConflict reports a recorded tag that already points at another image.
// The conflicting references are the single source of that fact.
func (t imageTarget) hasConflict() bool { return len(t.conflictRefs) > 0 }

// runImage restores one image artifact. It reuses the controller's lock,
// artifact validation, approval and report types, but it never touches the
// volume/bind destination, executor or safety sequence.
func (c *Controller) runImage(ctx context.Context, in core.Invocation, artifact Artifact) (any, error) {
	if err := validateImageFlags(in); err != nil {
		return nil, err
	}
	replace := in.BoolOption("replace-image")

	var lock *state.StackLock
	err := core.RunStage(in.Reporter, stageCoordinate, text(msgStageCoordinate), func() error {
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

	projectName, err := c.effectiveName(ctx, in.Target)
	if err != nil {
		return core.Plan{}, err
	}
	target, err := c.resolveImageTarget(ctx, in.Reporter, projectName, artifact)
	if err != nil {
		return nil, err
	}
	if target.hasConflict() && !replace {
		return nil, imageConflictError(target)
	}

	report := ExecutionReport{
		ProjectName:      target.projectName,
		TargetKind:       data.KindImage,
		ArtifactPath:     artifact.Path,
		BackupContent:    ContentSummary{Bytes: artifact.Manifest.Data.SizeBytes},
		AffectedServices: append([]string{}, artifact.Manifest.Source.Services...),
		RunningBefore:    []string{},
		Stopped:          []string{},
		Restarted:        []string{},
		DataState:        DataUntouched,
		Warnings:         append([]string{}, target.warnings...),
		Notices:          []string{},
	}
	report.ImageID = artifact.Manifest.Source.ImageID
	report.ImageRefs = append([]string{}, artifact.Manifest.Source.ImageRefs...)
	report.ImageLoaded = false
	report.Stage = stageLoadImage
	c.last.set(report)

	if err := core.RunStage(in.Reporter, stageLoadImage, text(msgImageStageLoad), func() error {
		if hashErr := CheckArtifactData(artifact); hashErr != nil {
			return imageIntegrityError(hashErr, &report)
		}
		report.DataState = DataUncertain
		res, loadErr := c.cfg.Backend.LoadImage(ctx, artifact.Path)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if loadErr != nil {
			return imageLoadError(loadErr, res.Output, &report)
		}
		if err := checkLoadedImage(artifact.Manifest.Source.ImageID, res.IDs); err != nil {
			return imageVerifyError(err, &report)
		}
		return nil
	}); err != nil {
		c.last.set(report)
		return nil, err
	}
	// The bytes are verified in the local store from here on, so a later tag
	// failure must not claim the load failed. ImageLoaded and DataState stay
	// true; the tag error names what is still missing.
	report.DataState = DataReplaced
	report.ImageLoaded = true
	report.Stage = stageApplyTags

	if err := core.RunStage(in.Reporter, stageApplyTags, text(msgImageStageTag), func() error {
		for _, ref := range artifact.Manifest.Source.ImageRefs {
			if tagErr := c.cfg.Backend.TagImage(ctx, artifact.Manifest.Source.ImageID, ref); tagErr != nil {
				return imageTagError(tagErr, &report)
			}
		}
		return nil
	}); err != nil {
		c.last.set(report)
		return nil, err
	}

	report.Stage = stageVerifyImage
	if err := core.RunStage(in.Reporter, stageVerifyImage, text(msgImageStageVerify), func() error {
		for _, ref := range artifact.Manifest.Source.ImageRefs {
			id, found, refErr := c.cfg.Backend.ImageRefID(ctx, ref)
			if refErr != nil {
				return imageVerifyError(refErr, &report)
			}
			if !found || id != artifact.Manifest.Source.ImageID {
				return imageVerifyError(fmt.Errorf("tag %q resolves to %q", ref, id), &report)
			}
		}
		return nil
	}); err != nil {
		c.last.set(report)
		return nil, err
	}

	report.Notices = append(report.Notices,
		text(msgImageNoSafety), text(msgImageNoStop), text(msgImageNoAutoUp), text(msgImageNoDelete), text(msgImageRegistryLimit),
	)
	c.last.set(report)
	return Payload{Restore: Report{ExecutionReport: report}}, nil
}

// validateImageFlags rejects the flags that only exist for volume/bind restore
// and states the image-only flags. The safety-output flag is accepted and
// ignored: image restore has no safety backup, which the report states.
func validateImageFlags(in core.Invocation) error {
	if strings.TrimSpace(in.Option("volume")) != "" {
		return invalidOptionError(text(msgImageFlagVolume))
	}
	if strings.TrimSpace(in.Option("bind")) != "" {
		return invalidOptionError(text(msgImageFlagBind))
	}
	if in.BoolOption("allow-path-mismatch") {
		return invalidOptionError(text(msgImageFlagPathMismatch))
	}
	return nil
}

func invalidOptionError(message string) error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryInvalidOption,
		Severity:    core.SeverityError,
		Message:     message,
		NextActions: []string{text(msgImageFlagAction)},
	})
}

// resolveImageTarget reads the current host image store read-only and reports
// a tag/ID conflict, a same-ID image and the cross-project warning.
// resolveImageTarget is the shared read-only resolution. A nil reporter skips
// the stage so the wizard preview does not claim a restore stage ran.
func (c *Controller) resolveImageTarget(ctx context.Context, reporter core.Reporter, projectName string, artifact Artifact) (imageTarget, error) {
	resolved := imageTarget{source: artifact.Manifest.Source}
	resolved.projectName = projectName
	if projectName != resolved.source.Project {
		resolved.warnings = append(resolved.warnings, text(msgImagePreviewCrossProj))
	}
	resolve := func() error {
		exists, existsErr := c.cfg.Backend.ImageExists(ctx, resolved.source.ImageID)
		if existsErr != nil {
			return imageInspectError(existsErr)
		}
		resolved.sameID = exists
		for _, ref := range resolved.source.ImageRefs {
			id, found, refErr := c.cfg.Backend.ImageRefID(ctx, ref)
			if refErr != nil {
				return imageInspectError(refErr)
			}
			if !found {
				continue
			}
			if resolved.currentID == "" {
				resolved.currentID = id
			}
			if id != resolved.source.ImageID {
				resolved.conflictRefs = append(resolved.conflictRefs, ref)
			}
		}
		return nil
	}
	// nil is a valid reporter: core.RunStage then just calls resolve.
	if err := core.RunStage(reporter, stageSelectImage, text(msgImageStageSelect), resolve); err != nil {
		return resolved, err
	}
	return resolved, nil
}

// checkLoadedImage returns an error unless the recorded image ID appears in
// what docker load reported. A different ID is never success: the artifact
// recorded content identity.
func checkLoadedImage(want string, got []string) error {
	if len(got) == 0 {
		return fmt.Errorf("docker load reported no image ID")
	}
	for _, id := range got {
		if id == want {
			return nil
		}
	}
	return fmt.Errorf("loaded %v, want %s", got, want)
}

// planImage is the read-only image preview. It validates the flags and reads
// the observed host state, but it never locks, loads or tags anything.
func (c *Controller) planImage(ctx context.Context, in core.Invocation, artifact Artifact) (core.Plan, error) {
	if err := validateImageFlags(in); err != nil {
		return core.Plan{}, err
	}
	projectName, err := c.effectiveName(ctx, in.Target)
	if err != nil {
		return core.Plan{}, err
	}
	target, err := c.resolveImageTarget(ctx, in.Reporter, projectName, artifact)
	if err != nil {
		return core.Plan{}, err
	}
	text := buildImagePreview(target.projectName, artifact, target, in.BoolOption("replace-image"))
	return core.Plan{Text: i18n.Raw(text)}, nil
}

// previewImage is the read-only image preview used by the wizard. It ignores
// the target and safety answers: an image has no folder and no safety backup,
// and the preview says so instead of asking questions that do not apply.
func (c *Controller) previewImage(ctx context.Context, artifact Artifact, cache *wizardCache) (string, error) {
	// The wizard has no --replace-image answer of its own, so the image preview
	// states the conflict and points at the CLI flag. Approval alone never
	// grants a tag overwrite.
	target, err := c.resolveImageTarget(ctx, nil, cache.projectName, artifact)
	if err != nil {
		return "", err
	}
	return buildImagePreview(target.projectName, artifact, target, false), nil
}

func imageConflictError(target imageTarget) error {
	return core.Fail(core.Diagnostic{
		Category:    core.CategoryRestoreImageConflict,
		Severity:    core.SeverityError,
		Message:     text(msgImageConflict),
		Detail:      fmt.Sprintf(text(msgImageTagPlan), target.source.ImageRefs, target.currentID, target.source.ImageID),
		NextActions: []string{text(msgImageConflictAction)},
	})
}

func imageInspectError(err error) error {
	var failure *core.Error
	if errors.As(err, &failure) {
		return err
	}
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryRestoreFailed,
		Severity:    core.SeverityError,
		Message:     text(msgImageInspectFailed),
		Detail:      err.Error(),
		NextActions: []string{text(msgImageInspectFailedAction)},
	})
}

func imageIntegrityError(err error, report *ExecutionReport) error {
	detail := imageFailureDetail(report, "validate_artifact")
	detail = strings.TrimSpace(detail + "\n" + err.Error())
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryRestoreIntegrityFailed,
		Severity:    core.SeverityError,
		Message:     text(msgIntegrityFailed),
		Detail:      detail,
		NextActions: []string{text(msgIntegrityFailedAction)},
	})
}

func imageLoadError(err error, output string, report *ExecutionReport) error {
	detail := imageFailureDetail(report, stageLoadImage)
	detail = strings.TrimSpace(detail + "\n" + output + "\n" + err.Error())
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryRestoreFailed,
		Severity:    core.SeverityError,
		Message:     text(msgImageLoadFailed),
		Detail:      detail,
		NextActions: []string{text(msgImageLoadFailedAction)},
	})
}

func imageTagError(err error, report *ExecutionReport) error {
	detail := imageFailureDetail(report, stageApplyTags)
	detail = strings.TrimSpace(detail + "\n" + err.Error())
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryRestoreFailed,
		Severity:    core.SeverityError,
		Message:     text(msgImageTagFailed),
		Detail:      detail,
		NextActions: []string{text(msgImageTagFailedAction)},
	})
}

func imageVerifyError(err error, report *ExecutionReport) error {
	detail := imageFailureDetail(report, stageVerifyImage)
	detail = strings.TrimSpace(detail + "\n" + err.Error())
	return core.FailCause(err, core.Diagnostic{
		Category:    core.CategoryRestoreVerifyFailed,
		Severity:    core.SeverityError,
		Message:     text(msgImageVerifyFailed),
		Detail:      detail,
		NextActions: []string{text(msgImageVerifyFailedAction)},
	})
}

// imageFailureDetail states the honest image store state: nothing changed, a
// load may have partially applied, or the image is loaded but a tag is not
// pointing at it yet. It never claims the restore succeeded.
func imageFailureDetail(report *ExecutionReport, stage string) string {
	state := reportState(report)
	var b strings.Builder
	writeFailureHeader(&b, report, stage, state)
	if report != nil {
		if report.ImageID != "" {
			fmt.Fprintf(&b, "%s\n", text(msgImagePreviewIdentity, report.ImageID))
		}
		if len(report.ImageRefs) > 0 {
			fmt.Fprintf(&b, "%s\n", text(msgImagePreviewRefs, strings.Join(report.ImageRefs, ", ")))
		}
	}
	switch {
	case report != nil && report.ImageLoaded:
		b.WriteString(text(msgImageLoadedTagMissing))
	case state == DataUntouched:
		b.WriteString(text(msgRecoveryUntouched))
	case state == DataReplaced:
		b.WriteString(text(msgImageNoAutoUp))
	default:
		b.WriteString(text(msgImageLoadFailedAction))
	}
	return b.String()
}

// buildImagePreview is the read-only image restore plan. It shows identity,
// size, provenance, the observed host state and the exact sequence, and it
// never loads anything.
func buildImagePreview(project string, artifact Artifact, target imageTarget, replace bool) string {
	var b strings.Builder
	b.WriteString(text(msgImagePreviewHeader))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s\n", text(msgPreviewProject, project))
	fmt.Fprintf(&b, "%s\n", text(msgPreviewArtifact, artifact.Path, artifact.Manifest.CreatedAt.Local().Format("2006-01-02 15:04:05")))
	fmt.Fprintf(&b, "%s\n", text(msgImagePreviewSource, joinOrNone([]string{artifact.Manifest.Source.Project}), environmentLabel(artifact.Manifest.Source.Environment)))
	fmt.Fprintf(&b, "%s\n", text(msgImagePreviewIdentity, artifact.Manifest.Source.ImageID))
	fmt.Fprintf(&b, "%s\n", text(msgImagePreviewRefs, joinOrNone(artifact.Manifest.Source.ImageRefs)))
	fmt.Fprintf(&b, "%s\n", text(msgImagePreviewSize, humanBytes(artifact.Manifest.Data.SizeBytes)))
	fmt.Fprintf(&b, "%s\n", text(msgPreviewServices, joinOrNone(artifact.Manifest.Source.Services)))
	switch {
	case target.hasConflict() && replace:
		fmt.Fprintf(&b, "%s\n", text(msgImagePreviewReplaces, strings.Join(target.conflictRefs, ", "), target.currentID))
	case target.hasConflict():
		fmt.Fprintf(&b, "%s\n", text(msgImageConflictTags, strings.Join(target.conflictRefs, ", "), target.currentID))
	case target.sameID:
		b.WriteString(text(msgImagePreviewExisting))
		b.WriteString("\n")
	default:
		b.WriteString(text(msgImagePreviewMissing))
		b.WriteString("\n")
	}
	writeWarnings(&b, target.warnings)
	b.WriteString(text(msgImagePreviewSteps))
	b.WriteString("\n")
	b.WriteString(text(msgImageNoStop))
	b.WriteString("\n")
	b.WriteString(text(msgImageNoSafety))
	b.WriteString("\n")
	b.WriteString(text(msgImageNoAutoUp))
	return strings.TrimRight(b.String(), "\n")
}

// shortID is the list display form of a full engine ID. It matches the update
// plan's rule (drop the algorithm prefix, keep 16 characters) so one identity
// looks the same everywhere; the packages are separate, so the rule is stated
// once here rather than imported from a feature.
func shortID(id string) string {
	trimmed := strings.TrimPrefix(strings.TrimSpace(id), "sha256:")
	if len(trimmed) > 16 {
		trimmed = trimmed[:16]
	}
	return trimmed
}

// IsImageArtifact reports whether the given backup path names an image
// artifact. It reads only the manifest header, so the wizard can drop
// volume-only answers before the apply run. It is a reading of the same
// manifest.Source.Kind that ValidateArtifact checks; an unreadable path is not
// an image artifact and the controller reports the real diagnostic on apply.
func IsImageArtifact(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	cwd, err := os.Getwd()
	if err != nil {
		return false
	}
	path, err := expandPath(raw, cwd)
	if err != nil {
		return false
	}
	manifest, err := backup.ReadManifest(path)
	if err != nil {
		return false
	}
	return manifest.Source.Kind == data.KindImage
}

// environmentLabel renders the recorded environment, which is optional in a v2
// manifest, without printing an empty gap.
func environmentLabel(environment string) string {
	if strings.TrimSpace(environment) == "" {
		return text(msgPreviewNone)
	}
	return environment
}

// hasImageArtifact reports whether the wizard's artifact list contains an
// image, which is the one kind that needs no volume or bind target.
func hasImageArtifact(artifacts []backup.Artifact) bool {
	for _, art := range artifacts {
		if art.Manifest.Source.Kind == data.KindImage {
			return true
		}
	}
	return false
}
