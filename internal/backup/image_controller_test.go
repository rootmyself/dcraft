package backup

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// imageFixture is one resolved image source: the engine ID plus the tags that
// resolved to it, as the data plane reports it.
func imageSource(key, id, service string, bytes int64, refs ...string) data.DataSource {
	return data.DataSource{
		Kind:       data.KindImage,
		Key:        key,
		Name:       key,
		Services:   []string{service},
		ImageID:    id,
		ImageRefs:  refs,
		ImageBytes: bytes,
	}
}

// defaultImages wires the fake SaveImage hook to write a stand-in docker-save
// stream, which is all the artifact path records by size and hash.
func (f *fakeBackend) defaultImages(t *testing.T) {
	f.saveImage = func(ref, dir string) error {
		return os.WriteFile(filepath.Join(dir, ImageFile), []byte("docker-save-stream:"+ref), 0o600)
	}
}

func TestRunSavesAnImageWithoutStoppingAnyService(t *testing.T) {
	projectDir := t.TempDir()
	output := filepath.Join(t.TempDir(), "backups")
	id := "sha256:" + strings.Repeat("ab", 32)
	backend := &fakeBackend{
		projectName: "proj",
		sources: []data.DataSource{
			imageSource("app", id, "app", 1<<20, "acme/app:local"),
		},
		runtime: []data.ServiceRuntime{{Service: "app", State: "running"}},
	}
	backend.defaultImages(t)
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), &fakeSpace{available: 1 << 30})

	payload, err := controller.Run(context.Background(), imageInvocation(t, projectDir, output, "app"))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	report := payload.(Payload).Backup
	if len(report.Stopped) != 0 || len(report.Restarted) != 0 {
		t.Fatalf("an image-only run changed services: stopped=%v restarted=%v", report.Stopped, report.Restarted)
	}
	if len(backend.stops) != 0 || len(backend.starts) != 0 {
		t.Fatalf("an image-only run called stop/start: %v %v", backend.stops, backend.starts)
	}
	if len(report.Artifacts) != 1 {
		t.Fatalf("artifacts = %+v", report.Artifacts)
	}
	artifact := report.Artifacts[0]
	if artifact.Source.Kind != data.KindImage || artifact.Source.ImageID != id {
		t.Fatalf("artifact source = %+v", artifact.Source)
	}
	if artifact.SHA256 == "" || artifact.SizeBytes == 0 || !artifact.Complete {
		t.Fatalf("artifact = %+v", artifact)
	}
	manifest, err := Verify(artifact.Path)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if manifest.FormatVersion != 2 || manifest.Source.Kind != data.KindImage {
		t.Fatalf("manifest = %+v", manifest)
	}
	if manifest.Data.File != ImageFile || manifest.Data.Format != DataFormatImage {
		t.Fatalf("manifest data = %+v", manifest.Data)
	}
	for _, notice := range []string{"서비스 중지 없음", "레지스트리 push", "load"} {
		if !containsNotice(report.Notices, notice) {
			t.Fatalf("image notice %q missing: %+v", notice, report.Notices)
		}
	}
	if !strings.Contains(strings.Join(backend.events, "\n"), "save-image:"+id) {
		t.Fatalf("save did not use the exact image ID: %v", backend.events)
	}
	entries, readErr := os.ReadDir(output)
	if readErr != nil {
		t.Fatal(readErr)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), PartialSuffix) {
			t.Fatalf("partial artifact left behind: %s", entry.Name())
		}
	}
}

