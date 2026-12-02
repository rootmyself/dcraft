package backup

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// imageSourceFixture is a complete image identity as the backup path records
// it: the authoritative engine ID plus the tags that resolved to it.
func imageSourceFixture() Source {
	return Source{
		Kind:       KindImage,
		Project:    "proj",
		ProjectDir: "/work/proj",
		ImageID:    "sha256:" + strings.Repeat("ab", 32),
		ImageRefs:  []string{"ghcr.io/acme/app:staging", "acme/app:local"},
		Services:   []string{"app", "worker"},
	}
}

// writeImagePayload writes a stand-in docker-save stream. dcraft never parses
// it, so arbitrary bytes with the right size and hash are enough.
func writeImagePayload(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ImageFile), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestBuildImageArtifactPublishesAVerifiableV2Artifact(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "image.partial")
	if err := EnsureEmptyDir(dir); err != nil {
		t.Fatal(err)
	}
	writeImagePayload(t, dir, "docker-save-stream-bytes")

	m, err := BuildImageArtifact(dir, imageSourceFixture(), StackState{ProjectName: "proj", Services: []string{"app", "worker"}}, Tool{Version: "test"}, time.Unix(1700000000, 0))
	if err != nil {
		t.Fatalf("BuildImageArtifact: %v", err)
	}
	if m.FormatVersion != 2 {
		t.Fatalf("format_version = %d, want 2", m.FormatVersion)
	}
	if m.Data.File != ImageFile || m.Data.Format != DataFormatImage {
		t.Fatalf("data info = %+v", m.Data)
	}
	if len(m.Entries) != 0 || m.Totals != (Totals{}) {
		t.Fatalf("image artifact carries entries: %+v / %+v", m.Entries, m.Totals)
	}
	if m.Source.ImageID == "" || len(m.Source.ImageRefs) != 2 {
		t.Fatalf("image identity = %+v", m.Source)
	}
	got, err := Verify(dir)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got.Source.ImageID != m.Source.ImageID {
		t.Fatalf("verified image ID = %q", got.Source.ImageID)
	}
}

func TestBuildImageArtifactRejectsANonImageSource(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "image.partial")
	if err := EnsureEmptyDir(dir); err != nil {
		t.Fatal(err)
	}
	writeImagePayload(t, dir, "bytes")
	_, err := BuildImageArtifact(dir, Source{Kind: KindVolume, Project: "proj", VolumeName: "proj_data"}, StackState{}, Tool{}, time.Unix(1700000000, 0))
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("error = %v", err)
	}
}

func TestBuildImageArtifactRequiresAnImageID(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "image.partial")
	if err := EnsureEmptyDir(dir); err != nil {
		t.Fatal(err)
	}
	writeImagePayload(t, dir, "bytes")
	src := imageSourceFixture()
	src.ImageID = ""
	if _, err := BuildImageArtifact(dir, src, StackState{}, Tool{}, time.Unix(1700000000, 0)); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("error = %v", err)
	}
}

func TestVerifyImageArtifactRejectsATamperedPayload(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "image.partial")
	if err := EnsureEmptyDir(dir); err != nil {
		t.Fatal(err)
	}
	writeImagePayload(t, dir, "original-stream")
	if _, err := BuildImageArtifact(dir, imageSourceFixture(), StackState{}, Tool{}, time.Unix(1700000000, 0)); err != nil {
		t.Fatalf("BuildImageArtifact: %v", err)
	}
	// Same length, different bytes: only the hash can catch this.
	if err := os.WriteFile(filepath.Join(dir, ImageFile), []byte("tampered-stream"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(dir); !errors.Is(err, ErrIntegrity) {
		t.Fatalf("error = %v, want ErrIntegrity", err)
	}
}

func TestVerifyImageArtifactRejectsFilesystemEntries(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "image.partial")
	if err := EnsureEmptyDir(dir); err != nil {
		t.Fatal(err)
	}
	writeImagePayload(t, dir, "stream")
	m, err := BuildImageArtifact(dir, imageSourceFixture(), StackState{}, Tool{}, time.Unix(1700000000, 0))
	if err != nil {
		t.Fatalf("BuildImageArtifact: %v", err)
	}
	// An image artifact that claims a directory tree is contradictory: the
	// tar entry comparison must never be used for it.
	m.Entries = []Entry{{Path: "./file", Type: EntryFile, SizeBytes: 1}}
	if err := WriteManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(dir); !errors.Is(err, ErrIntegrity) {
		t.Fatalf("error = %v, want ErrIntegrity", err)
	}
}

