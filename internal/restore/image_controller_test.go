package restore

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rootmyself/dcraft/internal/backup"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/state"
)

// imageBackend builds the shared fake for the image path. The image exists
// under its exact ID, its recorded tag resolves to the same ID and a load
// reports that ID back, which is the success case every test narrows.
func imageBackend(t *testing.T) (*fakeBackend, string, string) {
	t.Helper()
	dir, manifest := writeImageArtifact(t, nil)
	return imageBackendFor(t, dir, manifest.Source.ImageID, manifest.Source.ImageRefs[0])
}

func imageBackendFor(t *testing.T, dir, id, ref string) (*fakeBackend, string, string) {
	t.Helper()
	backend := defaultBackend()
	backend.imageExists = true
	backend.imageRefs = map[string]string{ref: id}
	backend.loadedImageID = id
	return backend, dir, ref
}

func TestRunImageRestoreLoadsAndAppliesTheRecordedTags(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	controller, stages, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	in := restoreInvocation(t, t.TempDir(), artifact, nil)
	in.Reporter = stages

	payload, err := controller.Run(context.Background(), in)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	report := payload.(Payload).Restore
	if report.TargetKind != data.KindImage {
		t.Fatalf("target kind = %q", report.TargetKind)
	}
	if report.DataState != DataReplaced {
		t.Fatalf("data state = %s", report.DataState)
	}
	for _, want := range []string{"select_image", "load_image", "apply_tags", "verify_image"} {
		if !containsSubstring(stages.stages, want) {
			t.Fatalf("stage %q not reported: %v", want, stages.stages)
		}
	}
	// An image restore never stops, empties, extracts or verifies a volume.
	for _, event := range backend.events {
		switch {
		case strings.HasPrefix(event, "stop:"), strings.HasPrefix(event, "start:"),
			event == "empty", strings.HasPrefix(event, "extract:"), event == "verify":
			t.Fatalf("image restore ran a volume step: %v", backend.events)
		}
	}
}

func TestRunImageRestoreRefusesATagConflictWithoutReplaceImage(t *testing.T) {
	backend, artifact, ref := imageBackend(t)
	other := "sha256:" + strings.Repeat("cd", 32)
	backend.imageRefs[ref] = other
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})

	_, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil))
	if err == nil || !hasCategory(err, core.CategoryRestoreImageConflict) {
		t.Fatalf("tag conflict err = %v", err)
	}
	for _, event := range backend.events {
		if strings.HasPrefix(event, "load-image") {
			t.Fatalf("tag conflict loaded an image: %v", backend.events)
		}
	}
}

func TestRunImageRestoreReplaceImageAllowsTheTagMove(t *testing.T) {
	backend, artifact, ref := imageBackend(t)
	backend.imageRefs[ref] = "sha256:" + strings.Repeat("cd", 32)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})

	_, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, map[string]string{"replace-image": "true"}))
	if err != nil {
		t.Fatalf("Run with --replace-image: %v", err)
	}
}

func TestRunImageRestoreRefusesVolumeAndBindFlags(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	for _, extra := range []map[string]string{{"volume": "data"}, {"bind": "/tmp"}} {
		_, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, extra))
		if err == nil || !hasCategory(err, core.CategoryInvalidOption) {
			t.Fatalf("%v err = %v", extra, err)
		}
	}
}

func TestRunImageRestoreRefusesAVolumeArtifactWithReplaceImage(t *testing.T) {
	artifact, _ := writeArtifact(t, referenceEntries(), nil)
	backend := defaultBackend()
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	_, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, map[string]string{"replace-image": "true"}))
	if err == nil || !hasCategory(err, core.CategoryInvalidOption) {
		t.Fatalf("volume artifact with --replace-image err = %v", err)
	}
}

func TestRunImageRestoreIgnoresTheSafetyOutputFlag(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	payload, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, map[string]string{"safety-output": t.TempDir()}))
	if err != nil {
		t.Fatalf("Run with --safety-output: %v", err)
	}
	report := payload.(Payload).Restore
	if report.SafetyBackup != "" {
		t.Fatalf("image restore reported a safety backup: %q", report.SafetyBackup)
	}
	var warned bool
	for _, notice := range report.Notices {
		if strings.Contains(notice, "안전 백업") {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("image restore did not state the skipped safety step: %v", report.Notices)
	}
}