// Two services on one image produce one artifact, and the manifest groups both
// services. This is the dedupe rule from the spec.
func TestRunGroupsTwoServicesOnOneImageIntoOneArtifact(t *testing.T) {
	projectDir := t.TempDir()
	output := filepath.Join(t.TempDir(), "backups")
	id := "sha256:" + strings.Repeat("cd", 32)
	backend := &fakeBackend{
		projectName: "proj",
		sources: []data.DataSource{
			imageSource("app", id, "app", 2<<20, "acme/app:local"),
			imageSource("worker", id, "worker", 2<<20, "acme/app:local"),
		},
		runtime: []data.ServiceRuntime{
			{Service: "app", State: "running"},
			{Service: "worker", State: "running"},
		},
	}
	backend.defaultImages(t)
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), &fakeSpace{available: 1 << 30})

	payload, err := controller.Run(context.Background(), imageInvocation(t, projectDir, output, "app", "worker"))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	report := payload.(Payload).Backup
	if len(report.Artifacts) != 1 {
		t.Fatalf("one image produced %d artifacts: %+v", len(report.Artifacts), report.Artifacts)
	}
	manifest, err := Verify(report.Artifacts[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	services := strings.Join(manifest.Source.Services, ",")
	if services != "app,worker" {
		t.Fatalf("grouped services = %q", services)
	}
	if len(manifest.Source.ImageRefs) != 1 || manifest.Source.ImageRefs[0] != "acme/app:local" {
		t.Fatalf("image refs = %v", manifest.Source.ImageRefs)
	}
}

func TestRunRefusesABuildOnlyImageWithAnActionableError(t *testing.T) {
	projectDir := t.TempDir()
	output := filepath.Join(t.TempDir(), "backups")
	backend := &fakeBackend{
		projectName: "proj",
		sources: []data.DataSource{
			{Kind: data.KindImage, Key: "builder", Name: "builder", Services: []string{"builder"}, BuildOnly: true},
		},
		runtime: []data.ServiceRuntime{{Service: "builder", State: "exited"}},
	}
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), &fakeSpace{available: 1 << 30})

	_, err := controller.Run(context.Background(), imageInvocation(t, projectDir, output, "builder"))
	if !hasCategory(err, core.CategoryBackupImageBuildOnly) {
		t.Fatalf("error = %v", err)
	}
	var ce *core.Error
	if errors.As(err, &ce) && len(ce.Diagnostics) > 0 {
		actions := strings.Join(ce.Diagnostics[0].NextActions, " ")
		if !strings.Contains(actions, "up") || !strings.Contains(actions, "build") {
			t.Fatalf("next actions do not name up/build: %q", actions)
		}
	}
	if len(backend.events) != 0 {
		t.Fatalf("build-only image caused work: %v", backend.events)
	}
}

func TestRunRefusesAnUnknownImageService(t *testing.T) {
	projectDir := t.TempDir()
	output := filepath.Join(t.TempDir(), "backups")
	backend := &fakeBackend{
		projectName: "proj",
		sources:     []data.DataSource{imageSource("app", "sha256:"+strings.Repeat("11", 32), "app", 1<<20)},
	}
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), &fakeSpace{available: 1 << 30})

	_, err := controller.Run(context.Background(), imageInvocation(t, projectDir, output, "nope"))
	if !hasCategory(err, core.CategoryBackupImageUnknown) {
		t.Fatalf("error = %v", err)
	}
	if len(backend.events) != 0 {
		t.Fatalf("unknown image caused work: %v", backend.events)
	}
}

// A mixed run keeps the volume stop rule and saves the image before the stop,
// so the payload is captured while the container is still running.
func TestRunSavesTheImageBeforeStoppingVolumes(t *testing.T) {
	projectDir := t.TempDir()
	output := filepath.Join(t.TempDir(), "backups")
	id := "sha256:" + strings.Repeat("22", 32)
	backend := &fakeBackend{
		projectName: "proj",
		sources: []data.DataSource{
			volumeSource("data", "proj_data", "app"),
			imageSource("app", id, "app", 1<<20),
		},
		runtime: []data.ServiceRuntime{{Service: "app", State: "running"}},
		consumers: map[string][]data.ContainerConsumer{
			"proj_data": {{Name: "proj-app-1", Project: "proj", Service: "app", State: "running"}},
		},
	}
	backend.defaultImages(t)
	backend.defaultArchive(t)
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), &fakeSpace{available: 1 << 30})

	in := invocation(t, projectDir, output, "data")
	in.OptionLists["image"] = []string{"app"}
	payload, err := controller.Run(context.Background(), in)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	report := payload.(Payload).Backup
	if len(report.Artifacts) != 2 {
		t.Fatalf("artifacts = %+v", report.Artifacts)
	}
	if strings.Join(report.Stopped, ",") != "app" || strings.Join(report.Restarted, ",") != "app" {
		t.Fatalf("stopped/restarted = %v/%v", report.Stopped, report.Restarted)
	}
	var saveAt, stopAt, archiveAt int = -1, -1, -1
	for i, event := range backend.events {
		switch {
		case strings.HasPrefix(event, "save-image:"):
			saveAt = i
		case strings.HasPrefix(event, "stop:"):
			stopAt = i
		case strings.HasPrefix(event, "archive:"):
			archiveAt = i
		}
	}
	if saveAt < 0 || stopAt < 0 || archiveAt < 0 {
		t.Fatalf("events = %v", backend.events)
	}
	if !(saveAt < stopAt && stopAt < archiveAt) {
		t.Fatalf("order must be image save -> stop -> volume archive: %v", backend.events)
	}
}

