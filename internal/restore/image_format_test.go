package restore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rootmyself/dcraft/internal/backup"
	"github.com/rootmyself/dcraft/internal/data"
)

// imageSourceFixture is a complete v2 image identity as the backup path records
// it: the engine ID, the host-global tags that resolved to it and the services
// that used it.
func imageSourceFixture() backup.Source {
	return backup.Source{
		Kind:       data.KindImage,
		Project:    "proj",
		ProjectDir: "/work/proj",
		ImageID:    "sha256:" + strings.Repeat("ab", 32),
		ImageRefs:  []string{"acme/app:local"},
		Services:   []string{"app"},
	}
}

// writeImageArtifact builds a complete, verified image artifact fixture. The
// payload is arbitrary bytes: dcraft never parses a docker-save stream.
func writeImageArtifact(t *testing.T, mutate func(*backup.Source)) (string, backup.Manifest) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "artifact")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, backup.ImageFile), []byte("docker-save stream"), 0o600); err != nil {
		t.Fatal(err)
	}
	src := imageSourceFixture()
	if mutate != nil {
		mutate(&src)
	}
	m, err := backup.BuildImageArtifact(dir, src, backup.StackState{ProjectName: src.Project}, backup.Tool{Version: "test"}, time.Unix(1700000000, 0))
	if err != nil {
		t.Fatalf("BuildImageArtifact: %v", err)
	}
	return dir, m
}

func TestValidateArtifactAcceptsACompleteImageBackup(t *testing.T) {
	dir, want := writeImageArtifact(t, nil)
	got, err := ValidateArtifact(dir, "")
	if err != nil {
		t.Fatalf("ValidateArtifact: %v", err)
	}
	if got.Manifest.Source.Kind != data.KindImage || got.Manifest.Source.ImageID != want.Source.ImageID {
		t.Fatalf("artifact = %+v", got)
	}
	if err := CheckArtifactData(got); err != nil {
		t.Fatalf("CheckArtifactData: %v", err)
	}
}

func TestValidateArtifactRejectsAnImageWithoutIdentity(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "artifact")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, backup.ImageFile), []byte("stream"), 0o600); err != nil {
		t.Fatal(err)
	}
	src := imageSourceFixture()
	src.ImageID = ""
	if _, err := backup.BuildImageArtifact(dir, src, backup.StackState{}, backup.Tool{}, time.Unix(1700000000, 0)); !errors.Is(err, backup.ErrUnsupported) {
		t.Fatalf("BuildImageArtifact error = %v", err)
	}
	// A hand-written manifest that skips the builder must be refused too.
	m := backup.Manifest{
		Schema: backup.Schema, FormatVersion: backup.FormatVersion, Complete: true,
		CreatedAt: time.Unix(1700000000, 0),
		Source:    backup.Source{Kind: data.KindImage, Project: "proj"},
		Data:      backup.ArchiveInfo{File: backup.ImageFile, Format: backup.DataFormatImage},
	}
	if err := backup.WriteManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateArtifact(dir, ""); err == nil {
		t.Fatal("an image artifact without an image ID was accepted")
	}
}

func TestCheckArtifactDataChecksTheImagePayload(t *testing.T) {
	dir, _ := writeImageArtifact(t, nil)
	artifact, err := ValidateArtifact(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, backup.ImageFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0xff
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CheckArtifactData(artifact); err == nil {
		t.Fatal("a changed image payload passed the pre-load check")
	}
}

func TestValidateArtifactRejectsACorruptImagePayload(t *testing.T) {
	dir, _ := writeImageArtifact(t, nil)
	if err := os.WriteFile(filepath.Join(dir, backup.ImageFile), []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateArtifact(dir, ""); !errors.Is(err, backup.ErrIntegrity) {
		t.Fatalf("error = %v, want ErrIntegrity", err)
	}
}
