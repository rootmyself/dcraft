package e2e

import (
	"strings"
	"testing"
)

// The English set is deliberately small and explicit: every case names
// DCRAFT_LANG=en itself, while buildEnv keeps the system locale pinned to
// Korean (docs/i18n.md §9.4). The rest of the suite stays a Korean assertion
// and must not drift with the release.

func (f *fakeDocker) englishEnv(t *testing.T, stateDir string) []string {
	t.Helper()
	return f.envExtra(t, stateDir, map[string]string{"DCRAFT_LANG": "en"})
}

func TestHelpIsEnglish(t *testing.T) {
	fake := newFakeDocker(t)
	res := runProcess(t, t.TempDir(), fake.englishEnv(t, t.TempDir()), strings.NewReader(""), "--help")
	if res.code != 0 {
		t.Fatalf("exit = %d", res.code)
	}
	for _, want := range []string{"Usage:", "Available commands:", "status", "Help: dcraft --help"} {
		if !strings.Contains(res.stdout, want) {
			t.Fatalf("English help missing %q:\n%s", want, res.stdout)
		}
	}
}

// The read-only command proves the human surface, not just help chrome: the
// result title, state labels and the app-unverified wording are English.
func TestStatusHumanOutputIsEnglish(t *testing.T) {
	fake := newFakeDocker(t)
	project := t.TempDir()
	writeProject(t, project)
	res := runProcess(t, project, fake.englishEnv(t, t.TempDir()), strings.NewReader(""), "status")
	if res.code != 0 {
		t.Fatalf("exit = %d, stderr=%q", res.code, res.stderr)
	}
	for _, want := range []string{"Project: fake-project", "2 services", "running", "app unverified", "healthy"} {
		if !strings.Contains(res.stdout, want) {
			t.Fatalf("English status missing %q:\n%s", want, res.stdout)
		}
	}
	assertNoMutatingCalls(t, fake.calls(t))
}

// A failure states the cause and the next action in the requested language.
func TestFailureShowsCauseAndNextActionInEnglish(t *testing.T) {
	fake := newFakeDocker(t)
	res := runProcess(t, t.TempDir(), fake.englishEnv(t, t.TempDir()), strings.NewReader(""), "status")
	if res.code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q)", res.code, res.stderr)
	}
	for _, want := range []string{
		"No Compose configuration was found in the target folder.",
		"Run dcraft init, or add compose.yaml or docker-compose.yml to the target folder.",
	} {
		if !strings.Contains(res.stderr, want) {
			t.Fatalf("English failure missing %q:\n%s", want, res.stderr)
		}
	}
}

// The JSON envelope records the locale its human fields were resolved in.
func TestStatusJSONCarriesEnglishLocale(t *testing.T) {
	fake := newFakeDocker(t)
	project := t.TempDir()
	writeProject(t, project)
	res := runProcess(t, project, fake.englishEnv(t, t.TempDir()), strings.NewReader(""), "status", "--json")
	if res.code != 0 {
		t.Fatalf("exit = %d, stderr=%q", res.code, res.stderr)
	}
	parsed := parseStatus(t, res.stdout)
	if parsed.Locale != "en" {
		t.Fatalf("locale = %q, want en:\n%s", parsed.Locale, res.stdout)
	}
}