func TestRunFailsBeforeStartingWhenTheImageDoesNotFit(t *testing.T) {
	projectDir := t.TempDir()
	output := filepath.Join(t.TempDir(), "backups")
	id := "sha256:" + strings.Repeat("33", 32)
	const imageBytes = 10 << 20
	backend := &fakeBackend{
		projectName: "proj",
		sources:     []data.DataSource{imageSource("app", id, "app", imageBytes)},
		runtime:     []data.ServiceRuntime{{Service: "app", State: "running"}},
	}
	backend.defaultImages(t)
	space := &fakeSpace{available: 1 << 20}
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), space)

	_, err := controller.Run(context.Background(), imageInvocation(t, projectDir, output, "app"))
	if !hasCategory(err, core.CategoryBackupImageSpace) {
		t.Fatalf("error = %v", err)
	}
	if len(space.checked) == 0 {
		t.Fatal("free space was not checked")
	}
	if len(backend.events) != 0 {
		t.Fatalf("space failure still touched the stack: %v", backend.events)
	}
	entries, readErr := os.ReadDir(output)
	if readErr == nil && len(entries) != 0 {
		t.Fatalf("space failure left output: %v", entries)
	}
}

func TestRunDoesNotPublishAnImageWhoseSavePayloadIsEmpty(t *testing.T) {
	projectDir := t.TempDir()
	output := filepath.Join(t.TempDir(), "backups")
	id := "sha256:" + strings.Repeat("44", 32)
	backend := &fakeBackend{
		projectName: "proj",
		sources:     []data.DataSource{imageSource("app", id, "app", 1<<20)},
	}
	backend.saveImage = func(ref, dir string) error {
		return nil // writes nothing
	}
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), &fakeSpace{available: 1 << 30})

	_, err := controller.Run(context.Background(), imageInvocation(t, projectDir, output, "app"))
	if err == nil {
		t.Fatal("an empty image payload was published")
	}
	if artifacts, listErr := List(output); !errors.Is(listErr, os.ErrNotExist) {
		if listErr != nil {
			t.Fatal(listErr)
		}
		if len(artifacts) != 0 {
			t.Fatalf("empty payload listed as a valid backup: %+v", artifacts)
		}
	}
}

func TestRunReportsASaveFailureWithThePartialLocation(t *testing.T) {
	projectDir := t.TempDir()
	output := filepath.Join(t.TempDir(), "backups")
	id := "sha256:" + strings.Repeat("55", 32)
	backend := &fakeBackend{
		projectName: "proj",
		sources:     []data.DataSource{imageSource("app", id, "app", 1<<20)},
	}
	backend.saveImage = func(ref, dir string) error {
		return errors.New("docker save exited with status 1")
	}
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), &fakeSpace{available: 1 << 30})

	_, err := controller.Run(context.Background(), imageInvocation(t, projectDir, output, "app"))
	if !hasCategory(err, core.CategoryBackupImageFailed) {
		t.Fatalf("error = %v", err)
	}
	if !strings.Contains(errorDetail(err), ".partial") {
		t.Fatalf("partial location missing: %s", errorDetail(err))
	}
}

// A v1 artifact written by an older dcraft still verifies after the image work,
// so the compatibility promise is unchanged.
func TestImageWorkKeepsAV1VolumeArtifactRestorable(t *testing.T) {
	dir := t.TempDir()
	writeFixtureArchive(t, filepath.Join(dir, DataFile), referenceEntries())
	m := manifestForTest(t, dir)
	m.FormatVersion = FormatVersionV1
	if err := WriteManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	got, err := Verify(dir)
	if err != nil {
		t.Fatalf("Verify v1: %v", err)
	}
	if got.FormatVersion != FormatVersionV1 {
		t.Fatalf("version = %d", got.FormatVersion)
	}
}

