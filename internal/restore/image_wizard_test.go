package restore

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// imageWizardController builds a controller whose cached discovery matches the
// fake stack, then returns the wizard steps it offers.
func imageWizardSteps(t *testing.T, backend *fakeBackend) core.WizardSpec {
	t.Helper()
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	spec, err := controller.WizardSteps(context.Background(), core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"wizard": "steps"},
	})
	if err != nil {
		t.Fatalf("WizardSteps: %v", err)
	}
	return spec
}

func wizardStep(t *testing.T, spec core.WizardSpec, name string) core.WizardStep {
	t.Helper()
	for _, step := range spec.Steps {
		if step.Name == name {
			return step
		}
	}
	t.Fatalf("wizard has no %q step: %+v", name, spec.Steps)
	return core.WizardStep{}
}

func optionValues(step core.WizardStep) []string {
	out := make([]string, 0, len(step.Options))
	for _, option := range step.Options {
		out = append(out, option.Value)
	}
	return out
}

// moveArtifact puts a fixture artifact directly below cwd so the wizard's
// working-directory scan can find it, and returns its new path.
func moveArtifact(t *testing.T, dir, cwd, name string) string {
	t.Helper()
	dst := filepath.Join(cwd, name)
	if err := os.Rename(dir, dst); err != nil {
		t.Fatalf("move artifact: %v", err)
	}
	return dst
}

func TestWizardOffersImageArtifactsInTheArtifactList(t *testing.T) {
	backend := defaultBackend()
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	cwd := t.TempDir()
	t.Chdir(cwd)
	// The wizard scans the working directory; seed both a volume and an image
	// artifact there so one list proves the ordering.
	volumeDir, _ := writeArtifact(t, referenceEntries(), nil)
	imageDir, _ := writeImageArtifact(t, nil)
	moved := moveArtifact(t, volumeDir, cwd, "dcraft-proj-volume-data-20260101T000000Z")
	movedImage := moveArtifact(t, imageDir, cwd, "dcraft-proj-image-app-20260101T000001Z")

	spec, stepsErr := controller.WizardSteps(context.Background(), core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"wizard": "steps"},
	})
	if stepsErr != nil {
		t.Fatalf("WizardSteps: %v", stepsErr)
	}
	artifact := wizardStep(t, spec, "backup")
	joined := strings.Join(optionValues(artifact), "\n")
	if !strings.Contains(joined, moved) {
		t.Fatalf("volume artifact missing from the list: %v", optionValues(artifact))
	}
	if !strings.Contains(joined, movedImage) {
		t.Fatalf("image artifact missing from the list: %v", optionValues(artifact))
	}
	var imageLabel string
	for _, option := range artifact.Options {
		if option.Value == movedImage {
			imageLabel = option.Label.String(i18n.MustNew())
		}
	}
	if !strings.Contains(imageLabel, "이미지") {
		t.Fatalf("image artifact label = %q", imageLabel)
	}
}

// The wizard keeps one flow for every artifact kind: the image artifact is
// chosen in the same list, and the volume-only answers are ignored by the image
// preview instead of being hidden by a separate branch.
func TestWizardKeepsTheSameFlowForAnImageOnlyStack(t *testing.T) {
	backend := defaultBackend()
	backend.sources = nil
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	cwd := t.TempDir()
	t.Chdir(cwd)
	imageDir, _ := writeImageArtifact(t, nil)
	imagePath := moveArtifact(t, imageDir, cwd, "dcraft-proj-image-app-20260101T000002Z")

	spec, err := controller.WizardSteps(context.Background(), core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"wizard": "steps"},
	})
	if err != nil {
		t.Fatalf("WizardSteps: %v", err)
	}
	var names []string
	for _, step := range spec.Steps {
		names = append(names, step.Name)
	}
	if strings.Join(names, ",") != "backup,target,safety" {
		t.Fatalf("wizard steps = %v", names)
	}
	if !strings.Contains(strings.Join(optionValues(wizardStep(t, spec, "backup")), "\n"), imagePath) {
		t.Fatal("image artifact missing from an image-only stack")
	}

	preview, previewErr := controller.WizardPreview(map[string]string{
		"backup": imagePath, "target": "volume:data", "safety": "./dcraft-safety",
	})
	if previewErr != nil {
		t.Fatalf("WizardPreview: %v", previewErr)
	}
	if !strings.Contains(preview, "이미지 복원 계획") {
		t.Fatalf("image artifact did not route to the image preview:\n%s", preview)
	}
}

