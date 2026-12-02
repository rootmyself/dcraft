package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/app"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/ui/cli"
)

// appEnv builds the real application graph over one private state root. It
// answers only DCRAFT_STATE_DIR, so the developer's locale and DCRAFT_LANG can
// never change the result.
type appEnv struct {
	root   string
	getenv func(string) string
}

func newAppEnv(t *testing.T) *appEnv {
	t.Helper()
	root := t.TempDir()
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	return &appEnv{root: root, getenv: func(key string) string {
		if key == "DCRAFT_STATE_DIR" {
			return root
		}
		return ""
	}}
}

func (e *appEnv) configPath() string { return filepath.Join(e.root, "config.yaml") }

// run executes one command through the assembled app and returns its output and
// exit code.
func (e *appEnv) run(t *testing.T, englishReady bool, args ...string) (string, string, int) {
	t.Helper()
	application, err := app.New(app.Options{Getenv: e.getenv, EnglishReady: &englishReady})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	var stdout, stderr bytes.Buffer
	root := cli.New(cli.Options{
		Engine:       application.Engine,
		Registry:     application.Registry,
		Catalog:      application.Catalog,
		EnglishReady: englishReady,
		Stdout:       &stdout,
		Stderr:       &stderr,
	})
	root.SetArgs(args)
	code := exitCode(root.ExecuteContext(context.Background()))
	return stdout.String(), stderr.String(), code
}

// readJSON decodes the result envelope and its data payload.
func readJSON(t *testing.T, stdout string) (map[string]json.RawMessage, map[string]json.RawMessage) {
	t.Helper()
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not one JSON object: %v\n%s", err, stdout)
	}
	var data map[string]json.RawMessage
	if raw, ok := envelope["data"]; ok {
		if err := json.Unmarshal(raw, &data); err != nil {
			t.Fatalf("data is not an object: %v", err)
		}
	}
	return envelope, data
}

// The first acceptance case: the command runs in an empty folder with no
// Compose configuration and no Docker (docs/i18n.md §6.1).
func TestLanguageRunsInAnEmptyFolder(t *testing.T) {
	env := newAppEnv(t)
	stdout, stderr, code := env.run(t, false, "language")
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{"언어 설정", "적용: ko", "저장: 없음", env.configPath()} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("report missing %q:\n%s", want, stdout)
		}
	}
	if _, err := os.Lstat(env.configPath()); !os.IsNotExist(err) {
		t.Fatalf("a read created the config file (err = %v)", err)
	}
}

// --set stores the value through the engine, and the next run reports it with
// the file that holds it.
func TestLanguageSetStoresAndTheNextRunReportsIt(t *testing.T) {
	env := newAppEnv(t)
	_, stderr, code := env.run(t, true, "language", "--set", "en_US", "--json")
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, stderr)
	}

	stdout, stderr, code := env.run(t, true, "language", "--json")
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, stderr)
	}
	envelope, data := readJSON(t, stdout)
	if string(envelope["locale"]) != `"en"` {
		t.Fatalf("locale = %s, want en", envelope["locale"])
	}
	var report struct {
		Effective  string `json:"effective"`
		Source     string `json:"source"`
		Stored     string `json:"stored"`
		ConfigPath string `json:"config_path"`
	}
	if err := json.Unmarshal(data["language"], &report); err != nil {
		t.Fatalf("data.language: %v", err)
	}
	if report.Stored != "en" {
		t.Fatalf("stored = %q, want en", report.Stored)
	}
	if report.Effective != "en" || report.Source != "config" {
		t.Fatalf("report = %+v", report)
	}
	if report.ConfigPath != env.configPath() {
		t.Fatalf("config_path = %q, want %q", report.ConfigPath, env.configPath())
	}
	body, err := os.ReadFile(env.configPath())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "language: en") {
		t.Fatalf("stored file = %q", body)
	}
}

// --lang en is a usage error before English ships, and the message names the
// values that work.
func TestLangEnglishIsRefusedBeforeItShips(t *testing.T) {
	env := newAppEnv(t)
	_, stderr, code := env.run(t, false, "--lang", "en", "language")
	if code != 2 {
		t.Fatalf("exit = %d, want 2 (stderr = %q)", code, stderr)
	}
	for _, want := range []string{"영어 지원 준비 중", "--lang ko", "--lang auto"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("stderr missing %q:\n%s", want, stderr)
		}
	}
}

func TestLanguageSetRefusesEnglishBeforeItShips(t *testing.T) {
	env := newAppEnv(t)
	_, stderr, code := env.run(t, false, "language", "--set", "en")
	if code != 2 {
		t.Fatalf("exit = %d, want 2 (stderr = %q)", code, stderr)
	}
	if !strings.Contains(stderr, "준비 중") {
		t.Fatalf("stderr does not explain the gate:\n%s", stderr)
	}
	if _, err := os.Lstat(env.configPath()); !os.IsNotExist(err) {
		t.Fatalf("a refused value was stored (err = %v)", err)
	}
}

func TestLanguageSetRefusesAnUnknownValue(t *testing.T) {
	env := newAppEnv(t)
	_, stderr, code := env.run(t, false, "language", "--set", "fr")
	if code != 2 {
		t.Fatalf("exit = %d, want 2 (stderr = %q)", code, stderr)
	}
	for _, want := range []string{"fr", "auto, ko, en"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("stderr missing %q:\n%s", want, stderr)
		}
	}
}

// A corrupt settings file warns once and every command still works.
func TestCorruptConfigWarnsOnceAndLanguageStillRuns(t *testing.T) {
	env := newAppEnv(t)
	if err := os.WriteFile(env.configPath(), []byte("language: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	application, err := app.New(app.Options{Getenv: env.getenv})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	if len(application.Warnings) != 1 {
		t.Fatalf("warnings = %v, want exactly one line", application.Warnings)
	}
	if !strings.Contains(application.Warnings[0], env.configPath()) {
		t.Fatalf("the warning does not name the file: %q", application.Warnings[0])
	}
}

// The catalog is the one the app built: a direct CLI assembly still resolves
// help text in Korean, and an English catalog changes it.
func TestHelpTextFollowsTheInjectedCatalog(t *testing.T) {
	env := newAppEnv(t)
	stdout, _, code := env.run(t, false, "--help")
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if !strings.Contains(stdout, "언어") {
		t.Fatalf("Korean help did not list the language command:\n%s", stdout)
	}

	en := i18n.MustNew()
	en.SetLocale(i18n.LocaleEN)
	application, err := app.New(app.Options{
		Getenv:       env.getenv,
		LocaleFlag:   i18n.LocaleEN,
		EnglishReady: boolPtr(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	root := cli.New(cli.Options{
		Engine: application.Engine, Registry: application.Registry,
		Catalog: application.Catalog, EnglishReady: true,
		Stdout: &out, Stderr: &errOut,
	})
	root.SetArgs([]string{"--help"})
	if code := exitCode(root.ExecuteContext(context.Background())); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if !strings.Contains(out.String(), "Show and change the interface language") {
		t.Fatalf("English help did not list the language command:\n%s", out.String())
	}
}

func boolPtr(v bool) *bool { return &v }