func TestWizardStepsListImagesAfterVolumesAndBindsAndPreviewShowsTheLimits(t *testing.T) {
	projectDir := t.TempDir()
	bindDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	id := "sha256:" + strings.Repeat("66", 32)
	backend := &fakeBackend{
		projectName: "proj",
		sources: []data.DataSource{
			volumeSource("data", "proj_data", "app"),
			bindSource(bindDir, "worker"),
			imageSource("app", id, "app", 5<<20, "acme/app:local"),
		},
		runtime: []data.ServiceRuntime{{Service: "app", State: "running"}},
	}
	backend.defaultImages(t)
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), &fakeSpace{available: 1 << 30})
	in := invocation(t, projectDir, "")
	in.Options["wizard"] = "steps"
	spec, err := controller.WizardSteps(context.Background(), in)
	if err != nil {
		t.Fatalf("WizardSteps: %v", err)
	}
	options := spec.Steps[0].Options
	var values []string
	for _, option := range options {
		values = append(values, option.Value)
	}
	joined := strings.Join(values, "\n")
	volumeAt := strings.Index(joined, "volume:data")
	bindAt := strings.Index(joined, "bind:")
	imageAt := strings.Index(joined, "image:app")
	if volumeAt < 0 || bindAt < 0 || imageAt < 0 {
		t.Fatalf("wizard options = %v", values)
	}
	if !(volumeAt < bindAt && bindAt < imageAt) {
		t.Fatalf("image entries must come after volume and bind: %v", values)
	}
	var imageLabel string
	for _, option := range options {
		if option.Value == "image:app" {
			imageLabel = option.Label.String(i18n.MustNew())
		}
	}
	for _, want := range []string{"acme/app:local", "서비스 중지 없음", "5.0 MiB", shortImageID(id)} {
		if !strings.Contains(imageLabel, want) {
			t.Fatalf("image label %q missing %q", imageLabel, want)
		}
	}

	preview, err := controller.wizardPreview(map[string]string{
		"sources": "image:app",
		"output":  "./out",
	})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	for _, want := range []string{"이미지 app", shortImageID(id), "서비스 중지 없음", "5.0 MiB"} {
		if !strings.Contains(preview, want) {
			t.Fatalf("preview missing %q:\n%s", want, preview)
		}
	}
	if !strings.Contains(preview, "영향 서비스: "+text(msgPlanNoneRunning)) {
		t.Fatalf("image-only preview claims an affected service:\n%s", preview)
	}
	if !strings.Contains(preview, "실행 중(중지 예정): "+text(msgPlanNoneRunning)) {
		t.Fatalf("image-only preview claims a stop:\n%s", preview)
	}
}

func TestParseWizardSelectionKeepsImageValuesSeparate(t *testing.T) {
	volumes, binds, images := ParseWizardSelection("volume:data\nbind:/srv/app\nimage:app\nimage:worker\nplain")
	if strings.Join(volumes, ",") != "data" {
		t.Fatalf("volumes = %v", volumes)
	}
	if strings.Join(binds, ",") != "/srv/app" {
		t.Fatalf("binds = %v", binds)
	}
	if strings.Join(images, ",") != "app,worker" {
		t.Fatalf("images = %v", images)
	}
}

// The JSON report gains image kind, ID, tags and bytes while every existing
// volume/bind field keeps its name.
func TestReportJSONCarriesImageIdentityAndBytes(t *testing.T) {
	projectDir := t.TempDir()
	output := filepath.Join(t.TempDir(), "backups")
	id := "sha256:" + strings.Repeat("77", 32)
	backend := &fakeBackend{
		projectName: "proj",
		sources:     []data.DataSource{imageSource("app", id, "app", 1<<20, "acme/app:local")},
		runtime:     []data.ServiceRuntime{{Service: "app", State: "running"}},
	}
	backend.defaultImages(t)
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), &fakeSpace{available: 1 << 30})

	payload, err := controller.Run(context.Background(), imageInvocation(t, projectDir, output, "app"))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	backupDoc := doc["backup"].(map[string]any)
	artifacts := backupDoc["artifacts"].([]any)
	if len(artifacts) != 1 {
		t.Fatalf("artifacts = %v", artifacts)
	}
	artifact := artifacts[0].(map[string]any)
	source := artifact["source"].(map[string]any)
	if source["kind"] != "image" {
		t.Fatalf("kind = %v", source["kind"])
	}
	if source["image_id"] != id {
		t.Fatalf("image_id = %v", source["image_id"])
	}
	if refs, ok := source["image_refs"].([]any); !ok || len(refs) != 1 || refs[0] != "acme/app:local" {
		t.Fatalf("image_refs = %v", source["image_refs"])
	}
	if artifact["size_bytes"] == nil || artifact["sha256"] == "" {
		t.Fatalf("artifact bytes/hash missing: %v", artifact)
	}
	// Existing volume/bind fields stay present and unchanged.
	for _, key := range []string{"project_name", "output_dir", "sources", "affected_services", "stopped", "restarted", "notices"} {
		if _, ok := backupDoc[key]; !ok {
			t.Fatalf("existing field %q was removed: %v", key, backupDoc)
		}
	}
	if source["volume_key"] != nil || source["volume_name"] != nil || source["host_path"] != nil {
		t.Fatalf("image artifact reused a volume or path field: %v", source)
	}
}

