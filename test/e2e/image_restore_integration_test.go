package e2e

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rootmyself/dcraft/internal/backup"
)

// TestIntegrationImageRestoreLoadsTheRecordedIDAndTag proves the #64 contract
// against a real engine: a saved image loads under the exact recorded ID, the
// recorded tag is applied to that ID, and a tag that moved to another image is
// refused without --replace-image. It is opt-in because CI runners have no
// guaranteed engine.
func TestIntegrationImageRestoreLoadsTheRecordedIDAndTag(t *testing.T) {
	env := requireIntegration(t)
	project := projectNamed(t, "image-restore-int")
	stateDir := t.TempDir()
	if err := os.Chmod(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	env = append(env, "DCRAFT_STATE_DIR="+stateDir)

	// Two tiny local images with distinct content so a tag move is observable.
	first := buildIntegrationImage(t, env, project, "dcraft-restore-int-first")
	second := buildIntegrationImage(t, env, project, "dcraft-restore-int-second")
	tag := "dcraft-restore-int:under-test"
	t.Cleanup(func() {
		_ = exec.Command("docker", "rmi", "-f", first, second, tag).Run()
	})

	tagImage(t, first, tag)
	artifact := integrationImageArtifact(t, project, first, tag)

	// Move the tag to the other image. A restore must refuse this.
	tagImage(t, second, tag)
	res := runProcess(t, project, env, strings.NewReader(""), "restore", "--path", project, "--json",
		"--backup", artifact, "--approve", "data_restore")
	if res.code != 1 || !strings.Contains(res.stdout, "restore_image_conflict") {
		t.Fatalf("tag conflict exit=%d stdout=%s stderr=%s", res.code, res.stdout, res.stderr)
	}

	// With the explicit decision the recorded ID is loaded and the tag applied.
	res = runProcess(t, project, env, strings.NewReader(""), "restore", "--path", project, "--json",
		"--backup", artifact, "--replace-image", "--approve", "data_restore")
	if res.code != 0 {
		t.Fatalf("replace-image exit=%d stdout=%s stderr=%s", res.code, res.stdout, res.stderr)
	}
	report := parseRestore(t, res.stdout).Data.Restore
	if !report.ImageLoaded || report.ImageID != first {
		t.Fatalf("report = %+v", report)
	}
	if got := restoredImageID(t, tag); got != first {
		t.Fatalf("tag %s resolves to %s, want %s", tag, got, first)
	}
	if got := restoredImageID(t, first); got != first {
		t.Fatalf("loaded image ID = %s, want %s", got, first)
	}
}

func buildIntegrationImage(t *testing.T, env []string, dir, content string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	build := exec.CommandContext(ctx, "docker", "build", "-q", "-t", "dcraft-restore-int:"+content, "-")
	build.Dir = dir
	build.Env = env
	build.Stdin = strings.NewReader("FROM alpine:3.20\nRUN printf '" + content + "' > /marker\n")
	out, err := build.CombinedOutput()
	if err != nil {
		t.Fatalf("docker build: %v\n%s", err, out)
	}
	name := strings.TrimSpace(string(out))
	if name == "" {
		t.Fatal("docker build printed no image ID")
	}
	return name
}

func tagImage(t *testing.T, imageID, ref string) {
	t.Helper()
	if out, err := exec.Command("docker", "tag", imageID, ref).CombinedOutput(); err != nil {
		t.Fatalf("docker tag: %v\n%s", err, out)
	}
}

func restoredImageID(t *testing.T, ref string) string {
	t.Helper()
	out, err := exec.Command("docker", "image", "inspect", ref, "--format", "{{.Id}}").Output()
	if err != nil {
		t.Fatalf("inspect %s: %v", ref, err)
	}
	return strings.TrimSpace(string(out))
}

// integrationImageArtifact builds a real v2 image artifact the way backup does:
// docker save of the exact ID, then the published artifact builder.
func integrationImageArtifact(t *testing.T, project, imageID, tag string) string {
	t.Helper()
	dir := filepath.Join(project, "dcraft-backups", "dcraft-image-restore-int-image-under-test-20260101T000000Z")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	raw, err := exec.Command("docker", "save", imageID).Output()
	if err != nil {
		t.Fatalf("docker save: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, backup.ImageFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	source := backup.Source{
		Kind: backup.KindImage, Project: "image-restore-int", ProjectDir: project,
		ImageID: imageID, ImageRefs: []string{tag}, Services: []string{"app"},
	}
	if _, err := backup.BuildImageArtifact(dir, source, backup.StackState{ProjectName: "image-restore-int"}, backup.Tool{Version: "test"}, time.Unix(1700000000, 0)); err != nil {
		t.Fatalf("BuildImageArtifact: %v", err)
	}
	return dir
}