func TestRunImageRestoreRefusesAnUnverifiedLoad(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	backend.loadedImageID = "sha256:" + strings.Repeat("ee", 32)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	_, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil))
	if err == nil || !hasCategory(err, core.CategoryRestoreVerifyFailed) {
		t.Fatalf("unverified load err = %v", err)
	}
	report := controller.LastReport()
	if report.DataState != DataUncertain {
		t.Fatalf("data state = %s, want an honest partial state", report.DataState)
	}
}

func TestRunImageRestoreReportsAFailedLoadWithPartialEffectGuidance(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	backend.loadErr = errors.New("unexpected EOF")
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	_, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil))
	if err == nil || !hasCategory(err, core.CategoryRestoreFailed) {
		t.Fatalf("load failure err = %v", err)
	}
	detail := errorDetail(err)
	if !strings.Contains(detail, "이미지") {
		t.Fatalf("load failure detail = %q", detail)
	}
}

func TestRunImageRestoreWarnsForAnotherProject(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	controller, _, _ := newRestoreController(t, backend, "other", &fakeSpace{available: 1 << 30})
	payload, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil))
	if err != nil {
		t.Fatalf("cross-project Run: %v", err)
	}
	report := payload.(Payload).Restore
	if len(report.Warnings) == 0 {
		t.Fatal("cross-project image restore did not warn")
	}
}

func TestPlanImageIsReadOnlyAndShowsTheLimits(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	plan, err := controller.Plan(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	for _, want := range []string{"이미지", "load", "up"} {
		if !strings.Contains(plan.Text.String(core.DefaultCatalog()), want) {
			t.Fatalf("image plan missing %q:\n%s", want, plan.Text.String(core.DefaultCatalog()))
		}
	}
	for _, event := range backend.events {
		if strings.HasPrefix(event, "load-image") || strings.HasPrefix(event, "stop:") {
			t.Fatalf("read-only plan changed the host: %v", backend.events)
		}
	}
}

func TestImageRestoreRequiresTheStackLockBeforeLoading(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	stateDir := t.TempDir()
	if err := os.Chmod(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	locks := state.New(stateDir)
	in := restoreInvocation(t, t.TempDir(), artifact, nil)
	held, err := locks.AcquireStackLock(context.Background(), in.Target, state.LockHolder{Action: "up", PID: 1})
	if err != nil {
		t.Fatalf("acquire test lock: %v", err)
	}
	defer func() { _ = held.Release() }()
	controller := New(Config{
		Backend: backend, Names: fakeNames{name: "proj"}, Locks: locks,
		Clock: fixedClock{now: time.Unix(1700000000, 0)}, Tool: backup.Tool{Version: "test"},
		PID: 4242, Space: &fakeSpace{available: 1 << 30},
	})
	_, runErr := controller.Run(context.Background(), in)
	if runErr == nil || !hasCategory(runErr, core.CategoryStackBusy) {
		t.Fatalf("busy stack err = %v", runErr)
	}
	for _, event := range backend.events {
		if strings.HasPrefix(event, "load-image") {
			t.Fatalf("busy stack loaded an image: %v", backend.events)
		}
	}
}

// The cancellation diagnostic and the report both come from LastReport, so the
// image path must keep its stage and the current stack name honest as it moves.
func TestImageRestoreReportKeepsItsStageAndStackName(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	backend.loadedImageID = "sha256:" + strings.Repeat("ee", 32)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	if _, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil)); err == nil {
		t.Fatal("unverified load was accepted")
	}
	report := controller.LastReport()
	if report.Stage != "load_image" {
		t.Fatalf("stage = %q, want load_image", report.Stage)
	}
	if report.ProjectName != "proj" {
		t.Fatalf("project name = %q, want the current stack", report.ProjectName)
	}
	diagnostic := controller.CanceledDiagnostic()
	if !strings.Contains(diagnostic.Message, "load_image") {
		t.Fatalf("cancellation diagnostic lost the image stage: %q", diagnostic.Message)
	}
}

