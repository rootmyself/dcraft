package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/generators"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// koreanCatalog and englishCatalog are the two generation-time languages. A nil
// Build catalog resolves in Korean, but the test passes them explicitly so the
// assertion is about the catalog and not the fallback.
func koreanCatalog() *i18n.Catalog { return i18n.NewIn(i18n.LocaleKO) }

func englishCatalog() *i18n.Catalog { return i18n.NewIn(i18n.LocaleEN) }

// The script header and the say/die copy follow the locale active when the
// script is generated (docs/i18n.md §6.5).
func TestScriptCopyFollowsTheGenerationLocale(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	layout, err := generators.ResolveLayout(project, "checkout", "scripts/hook.sh", nil)
	if err != nil {
		t.Fatal(err)
	}
	in := Input{Layout: layout, Repository: "https://example.invalid/repo.git", Ref: "main", Stage: "pre"}

	in.Catalog = koreanCatalog()
	korean, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	in.Catalog = englishCatalog()
	english, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	ko := string(korean.Content)
	en := string(english.Content)
	for _, want := range []string{"# dcraft locale: ko\n", `printf '오류: `, "저장소 값이 비어 있음."} {
		if !strings.Contains(ko, want) {
			t.Fatalf("Korean script lost %q", want)
		}
	}
	for _, want := range []string{"# dcraft locale: en\n", `printf 'Error: `, "REPO is empty."} {
		if !strings.Contains(en, want) {
			t.Fatalf("English script lost %q", want)
		}
	}
	if strings.Contains(en, "저장소 값이 비어 있음.") {
		t.Fatal("English script kept a Korean say/die sentence")
	}
}

// A generated script never reads DCRAFT_LANG: its copy was fixed when it was
// generated, so the same file prints the same language in CI, on a server or
// under another user (docs/i18n.md §6.5).
func TestGeneratedScriptIgnoresDcraftLangAtRunTime(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not available")
	}
	root := t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	layout, err := generators.ResolveLayout(project, "checkout", "scripts/hook.sh", nil)
	if err != nil {
		t.Fatal(err)
	}
	gen, err := Build(Input{
		Layout: layout, Repository: "https://example.invalid/repo.git",
		Ref: "main", Stage: "pre", Catalog: koreanCatalog(),
	})
	if err != nil {
		t.Fatal(err)
	}
	// Empty REPO is the script's own documented edit point and fails before any
	// git call, so the check is deterministic and offline.
	edited := strings.Replace(string(gen.Content), "REPO='https://example.invalid/repo.git'", "REPO=''", 1)
	if edited == string(gen.Content) {
		t.Fatalf("script does not carry the substituted REPO:\n%s", gen.Content)
	}
	script := filepath.Join(root, "hook.sh")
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
