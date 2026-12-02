package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rootmyself/dcraft/internal/backup"
	"github.com/rootmyself/dcraft/internal/core"
)

// restoreImageFake declares one image service and pins the local tag state the
// restore sees. The fake's tag table makes a recorded tag resolve to the
// backup's image ID, which is the success baseline every test narrows.
func restoreImageFake(t *testing.T) (*fakeDocker, string, []string) {
	t.Helper()
	fake := newFakeDocker(t)
	fake.writeConfig(t, backupImageConfig)
	fake.writePS(t, "")
	fake.writeConsumers(t, "")
	id := "sha256:" + strings.Repeat("ab", 32)
	env := fake.envExtra(t, t.TempDir(), map[string]string{
		"DOCKER_FAKE_IMAGE_ID":  id,
		"DOCKER_FAKE_LOADED_ID": id,
		"DOCKER_FAKE_TAGS":      "acme/app:local=" + id,
	})
	return fake, id, env
}

// restoreImageArtifact builds a complete v2 image artifact in the project's
// ./dcraft-backups so the CLI and the TUI wizard both discover it.
func restoreImageArtifact(t *testing.T, project, id, ref string) string {
	t.Helper()
	dir := filepath.Join(project, "dcraft-backups", "dcraft-backup-image-test-image-app-20260101T000000Z")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, backup.ImageFile), []byte("docker-save stream"), 0o600); err != nil {
		t.Fatal(err)
	}
	source := backup.Source{
		Kind: backup.KindImage, Project: "backup-image-test", ProjectDir: project,
		ImageID: id, ImageRefs: []string{ref}, Services: []string{"app"},
	}
	if _, err := backup.BuildImageArtifact(dir, source, backup.StackState{ProjectName: "backup-image-test", Services: []string{"app"}}, backup.Tool{Version: "test"}, time.Unix(1700000000, 0)); err != nil {
		t.Fatalf("BuildImageArtifact: %v", err)
	}
	return dir
}

func TestRestoreImageCLILoadsVerifiesAndAppliesTheRecordedTag(t *testing.T) {
	fake, id, env := restoreImageFake(t)
	project := projectNamed(t, "backup-image-project")
	artifact := restoreImageArtifact(t, project, id, "acme/app:local")

	res := runProcess(t, project, env, strings.NewReader(""), "restore", "--path", project, "--json",
		"--backup", artifact, "--approve", "data_restore")
	if res.code != 0 {
		t.Fatalf("exit=%d stdout=%s stderr=%s", res.code, res.stdout, res.stderr)
	}
	report := parseRestore(t, res.stdout).Data.Restore
	if !report.ImageLoaded || report.TargetKind != backup.KindImage {
		t.Fatalf("report = %+v", report)
	}
	if report.ImageID != id {
		t.Fatalf("image ID = %q", report.ImageID)
	}
	if len(report.Stopped) != 0 || report.SafetyBackup != "" {
		t.Fatalf("image restore stopped services or made a safety backup: %+v", report)
	}
	calls := strings.Join(fake.calls(t), "\n")
	if !strings.Contains("\n"+calls, "\nload --input ") {
		t.Fatalf("docker load was not used:\n%s", calls)
	}
	if !strings.Contains("\n"+calls, "\ntag "+id+" acme/app:local") {
		t.Fatalf("the recorded tag was not applied:\n%s", calls)
	}
	if strings.Contains(calls, " stop app") || strings.Contains(calls, " up ") {
		t.Fatalf("image restore ran a compose command:\n%s", calls)
	}
	if !containsNotice(report.Notices, "up") {
		t.Fatalf("result does not state the next up: %+v", report.Notices)
	}
}

func TestRestoreImageCLIRefusesATagConflictWithoutReplaceImage(t *testing.T) {
	fake, id, _ := restoreImageFake(t)
	project := projectNamed(t, "backup-image-project")
	other := "sha256:" + strings.Repeat("cd", 32)
	env := fake.envExtra(t, t.TempDir(), map[string]string{
		"DOCKER_FAKE_IMAGE_ID":  id,
		"DOCKER_FAKE_LOADED_ID": id,
		"DOCKER_FAKE_TAGS":      "acme/app:local=" + other,
	})
	artifact := restoreImageArtifact(t, project, id, "acme/app:local")

	res := runProcess(t, project, env, strings.NewReader(""), "restore", "--path", project, "--json",
		"--backup", artifact, "--approve", "data_restore")
	if res.code != 1 {
		t.Fatalf("conflict exit = %d, want 1; stdout=%s", res.code, res.stdout)
	}
	parsed := parseRestore(t, res.stdout)
	if !hasRestoreCategory(parsed.Diagnostics, core.CategoryRestoreImageConflict) {
		t.Fatalf("diagnostics = %+v", parsed.Diagnostics)
	}
	if calls := strings.Join(fake.calls(t), "\n"); strings.Contains("\n"+calls, "\nload --input ") {
		t.Fatalf("a tag conflict loaded an image:\n%s", calls)
	}

	// The explicit decision allows the move.
	env = fake.envExtra(t, t.TempDir(), map[string]string{
		"DOCKER_FAKE_IMAGE_ID":  id,
		"DOCKER_FAKE_LOADED_ID": id,
		"DOCKER_FAKE_TAGS":      "acme/app:local=" + other,
	})
	res = runProcess(t, project, env, strings.NewReader(""), "restore", "--path", project, "--json",
		"--backup", artifact, "--replace-image", "--approve", "data_restore")
	if res.code != 0 {
		t.Fatalf("--replace-image exit=%d stdout=%s stderr=%s", res.code, res.stdout, res.stderr)
	}
}