// A verified load followed by a tag failure must not claim the image is
// missing: the bytes are in the store, only the tag is not applied.
func TestRunImageRestoreReportsAVerifiedLoadWithAFailedTag(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	backend.tagErr = errors.New("Error response from daemon: invalid reference format")
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	_, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil))
	if err == nil || !hasCategory(err, core.CategoryRestoreFailed) {
		t.Fatalf("tag failure err = %v", err)
	}
	report := controller.LastReport()
	if !report.ImageLoaded || report.DataState != DataReplaced {
		t.Fatalf("a verified load was reported as missing: %+v", report)
	}
	if !strings.Contains(errorDetail(err), "load·검증됨") {
		t.Fatalf("tag failure lost the partial-effect guidance:\n%s", errorDetail(err))
	}
}

func TestRunImageRestoreNamesTheFlagTheUserActuallyPassed(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	_, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, map[string]string{"allow-path-mismatch": "true"}))
	if err == nil || !hasCategory(err, core.CategoryInvalidOption) {
		t.Fatalf("path-mismatch flag err = %v", err)
	}
	if detail := errorText(err); !strings.Contains(detail, "--allow-path-mismatch") {
		t.Fatalf("diagnostic named the wrong flag: %q", detail)
	}
}

// The plan states a live conflict, and after --replace-image it must not keep
// claiming the restore would be refused.
func TestImagePlanStatesTheConflictWithAndWithoutTheOverride(t *testing.T) {
	backend, artifact, ref := imageBackend(t)
	backend.imageRefs[ref] = "sha256:" + strings.Repeat("cd", 32)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})

	plan, err := controller.Plan(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if !strings.Contains(plan.Text.String(core.DefaultCatalog()), "없이는 복원하지 않음") {
		t.Fatalf("plan did not state the conflict:\n%s", plan.Text.String(core.DefaultCatalog()))
	}

	plan, err = controller.Plan(context.Background(), restoreInvocation(t, t.TempDir(), artifact, map[string]string{"replace-image": "true"}))
	if err != nil {
		t.Fatalf("Plan with --replace-image: %v", err)
	}
	if strings.Contains(plan.Text.String(core.DefaultCatalog()), "없이는 복원하지 않음") {
		t.Fatalf("plan kept the refusal after the override:\n%s", plan.Text.String(core.DefaultCatalog()))
	}
	if !strings.Contains(plan.Text.String(core.DefaultCatalog()), "태그 교체") {
		t.Fatalf("plan did not state the explicit replacement:\n%s", plan.Text.String(core.DefaultCatalog()))
	}
}

// A successful --replace-image run must not carry a warning that says the
// conflict was refused.
func TestRunImageRestoreReplaceImageDoesNotWarnAboutARefusal(t *testing.T) {
	backend, artifact, ref := imageBackend(t)
	backend.imageRefs[ref] = "sha256:" + strings.Repeat("cd", 32)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	payload, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, map[string]string{"replace-image": "true"}))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, warning := range payload.(Payload).Restore.Warnings {
		if strings.Contains(warning, "복원하지 않음") {
			t.Fatalf("successful replacement warned about a refusal: %v", payload.(Payload).Restore.Warnings)
		}
	}
}

// The preview states provenance (project and environment) for every artifact.
func TestImagePreviewStatesTheSourceProjectAndEnvironment(t *testing.T) {
	dir, manifest := writeImageArtifact(t, func(src *backup.Source) {
		src.Project = "other"
		src.Environment = "staging"
	})
	backend, _, _ := imageBackendFor(t, dir, manifest.Source.ImageID, manifest.Source.ImageRefs[0])
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	plan, err := controller.Plan(context.Background(), restoreInvocation(t, t.TempDir(), dir, nil))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	for _, want := range []string{"other", "staging"} {
		if !strings.Contains(plan.Text.String(core.DefaultCatalog()), want) {
			t.Fatalf("plan missing %q:\n%s", want, plan.Text.String(core.DefaultCatalog()))
		}
	}
}

