package restore

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rootmyself/dcraft/internal/backup"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/i18n"
	restoreimpl "github.com/rootmyself/dcraft/internal/restore"
	"github.com/rootmyself/dcraft/internal/state"
)

type fakeNames struct{ name string }

func (f fakeNames) ReadProjectName(context.Context, core.Target) (string, error) {
	return f.name, nil
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type ampleSpace struct{}

func (ampleSpace) AvailableBytes(context.Context, string) (int64, error) { return 1 << 40, nil }

// fakeBackend is the published restore capability as the feature sees it. Only
// the image methods matter here; the volume half returns empty facts so the
// interface is satisfied without pretending to restore data.
type fakeBackend struct {
	imageID string
	refs    map[string]string
	tagged  []string
}

func (f *fakeBackend) ProjectName(context.Context, core.Target) (string, error) { return "proj", nil }
func (f *fakeBackend) Sources(context.Context, core.Target) ([]data.DataSource, error) {
	return nil, nil
}
func (f *fakeBackend) ServiceRuntime(context.Context, core.Target) ([]data.ServiceRuntime, error) {
	return nil, nil
}
func (f *fakeBackend) VolumeConsumers(context.Context, core.Target, string) ([]data.ContainerConsumer, error) {
	return nil, nil
}
func (f *fakeBackend) BindConsumers(context.Context, core.Target, string) ([]data.ContainerConsumer, error) {
	return nil, nil
}
func (f *fakeBackend) StopServices(context.Context, core.Target, []string) (data.OpResult, error) {
	return data.OpResult{}, nil
}
func (f *fakeBackend) StartServices(context.Context, core.Target, []string) (data.OpResult, error) {
	return data.OpResult{}, nil
}
func (f *fakeBackend) ArchiveVolume(context.Context, core.Target, string, string) (data.OpResult, error) {
	return data.OpResult{}, nil
}
func (f *fakeBackend) HelperImage() string { return data.VolumeHelperImage }
func (f *fakeBackend) ImageSources(context.Context, core.Target) ([]data.DataSource, error) {
	return nil, nil
}
func (f *fakeBackend) InspectImage(context.Context, string) (data.ImageInfo, error) {
	return data.ImageInfo{ID: f.imageID}, nil
}
func (f *fakeBackend) SaveImage(context.Context, core.Target, string, string) (data.OpResult, error) {
	return data.OpResult{}, nil
}
func (f *fakeBackend) Redact(_ context.Context, _ core.Target, text string) string { return text }
func (f *fakeBackend) VolumeExists(context.Context, string) (bool, error)          { return true, nil }
func (f *fakeBackend) VolumeUsage(context.Context, string) (data.VolumeUsage, error) {
	return data.VolumeUsage{}, nil
}
func (f *fakeBackend) EmptyVolume(context.Context, string) (data.OpResult, error) {
	return data.OpResult{}, nil
}
func (f *fakeBackend) ExtractVolume(context.Context, string, string) (data.OpResult, error) {
	return data.OpResult{}, nil
}
func (f *fakeBackend) VerifyVolume(context.Context, string, string) (data.OpResult, error) {
	return data.OpResult{}, nil
}
func (f *fakeBackend) ImageExists(_ context.Context, id string) (bool, error) {
	return id == f.imageID, nil
}
func (f *fakeBackend) ImageRefID(_ context.Context, ref string) (string, bool, error) {
	id, ok := f.refs[ref]
	return id, ok, nil
}
func (f *fakeBackend) LoadImage(context.Context, string) (data.ImageLoadResult, error) {
	return data.ImageLoadResult{IDs: []string{f.imageID}}, nil
}
func (f *fakeBackend) TagImage(_ context.Context, imageID, ref string) error {
	f.tagged = append(f.tagged, ref)
	if f.refs == nil {
		f.refs = map[string]string{}
	}
	f.refs[ref] = imageID
	return nil
}

// newImageFeature wires the feature the way the assembly does, over the shared
// fake and a real per-stack lock in a private state folder.
func newImageFeature(t *testing.T, backend *fakeBackend) *Feature {
	t.Helper()
	stateDir := t.TempDir()
	if err := os.Chmod(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	return New(restoreimpl.New(restoreimpl.Config{
		Backend: backend,
		Names:   fakeNames{name: "proj"},
		Locks:   state.New(stateDir),
		Clock:   fixedClock{now: time.Unix(1700000000, 0)},
		Tool:    backup.Tool{Version: "test"},
		PID:     4242,
		Space:   ampleSpace{},
	}))
}

func TestRestoreDeclaresAReplaceImageFlag(t *testing.T) {
	feature := newImageFeature(t, &fakeBackend{})
	var flag *core.Flag
	flags := feature.Descriptor().Flags
	for i := range flags {
		if flags[i].Name == "replace-image" {
			flag = &flags[i]
		}
	}
	if flag == nil {
		t.Fatal("restore has no --replace-image flag")
	}
	if flag.Kind != core.FlagBool {
		t.Fatalf("--replace-image kind = %v", flag.Kind)
	}
	if flag.Required {
		t.Fatal("--replace-image must be optional")
	}
}

func TestImageRestoreRunsThroughTheFeatureOnAnImageArtifact(t *testing.T) {
	dir, manifest := imageArtifactFixture(t)
	backend := &fakeBackend{
		imageID: manifest.Source.ImageID,
		refs:    map[string]string{manifest.Source.ImageRefs[0]: manifest.Source.ImageID},
	}
	feature := newImageFeature(t, backend)
	payload, err := feature.Run(context.Background(), core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"backup": dir},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	report := payload.(restoreimpl.Payload).Restore
	if !report.ImageLoaded || report.ImageID != manifest.Source.ImageID {
		t.Fatalf("image report = %+v", report)
	}
	if len(backend.tagged) != 1 || backend.tagged[0] != manifest.Source.ImageRefs[0] {
		t.Fatalf("applied tags = %v", backend.tagged)
	}
}

func TestImageRestorePreviewShowsTheImagePlan(t *testing.T) {
	dir, manifest := imageArtifactFixture(t)
	backend := &fakeBackend{
		imageID: manifest.Source.ImageID,
		refs:    map[string]string{manifest.Source.ImageRefs[0]: manifest.Source.ImageID},
	}
	feature := newImageFeature(t, backend)
	plan, err := feature.Plan(context.Background(), core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"backup": dir},
	})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	for _, want := range []string{"이미지 복원 계획", "이미지 ID", "load"} {
		if !strings.Contains(plan.Text.String(i18n.MustNew()), want) {
			t.Fatalf("plan missing %q:\n%s", want, plan.Text.String(i18n.MustNew()))
		}
	}
	if len(backend.tagged) != 0 {
		t.Fatalf("read-only plan applied tags: %v", backend.tagged)
	}
}