func TestRestoreImageCLIRejectsVolumeFlagsAndUnverifiedLoads(t *testing.T) {
	fake, id, env := restoreImageFake(t)
	project := projectNamed(t, "backup-image-project")
	artifact := restoreImageArtifact(t, project, id, "acme/app:local")

	res := runProcess(t, project, env, strings.NewReader(""), "restore", "--path", project, "--json",
		"--backup", artifact, "--volume", "data", "--approve", "data_restore")
	if res.code != 2 {
		t.Fatalf("volume flag exit = %d, want 2; stdout=%s", res.code, res.stdout)
	}
	if !hasRestoreCategory(parseRestore(t, res.stdout).Diagnostics, core.CategoryInvalidOption) {
		t.Fatalf("volume flag diagnostics = %+v", parseRestore(t, res.stdout).Diagnostics)
	}

	wrong := "sha256:" + strings.Repeat("ee", 32)
	env = fake.envExtra(t, t.TempDir(), map[string]string{
		"DOCKER_FAKE_IMAGE_ID":  id,
		"DOCKER_FAKE_LOADED_ID": wrong,
		"DOCKER_FAKE_TAGS":      "acme/app:local=" + id,
	})
	res = runProcess(t, project, env, strings.NewReader(""), "restore", "--path", project, "--json",
		"--backup", artifact, "--approve", "data_restore")
	if res.code != 1 {
		t.Fatalf("unverified load exit = %d, want 1; stdout=%s", res.code, res.stdout)
	}
	if !hasRestoreCategory(parseRestore(t, res.stdout).Diagnostics, core.CategoryRestoreVerifyFailed) {
		t.Fatalf("unverified load diagnostics = %+v", parseRestore(t, res.stdout).Diagnostics)
	}
}

func TestRestoreImageCLILoadFailureReportsPartialEffectGuidance(t *testing.T) {
	fake, id, _ := restoreImageFake(t)
	project := projectNamed(t, "backup-image-project")
	artifact := restoreImageArtifact(t, project, id, "acme/app:local")
	env := fake.envExtra(t, t.TempDir(), map[string]string{
		"DOCKER_FAKE_IMAGE_ID":  id,
		"DOCKER_FAKE_LOAD_FAIL": "unexpected EOF",
		"DOCKER_FAKE_TAGS":      "acme/app:local=" + id,
	})

	res := runProcess(t, project, env, strings.NewReader(""), "restore", "--path", project, "--json",
		"--backup", artifact, "--approve", "data_restore")
	if res.code != 1 {
		t.Fatalf("load failure exit = %d; stdout=%s", res.code, res.stdout)
	}
	parsed := parseRestore(t, res.stdout)
	if !hasRestoreCategory(parsed.Diagnostics, core.CategoryRestoreFailed) {
		t.Fatalf("diagnostics = %+v", parsed.Diagnostics)
	}
	detail := parsed.Diagnostics[0].Detail
	if !strings.Contains(detail, "이미지") || !strings.Contains(detail, "삭제하지 않음") {
		t.Fatalf("partial-effect guidance missing:\n%s", detail)
	}
}

func TestRestoreImageTUIWizardSelectsAnImageArtifactAndShowsThePlan(t *testing.T) {
	_, id, env := restoreImageFake(t)
	project := projectNamed(t, "backup-image-project")
	restoreImageArtifact(t, project, id, "acme/app:local")

	steps := []lifecyclePTYStep{
		{wait: "[↑↓] 이동", send: strings.Repeat("\x1b[B", menuDownPresses(t, "restore"))},
		{wait: "▸ 데이터 복원", send: "\r"},
		{wait: "복원할 백업 선택", send: "\r"}, // the image artifact is the only one
		{wait: "복원 대상 선택", send: "\r"},
		{wait: "안전 백업 폴더", send: "\r"},
		{wait: "이미지 복원 계획", send: ""},
		{wait: "안전 백업", send: "\r"}, // preview is not an approval
		{wait: "승인 확인", send: ""},
		{wait: "데이터 복원 (data_restore)", send: "\x1b[D"}, // the panel starts on cancel
		{wait: "▸ [ 승인 ]", send: "\r"},
		// A successful data run holds its progress screen; enter opens the report.
		{wait: "데이터 복원 완료 · enter 계속", send: "\r"},
		{wait: "이미지 복원 완료", send: ""},
	}
	output, code := runLifecyclePTYSteps(t, project, env, steps)
	if code != 0 {
		t.Fatalf("image restore TUI exit = %d\n%s", code, output)
	}
	for _, want := range []string{"이미지 복원 계획", "이미지 ID", "서비스 중지 없음", "승인 확인", "이미지 복원 완료"} {
		if !screenContains(output, want) {
			t.Fatalf("TUI output missing %q:\n%s", want, output)
		}
	}
}