// errorText includes the user-facing message, which is where a usage refusal
// states the flag it is about.
func errorText(err error) string {
	var ce *core.Error
	if !errors.As(err, &ce) {
		return err.Error()
	}
	var b strings.Builder
	for _, d := range ce.AllDiagnostics() {
		b.WriteString(d.Message)
		b.WriteString("\n")
		b.WriteString(d.Detail)
		b.WriteString("\n")
	}
	return b.String()
}

// A conflicted tag must show what it currently points at, so the preview is
// honest about the observed host state rather than only naming the ref.
func TestImagePlanShowsTheConflictingImageID(t *testing.T) {
	backend, artifact, ref := imageBackend(t)
	other := "sha256:" + strings.Repeat("cd", 32)
	backend.imageRefs[ref] = other
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	plan, err := controller.Plan(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if !strings.Contains(plan.Text.String(core.DefaultCatalog()), other) {
		t.Fatalf("plan does not show the current image ID:\n%s", plan.Text.String(core.DefaultCatalog()))
	}
}

// The interactive result screen must describe an image restore, not claim a
// volume was replaced and a safety backup was made.
func TestImageDocumentDescribesTheImageResult(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	payload, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	doc := Document(core.Result{Data: payload})
	var text strings.Builder
	text.WriteString(doc.Title)
	for _, block := range doc.Blocks {
		text.WriteString("\n")
		text.WriteString(block.Text)
		for _, pair := range block.Pairs {
			text.WriteString("\n" + pair.Key + ": " + pair.Value)
		}
		for _, badge := range block.Badges {
			text.WriteString("\n" + badge.Text)
		}
	}
	got := text.String()
	for _, want := range []string{"이미지 복원 완료", "이미지 ID", "태그", "다음 up", "레지스트리"} {
		if !strings.Contains(got, want) {
			t.Fatalf("image document missing %q:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"교체 후 데이터 상태", "안전 백업:"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("image document claims volume restore (%q):\n%s", unwanted, got)
		}
	}
}

// The plan screen must refuse the image-only flag for a volume artifact, or a
// caller sees a preview for a run that will be rejected.
func TestPlanRefusesReplaceImageForAVolumeArtifact(t *testing.T) {
	artifact, _ := writeArtifact(t, referenceEntries(), nil)
	backend := defaultBackend()
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	_, err := controller.Plan(context.Background(), restoreInvocation(t, t.TempDir(), artifact, map[string]string{"replace-image": "true"}))
	if err == nil || !hasCategory(err, core.CategoryInvalidOption) {
		t.Fatalf("volume plan with --replace-image err = %v", err)
	}
	if len(backend.events) != 0 {
		t.Fatalf("refused plan touched the backend: %v", backend.events)
	}
}

// image_loaded is serialized even when false so automation can tell "not
// loaded" from "not applicable".
func TestImageReportSerializesImageLoadedFalse(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	backend.loadErr = errors.New("unexpected EOF")
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	if _, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil)); err == nil {
		t.Fatal("a failed load was accepted")
	}
	raw, err := json.Marshal(controller.LastReport())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"image_loaded":false`) {
		t.Fatalf("image_loaded false was omitted: %s", raw)
	}
}

// A canceled image restore must not print the volume cancellation text, which
// names a safety backup an image restore never makes.
func TestImageCancellationStatesItsOwnPartialEffect(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	backend.tagErr = errors.New("context canceled")
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	if _, err := controller.Run(context.Background(), restoreInvocation(t, t.TempDir(), artifact, nil)); err == nil {
		t.Fatal("tag failure was accepted")
	}
	diagnostic := controller.CanceledDiagnostic()
	if strings.Contains(diagnostic.Message, "안전 백업 위치") {
		t.Fatalf("image cancellation claimed a safety backup: %q", diagnostic.Message)
	}
	for _, want := range []string{"이미지", "안전 백업은 만들지 않음"} {
		if !strings.Contains(diagnostic.Message, want) {
			t.Fatalf("image cancellation missing %q: %q", want, diagnostic.Message)
		}
	}
}