// imageArtifactFixture builds a complete v2 image artifact outside the working
// directory so the test never depends on where it runs.
func imageArtifactFixture(t *testing.T) (string, backup.Manifest) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, backup.ImageFile), []byte("docker-save stream"), 0o600); err != nil {
		t.Fatal(err)
	}
	source := backup.Source{
		Kind: backup.KindImage, Project: "proj", ProjectDir: "/work/proj",
		ImageID:   "sha256:" + strings.Repeat("ab", 32),
		ImageRefs: []string{"acme/app:local"}, Services: []string{"app"},
	}
	manifest, err := backup.BuildImageArtifact(dir, source, backup.StackState{ProjectName: "proj"}, backup.Tool{Version: "test"}, time.Unix(1700000000, 0))
	if err != nil {
		t.Fatalf("BuildImageArtifact: %v", err)
	}
	return dir, manifest
}

// A reader can answer the volume target and safety questions, go back and
// switch the artifact to an image. The image path must not inherit that
// volume answer, or the apply run would be refused with invalid_option.
func TestImageWizardApplyDropsTheStaleVolumeTargetAnswer(t *testing.T) {
	dir, manifest := imageArtifactFixture(t)
	backend := &fakeBackend{
		imageID: manifest.Source.ImageID,
		refs:    map[string]string{manifest.Source.ImageRefs[0]: manifest.Source.ImageID},
	}
	feature := newImageFeature(t, backend)
	payload, err := feature.Run(context.Background(), core.Invocation{
		Target: core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{
			"wizard": "apply", "backup": dir,
			"target": "volume:data", "safety": "./dcraft-safety",
		},
	})
	if err != nil {
		t.Fatalf("image apply with a stale target answer: %v", err)
	}
	report := payload.(restoreimpl.Payload).Restore
	if !report.ImageLoaded {
		t.Fatalf("report = %+v", report)
	}
}

// The feature's WizardSteps must expose the image artifact and keep the same
// flow, so the TUI can select one and reach the image preview.
func TestImageWizardStepsListTheImageArtifact(t *testing.T) {
	dir, manifest := imageArtifactFixture(t)
	backend := &fakeBackend{
		imageID: manifest.Source.ImageID,
		refs:    map[string]string{manifest.Source.ImageRefs[0]: manifest.Source.ImageID},
	}
	feature := newImageFeature(t, backend)
	cwd := t.TempDir()
	t.Chdir(cwd)
	target := filepath.Join(cwd, "dcraft-backups", "dcraft-proj-image-app-20260101T000000Z")
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dir, target); err != nil {
		t.Fatal(err)
	}

	specAny, err := feature.Run(context.Background(), core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"wizard": "steps"},
	})
	if err != nil {
		t.Fatalf("steps: %v", err)
	}
	spec, ok := specAny.(core.WizardSpec)
	if !ok {
		t.Fatalf("steps payload = %T", specAny)
	}
	var values []string
	for _, option := range spec.Steps[0].Options {
		values = append(values, option.Value)
	}
	if !containsValue(values, target) {
		t.Fatalf("image artifact missing from the wizard: %v", values)
	}
	preview, err := feature.WizardPreview(map[string]string{
		"backup": target, "target": "volume:data", "safety": "./dcraft-safety",
	})
	if err != nil {
		t.Fatalf("WizardPreview: %v", err)
	}
	if !strings.Contains(preview, "이미지 복원 계획") {
		t.Fatalf("image artifact did not reach the image preview:\n%s", preview)
	}
}

func containsValue(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
