package e2e

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/backup"
)

func TestBackupTUIWizardSelectsVolumeAndShowsTheEffectBeforeRunning(t *testing.T) {
	fake := backupFake(t)
	project := t.TempDir()
	writeProject(t, project)
	env := fake.env(t, t.TempDir())

	// The menu order is the registration order; compute the distance from
	// status so another ticket's feature does not break this journey.
	steps := []lifecyclePTYStep{
		{wait: "마지막 조회", walk: "데이터 백업", send: "\r"},
		{wait: "데이터 백업 설정", send: "\r"}, // choose the first named volume
		{wait: "백업 저장 폴더", send: "\r"},  // accept the shown default path
		{wait: "백업 계획", send: ""},       // effect preview, nothing has run
		{wait: "영향 서비스: app, worker", send: ""},
		{wait: "저장 폴더: ./dcraft-backups", send: "\r"},
		{wait: "백업 완료", send: ""},
	}
	output, code := runLifecyclePTYSteps(t, project, env, steps)
	if code != 0 {
		t.Fatalf("TUI exit = %d\n%s", code, output)
	}
	artifacts, err := backup.List(filepath.Join(project, "dcraft-backups"))
	if err != nil {
		t.Fatalf("list backups: %v", err)
	}
	if len(artifacts) != 1 {
		t.Fatalf("TUI backup artifacts = %d\n%s", len(artifacts), output)
	}
	if _, err := backup.Verify(artifacts[0].Path); err != nil {
		t.Fatalf("TUI backup did not verify: %v", err)
	}
	log := strings.Join(fake.calls(t), "\n")
	for _, want := range []string{" stop app", "create --name dcraft-backup-", "start -a dcraft-backup-", "rm -f dcraft-backup-", " start app"} {
		if !strings.Contains(log, want) {
			t.Fatalf("TUI did not use the shared backup path (%q missing):\n%s", want, log)
		}
	}
}

func TestBackupTUIWizardSelectsAMixOfVolumeAndBindFolder(t *testing.T) {
	hostDir := writeBindFixture(t)
	fake := backupFake(t)
	fake.writeConfig(t, backupBindConfig(hostDir))
	project := t.TempDir()
	writeProject(t, project)
	env := fake.env(t, t.TempDir())
	resolved, err := filepath.EvalSymlinks(hostDir)
	if err != nil {
		t.Fatal(err)
	}

	// The menu order is the registration order; compute the distance from
	// status so another ticket's feature does not break this journey.
	steps := []lifecyclePTYStep{
		{wait: "마지막 조회", walk: "데이터 백업", send: "\r"},
		{wait: "백업할 데이터 선택", send: " "}, // check the first volume
		{wait: "> [x] 볼륨 data", send: "down"},
		{wait: "> [ ] 폴더 ", send: " "}, // add the bind folder
		{wait: "[x] 폴더 ", send: "\r"},
		{wait: "백업 저장 폴더", send: "\r"},
		{wait: "백업 계획", send: ""},
		{wait: "다른 스택 공유: 없음", send: "\r"},
		{wait: "백업 완료", send: ""},
	}
	output, code := runLifecyclePTYSteps(t, project, env, steps)
	if code != 0 {
		t.Fatalf("TUI exit = %d\n%s", code, output)
	}
	artifacts, err := backup.List(filepath.Join(project, "dcraft-backups"))
	if err != nil {
		t.Fatalf("list backups: %v", err)
	}
	if len(artifacts) != 2 {
		t.Fatalf("TUI mixed backup artifacts = %d\n%s", len(artifacts), output)
	}
	kinds := map[backup.Kind]int{}
	for _, artifact := range artifacts {
		kinds[artifact.Manifest.Source.Kind]++
		if artifact.Manifest.Source.Kind == backup.KindBind && artifact.Manifest.Source.HostPath != resolved {
			t.Fatalf("bind host path = %q, want %q", artifact.Manifest.Source.HostPath, resolved)
		}
	}
	if kinds[backup.KindVolume] != 1 || kinds[backup.KindBind] != 1 {
		t.Fatalf("artifact kinds = %v", kinds)
	}
	for _, artifact := range artifacts {
		if _, err := backup.Verify(artifact.Path); err != nil {
			t.Fatalf("TUI backup did not verify: %v", err)
		}
	}
	log := strings.Join(fake.calls(t), "\n")
	if !strings.Contains(log, "create --name dcraft-backup-") {
		t.Fatalf("the volume half did not use the helper:\n%s", log)
	}
	if !strings.Contains(log, " stop app") || !strings.Contains(log, " start app") {
		t.Fatalf("TUI did not stop and restart the bind consumer:\n%s", log)
	}
}

// The backup wizard's single multi-select also offers images. Selecting one and
// confirming must reach the same Run path, publish a v2 image artifact and
// never stop a service.
func TestBackupTUIWizardSelectsAnImageAndPublishesAnImageArtifact(t *testing.T) {
	fake := backupImageFake(t)
	fake.writeConfig(t, `{
  "name": "backup-image-test",
  "services": {
    "app": {"image": "acme/app:local"}
  },
  "volumes": {}
}`)
	id := "sha256:" + strings.Repeat("ab", 32)
	fake.writePS(t, "")
	fake.writeConsumers(t, "")
	env := fake.envExtra(t, t.TempDir(), map[string]string{
		"DOCKER_FAKE_IMAGE_ID": id,
		"DOCKER_FAKE_TAGS":     "acme/app:local=" + id,
	})
	project := projectNamed(t, "backup-image-project")

	steps := []lifecyclePTYStep{
		{wait: "[↑↓] 이동", send: strings.Repeat("\x1b[B", menuDownPresses(t, "backup"))},
		{wait: "▸ 데이터 백업", send: "\r"},
		{wait: "백업할 데이터 선택", send: " "}, // check the single image entry
		{wait: "[x] 이미지 app", send: "\r"},
		{wait: "백업 저장 폴더", send: "\r"},
		{wait: "백업 계획", send: ""},
		{wait: "이미지 저장(docker save, 서비스 중지 없음)", send: "\r"},
		{wait: "백업 완료 · enter 계속", send: "\r"},
		{wait: "백업 완료", send: ""},
	}
	output, code := runLifecyclePTYSteps(t, project, env, steps)
	if code != 0 {
		t.Fatalf("image TUI exit = %d\n%s", code, output)
	}
	for _, want := range []string{"백업할 데이터 선택", "이미지 app", "서비스 중지 없음", "백업 완료"} {
		if !screenContains(output, want) {
			t.Fatalf("TUI output missing %q:\n%s", want, output)
		}
	}
	artifacts, err := backup.List(filepath.Join(project, "dcraft-backups"))
	if err != nil {
		t.Fatalf("list backups: %v", err)
	}
	if len(artifacts) != 1 || artifacts[0].Manifest.Source.Kind != backup.KindImage {
		t.Fatalf("TUI image backup artifacts = %+v\n%s", artifacts, output)
	}
	if artifacts[0].Manifest.Source.ImageID != id {
		t.Fatalf("recorded image ID = %q", artifacts[0].Manifest.Source.ImageID)
	}
	log := strings.Join(fake.calls(t), "\n")
	if strings.Contains(log, " stop app") {
		t.Fatalf("image backup stopped a service:\n%s", log)
	}
	if !strings.Contains("\n"+log, "\nsave ") {
		t.Fatalf("image backup did not call docker save:\n%s", log)
	}
}
