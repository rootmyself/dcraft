package backup

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	backupimpl "github.com/rootmyself/dcraft/internal/backup"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/state"
)

// fakeNames resolves a stable project name for the shared controller.
type fakeNames struct{ name string }

func (f fakeNames) ReadProjectName(context.Context, core.Target) (string, error) {
	return f.name, nil
}

// fakeBackend is the minimal data boundary the backup feature touches. The
// image methods matter here: --image and the wizard answer must both arrive at
// the same shared Run.
type fakeBackend struct {
	images []data.DataSource
}

func (f *fakeBackend) ProjectName(context.Context, core.Target) (string, error) { return "proj", nil }
func (f *fakeBackend) Sources(context.Context, core.Target) ([]data.DataSource, error) {
	return []data.DataSource{{
		Kind: data.KindVolume, Key: "data", Name: "proj_data",
		MountTargets: []string{"/data"}, Services: []string{"app"},
	}}, nil
}
func (f *fakeBackend) ServiceRuntime(context.Context, core.Target) ([]data.ServiceRuntime, error) {
	return []data.ServiceRuntime{{Service: "app", State: "running"}}, nil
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
	return f.images, nil
}
func (f *fakeBackend) InspectImage(context.Context, string) (data.ImageInfo, error) {
	if len(f.images) == 0 {
		return data.ImageInfo{}, core.Fail(core.Diagnostic{
			Category: core.CategoryBackupImageFailed, Severity: core.SeverityError, Message: "없음.",
		})
	}
	return data.ImageInfo{ID: f.images[0].ImageID, Bytes: f.images[0].ImageBytes}, nil
}
func (f *fakeBackend) SaveImage(context.Context, core.Target, string, string) (data.OpResult, error) {
	return data.OpResult{}, nil
}
func (f *fakeBackend) Redact(_ context.Context, _ core.Target, text string) string { return text }

// fakeClock pins artifact timestamps.
type fakeClock struct{}

func (fakeClock) Now() time.Time { return time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC) }

// fakeSpace reports ample free space so the preflight never masks the path
// under test.
type fakeSpace struct{}

func (fakeSpace) AvailableBytes(context.Context, string) (int64, error) { return 1 << 40, nil }

func newFeature(t *testing.T, backend *fakeBackend) *Feature {
	t.Helper()
	stateDir := t.TempDir()
	if err := os.Chmod(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	return New(backupimpl.New(backupimpl.Config{
		Backend: backend,
		Names:   fakeNames{name: "proj"},
		Locks:   state.New(stateDir),
		Clock:   fakeClock{},
		Space:   fakeSpace{},
	}))
}

func imageService(key, id string) data.DataSource {
	return data.DataSource{
		Kind: data.KindImage, Key: key, Name: key, Services: []string{key},
		ImageID: id, ImageRefs: []string{"acme/" + key + ":local"}, ImageBytes: 1 << 20,
	}
}

func TestWizardStepsIncludeImageOptionsAfterVolumes(t *testing.T) {
	imageID := "sha256:" + strings.Repeat("ab", 32)
	feature := newFeature(t, &fakeBackend{images: []data.DataSource{imageService("app", imageID)}})
	in := core.Invocation{
		Target:  core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{"wizard": "steps"},
	}
	specAny, err := feature.Run(context.Background(), in)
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
	joined := strings.Join(values, "\n")
	volumeAt := strings.Index(joined, "volume:data")
	imageAt := strings.Index(joined, "image:app")
	if volumeAt < 0 || imageAt < 0 {
		t.Fatalf("wizard options = %v", values)
	}
	if volumeAt > imageAt {
		t.Fatalf("image option must follow the volume option: %v", values)
	}
}

func TestBackupDeclaresARepeatableImageFlag(t *testing.T) {
	feature := newFeature(t, &fakeBackend{})
	flags := feature.Descriptor().Flags
	var imagesFlag *core.Flag
	for i := range flags {
		if flags[i].Name == "image" {
			imagesFlag = &flags[i]
		}
	}
	if imagesFlag == nil {
		t.Fatal("backup has no --image flag")
	}
	if imagesFlag.Kind != core.FlagList {
		t.Fatalf("--image must be repeatable: %+v", *imagesFlag)
	}
	if imagesFlag.Required {
		t.Fatal("--image must be optional")
	}
}

// The wizard answer reaches the same Run path as the CLI flag. An unknown
// service proves the image was parsed: a dropped answer would instead fail with
// backup_volume_required ("nothing selected").
func TestRunWizardApplyFeedsImageAnswersIntoTheSameRun(t *testing.T) {
	feature := newFeature(t, &fakeBackend{images: []data.DataSource{imageService("app", "sha256:"+strings.Repeat("cd", 32))}})
	_, err := feature.Run(context.Background(), core.Invocation{
		Target: core.Target{ProjectDir: t.TempDir()},
		Options: map[string]string{
			"wizard":  "apply",
			"sources": "image:missing",
			"output":  t.TempDir(),
		},
	})
	if err == nil {
		t.Fatal("expected an unknown image service to fail")
	}
	if !strings.Contains(err.Error(), "backup_image_unknown") {
		t.Fatalf("image answer was dropped before Run: %v", err)
	}
}