func TestVerifyImageArtifactRejectsAMissingFormatDiscriminator(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "image.partial")
	if err := EnsureEmptyDir(dir); err != nil {
		t.Fatal(err)
	}
	writeImagePayload(t, dir, "stream")
	m, err := BuildImageArtifact(dir, imageSourceFixture(), StackState{}, Tool{}, time.Unix(1700000000, 0))
	if err != nil {
		t.Fatalf("BuildImageArtifact: %v", err)
	}
	m.Data.Format = DataFormatTarGz
	if err := WriteManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(dir); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("error = %v, want ErrUnsupported", err)
	}
}

// A v1 volume artifact is exactly what an older dcraft wrote. The v2 reader
// must keep accepting it unchanged.
func TestVerifyAcceptsAV1VolumeArtifact(t *testing.T) {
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

// The writer always emits v2, including for volume and bind sources.
func TestBuildArtifactWritesV2ForVolumeSources(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "safety.partial")
	if err := EnsureEmptyDir(dir); err != nil {
		t.Fatal(err)
	}
	writeFixtureArchive(t, filepath.Join(dir, DataFile), referenceEntries())
	m, err := BuildArtifact(dir, Source{
		Kind: KindVolume, Project: "proj", VolumeKey: "data", VolumeName: "proj_data",
	}, StackState{}, Tool{Version: "test"}, time.Unix(1700000000, 0))
	if err != nil {
		t.Fatalf("BuildArtifact: %v", err)
	}
	if m.FormatVersion != 2 {
		t.Fatalf("format_version = %d, want 2", m.FormatVersion)
	}
}

func TestVerifyRejectsAnUnknownFormatVersionBeforeAnyPayloadRead(t *testing.T) {
	dir := t.TempDir()
	writeFixtureArchive(t, filepath.Join(dir, DataFile), referenceEntries())
	m := manifestForTest(t, dir)
	m.FormatVersion = 99
	if err := WriteManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	// Remove the payload: the version must be rejected first, so the error is
	// about the version, not a missing file.
	if err := os.Remove(filepath.Join(dir, DataFile)); err != nil {
		t.Fatal(err)
	}
	_, err := Verify(dir)
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("error = %v, want ErrUnsupported", err)
	}
	if !strings.Contains(err.Error(), "format_version 99") {
		t.Fatalf("error text = %q", err.Error())
	}
}

func TestCheckManifestHeaderRejectsAnUnknownSourceKind(t *testing.T) {
	m := Manifest{Schema: Schema, FormatVersion: FormatVersion, Complete: true, Source: Source{Kind: "container"}}
	if err := checkManifestHeader(m); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("error = %v", err)
	}
}

func TestArtifactNameUsesTheServiceForImageArtifacts(t *testing.T) {
	src := imageSourceFixture()
	name := ArtifactName(src, time.Unix(1700000000, 0))
	if !strings.Contains(name, "-image-") {
		t.Fatalf("name = %q", name)
	}
	if !strings.Contains(name, "app_worker") {
		t.Fatalf("name does not carry the service label: %q", name)
	}
	// Two services on one image group into one artifact, so the name must not
	// depend on which service happened to be listed first.
	src.Services = []string{"worker", "app"}
	other := ArtifactName(src, time.Unix(1700000000, 0))
	if other != name {
		t.Fatalf("one image produced two artifact names: %q vs %q", name, other)
	}
}

func TestSourceFromRecordsImageIdentity(t *testing.T) {
	src := SourceFrom(DataSource{
		Kind: KindImage, Key: "app", ImageID: "sha256:" + strings.Repeat("cd", 32),
		ImageRefs: []string{"acme/app:local"}, Services: []string{"app"},
	}, "proj", "staging", "/work/proj")
	if src.Kind != KindImage || src.ImageID == "" || len(src.ImageRefs) != 1 {
		t.Fatalf("image source = %+v", src)
	}
	if src.VolumeKey != "" || src.VolumeName != "" || src.HostPath != "" {
		t.Fatalf("image source reused a volume or path field: %+v", src)
	}
	if src.Environment != "staging" {
		t.Fatalf("environment = %q", src.Environment)
	}
}