// Present names the image kind and its ID for a human reader without claiming
// a file count it does not have.
func TestPresentShowsImageIdentityAndNoFileCount(t *testing.T) {
	id := "sha256:" + strings.Repeat("88", 32)
	report := Report{
		ProjectName:      "proj",
		OutputDir:        "/tmp/backups",
		Sources:          []Source{{Kind: data.KindImage, Project: "proj", ImageID: id, ImageRefs: []string{"acme/app:local"}, Services: []string{"app"}}},
		AffectedServices: []string{},
		Artifacts: []ArtifactReport{{
			Source:            Source{Kind: data.KindImage, Project: "proj", ImageID: id, Services: []string{"app"}, ImageRefs: []string{"acme/app:local"}},
			Path:              "/tmp/backups/dcraft-proj-image-app-20260101T000000Z",
			SizeBytes:         1 << 20,
			ArtifactSizeBytes: 1<<20 + 512,
			SHA256:            "abc",
			Complete:          true,
		}},
		SensitiveData: true,
		Notices:       []string{text(msgImageNoStopNotice)},
	}
	text := Present(core.Result{Outcome: core.OutcomeSuccess, Data: Payload{Backup: report}}, 0)
	for _, want := range []string{"이미지 app", "acme/app:local", id, "서비스 중지 없음"} {
		if !strings.Contains(text, want) {
			t.Fatalf("presenter missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "파일: 0") {
		t.Fatalf("image artifact reported a file count:\n%s", text)
	}
}

// SelectImageSources is the published selection rule: the request order is
// kept, duplicates are collapsed by ID, and a build-only service is refused.
func TestSelectImageSourcesDedupesByIDAndKeepsRequestOrder(t *testing.T) {
	idA := "sha256:" + strings.Repeat("a1", 32)
	idB := "sha256:" + strings.Repeat("b2", 32)
	images := []data.DataSource{
		imageSource("app", idA, "app", 100, "acme/app:local"),
		imageSource("worker", idA, "worker", 100, "acme/app:local"),
		imageSource("db", idB, "db", 50, "acme/db:local"),
		{Kind: data.KindImage, Key: "builder", Name: "builder", Services: []string{"builder"}, BuildOnly: true},
	}

	selected, err := SelectImageSources(images, []string{"db", "app", "worker", "app"})
	if err != nil {
		t.Fatalf("SelectImageSources: %v", err)
	}
	if len(selected) != 2 {
		t.Fatalf("selected = %+v", selected)
	}
	if selected[0].ImageID != idB || selected[1].ImageID != idA {
		t.Fatalf("request order not kept: %+v", selected)
	}
	if strings.Join(selected[1].Services, ",") != "app,worker" {
		t.Fatalf("grouped services = %v", selected[1].Services)
	}

	if _, err := SelectImageSources(images, []string{"builder"}); !errors.As(err, new(*BuildOnlyImageError)) {
		t.Fatalf("build-only service was not refused: %v", err)
	}
	if _, err := SelectImageSources(images, []string{"nope"}); !errors.As(err, new(*UnknownImageError)) {
		t.Fatalf("unknown service was not refused: %v", err)
	}
}

// US31: the report states total bytes and how many image artifacts it holds,
// so one number answers "how big was this backup" without summing rows.
func TestReportStatesTotalBytesAndImageCount(t *testing.T) {
	projectDir := t.TempDir()
	output := filepath.Join(t.TempDir(), "backups")
	id := "sha256:" + strings.Repeat("ab", 32)
	backend := &fakeBackend{
		projectName: "proj",
		sources:     []data.DataSource{imageSource("app", id, "app", 1<<20, "acme/app:local")},
		runtime:     []data.ServiceRuntime{{Service: "app", State: "running"}},
	}
	backend.defaultImages(t)
	controller, _ := newControllerWithSpace(t, backend, fakeNames{name: "proj"}, t.TempDir(), &fakeSpace{available: 1 << 30})

	payload, err := controller.Run(context.Background(), imageInvocation(t, projectDir, output, "app"))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	report := payload.(Payload).Backup
	if report.ImageCount != 1 {
		t.Fatalf("image_count = %d", report.ImageCount)
	}
	var sum int64
	for _, art := range report.Artifacts {
		sum += art.ArtifactSizeBytes
	}
	if report.TotalBytes != sum || report.TotalBytes <= 0 {
		t.Fatalf("total_bytes = %d, want %d", report.TotalBytes, sum)
	}
}
