package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A generated host script records the locale it was generated in and prints the
// copy of that locale. It never reads DCRAFT_LANG: a hook runs in CI, on a
// server or under another user, and its output must not change there
// (docs/i18n.md §6.5).
func TestGeneratedGitHookRecordsItsLocaleAndIgnoresDcraftLang(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not available")
	}
	fake := newFakeDocker(t)
	project := t.TempDir()
	env := fake.env(t, t.TempDir())

	res := runProcess(t, project, env, strings.NewReader(""),
		"generate-git-hook",
		"--repo", "https://127.0.0.1:1/never-contacted.git",
		"--ref", "main",
		"--dest", "src",
		"--output", "scripts/git-sync.sh",
		"--approve", "file_overwrite",
		// Korean is the default locale: DCRAFT_LANG is unset by the harness.
		"--json",
	)
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("exit=%d stderr=%q stdout=%s", res.code, res.stderr, res.stdout)
	}

	script := filepath.Join(project, "scripts", "git-sync.sh")
	body, err := os.ReadFile(script)
	if err != nil {
		t.Fatalf("read generated script: %v", err)
	}
	if !strings.Contains(string(body), "# dcraft locale: ko\n") {
		t.Fatalf("header does not record the locale:\n%s", body)
	}
	if !strings.Contains(string(body), "저장소 값이 비어 있음.") {
		t.Fatalf("script copy is not Korean:\n%s", body)
	}

	// Empty REPO is the script's own documented edit point and fails before any
	// git call, so the run is deterministic and offline. DCRAFT_LANG=en must not
	// change the copy that was fixed at generation time.
	edited := strings.Replace(string(body), "REPO='https://127.0.0.1:1/never-contacted.git'", "REPO=''", 1)
	if edited == string(body) {
		t.Fatalf("script does not carry the substituted REPO:\n%s", body)
	}
	if err := os.WriteFile(script, []byte(edited), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash, script)
	cmd.Dir = project
	cmd.Env = append(os.Environ(), "DCRAFT_LANG=en", "LANG=en_US.UTF-8", "LC_ALL=en_US.UTF-8")
	out, runErr := cmd.CombinedOutput()
	if runErr == nil {
		t.Fatalf("script succeeded with an empty REPO:\n%s", out)
	}
	if !strings.Contains(string(out), "저장소 값이 비어 있음.") {
		t.Fatalf("script ignored its generation locale under DCRAFT_LANG=en:\n%s", out)
	}
	if strings.Contains(string(out), "REPO is empty.") {
		t.Fatalf("script read DCRAFT_LANG at run time:\n%s", out)
	}
}