func TestWizardImagePreviewSkipsTheVolumeStepsAndStatesTheLimits(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	if _, err := controller.WizardSteps(context.Background(), core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"wizard": "steps"},
	}); err != nil {
		t.Fatalf("WizardSteps: %v", err)
	}
	preview, err := controller.WizardPreview(map[string]string{"backup": artifact, "target": "", "safety": "./dcraft-safety"})
	if err != nil {
		t.Fatalf("WizardPreview: %v", err)
	}
	for _, want := range []string{"이미지 복원 계획", "load", "안전 백업", "up"} {
		if !strings.Contains(preview, want) {
			t.Fatalf("image preview missing %q:\n%s", want, preview)
		}
	}
	for _, event := range backend.events {
		if strings.HasPrefix(event, "load-image") || strings.HasPrefix(event, "tag-image") {
			t.Fatalf("read-only preview changed the host: %v", backend.events)
		}
	}
}

func TestWizardImageTargetStepIsPrefixedSoABindPathCannotBeAVolume(t *testing.T) {
	backend := defaultBackend()
	backend.sources = append(backend.sources, data.DataSource{
		Kind: data.KindBind, Name: "/host/data", Declared: "/host/data", Services: []string{"app"},
	})
	spec := imageWizardSteps(t, backend)
	target := wizardStep(t, spec, "target")
	values := optionValues(target)
	if len(values) == 0 || values[0] != "" {
		t.Fatalf("first target option = %v, want the artifact default", values)
	}
	for _, value := range values[1:] {
		if !strings.HasPrefix(value, "volume:") && !strings.HasPrefix(value, "bind:") {
			t.Fatalf("target option is not kind-prefixed: %q", value)
		}
	}
}

// The target answer is a volume/bind question. An image artifact is chosen by
// its own kind, so the answer is ignored rather than silently applied; the
// preview must say the volume steps are skipped.
func TestWizardIgnoresTheTargetAnswerForAnImageArtifact(t *testing.T) {
	backend, artifact, _ := imageBackend(t)
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	if _, err := controller.WizardSteps(context.Background(), core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"wizard": "steps"},
	}); err != nil {
		t.Fatalf("WizardSteps: %v", err)
	}
	preview, err := controller.WizardPreview(map[string]string{
		"backup": artifact, "target": "volume:data", "safety": t.TempDir(),
	})
	if err != nil {
		t.Fatalf("WizardPreview: %v", err)
	}
	if !strings.Contains(preview, text(msgImageNoSafety)) || !strings.Contains(preview, "이미지 복원 계획") {
		t.Fatalf("image preview did not state the skipped volume steps:\n%s", preview)
	}
	if strings.Contains(preview, "대상: data") {
		t.Fatalf("image preview applied the volume target answer:\n%s", preview)
	}
}

// An empty stack with no image artifact keeps the old, honest refusal: there
// is nothing this command could restore.
func TestWizardRefusesAnEmptyStackWithNoImageArtifact(t *testing.T) {
	backend := defaultBackend()
	backend.sources = nil
	controller, _, _ := newRestoreController(t, backend, "proj", &fakeSpace{available: 1 << 30})
	t.Chdir(t.TempDir())
	_, err := controller.WizardSteps(context.Background(), core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"wizard": "steps"},
	})
	if err == nil {
		t.Fatal("an empty stack with no restore input was accepted")
	}
	if !hasCategory(err, core.CategoryRestoreVolumeUnknown) {
		t.Fatalf("empty stack err = %v", err)
	}
}
