package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// prescanLanguage and Cobra must agree on the value (decision D7). The scan
// answers both spellings pflag accepts and stops at the `--` terminator, so
// `dcraft exec -- env --lang en` runs the child instead of switching dcraft.
func TestPrescanLanguage(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		want  string
		set   bool
		fails bool
	}{
		{"absent", []string{"status"}, "", false, false},
		{"space form", []string{"--lang", "en", "status"}, "en", true, false},
		{"equals form", []string{"--lang=ko_KR.UTF-8", "status"}, "ko_KR.UTF-8", true, false},
		{"after the command", []string{"language", "--lang=en"}, "en", true, false},
		{"last one wins", []string{"--lang", "en", "--lang", "ko"}, "ko", true, false},
		{"stops at the terminator", []string{"exec", "--", "env", "--lang", "en"}, "", false, false},
		{"terminator first", []string{"--", "--lang", "en"}, "", false, false},
		{"missing value", []string{"status", "--lang"}, "", false, true},
		{"empty equals value", []string{"--lang="}, "", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, set, err := prescanLanguage(tc.args)
			if tc.fails {
				if err == nil {
					t.Fatalf("prescanLanguage(%q) = %q, want an error", tc.args, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("prescanLanguage(%q): %v", tc.args, err)
			}
			if got != tc.want || set != tc.set {
				t.Fatalf("prescanLanguage(%q) = %q, %v, want %q, %v", tc.args, got, set, tc.want, tc.set)
			}
		})
	}
}

// entryEnv builds a private state root and an environment answering only that
// root, so no ambient locale or DCRAFT_LANG reaches the process.
func entryEnv(t *testing.T) (string, func(string) string) {
	t.Helper()
	root := t.TempDir()
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	return root, func(key string) string {
		if key == "DCRAFT_STATE_DIR" {
			return root
		}
		return ""
	}
}

func runEntry(t *testing.T, getenv func(string) string, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(""), &stdout, &stderr, getenv)
	return stdout.String(), stderr.String(), code
}

// entryEnvWith layers a fixed environment over the private state root, so a
// test can set the system locale without inheriting the machine's.
func entryEnvWith(t *testing.T, values map[string]string) (string, func(string) string) {
	t.Helper()
	root, base := entryEnv(t)
	return root, func(key string) string {
		if value, ok := values[key]; ok {
			return value
		}
		return base(key)
	}
}

// The gate is open in this release: --lang en selects English at the process
// entry and the command runs in it (docs/i18n.md §5.2, ticket 7).
func TestEntryAcceptsLangEnglish(t *testing.T) {
	_, getenv := entryEnv(t)
	stdout, stderr, code := runEntry(t, getenv, "--lang", "en", "language")
	if code != 0 {
		t.Fatalf("exit = %d, want 0\n%s", code, stderr)
	}
	for _, want := range []string{"Language", "Effective"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout missing %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "언어") {
		t.Fatalf("the command still printed Korean:\n%s", stdout)
	}
}

// A non-Korean system locale resolves to English now that the catalog ships.
func TestEntrySystemLocaleRunsInEnglish(t *testing.T) {
	for _, lang := range []string{"en_US.UTF-8", "ja_JP.UTF-8"} {
		lang := lang
		t.Run(lang, func(t *testing.T) {
			_, getenv := entryEnvWith(t, map[string]string{"LANG": lang})
			stdout, stderr, code := runEntry(t, getenv, "language")
			if code != 0 {
				t.Fatalf("exit = %d, want 0\n%s", code, stderr)
			}
			if !strings.Contains(stdout, "Language") || strings.Contains(stdout, "언어") {
				t.Fatalf("stdout is not English for LANG=%s:\n%s", lang, stdout)
			}
		})
	}
}

// The pre-scan value is what the whole process resolves in: the flag outranks a
// stored value and the report names the flag as the source.
func TestEntryLangFlagBeatsTheStoredValue(t *testing.T) {
	root, getenv := entryEnv(t)
	if err := os.WriteFile(filepath.Join(root, "config.yaml"), []byte("language: en\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runEntry(t, getenv, "--lang", "ko", "language", "--json")
	if code != 0 {
		t.Fatalf("exit = %d\n%s", code, stderr)
	}
	var envelope struct {
		Locale string `json:"locale"`
		Data   struct {
			Language struct {
				Effective string `json:"effective"`
				Source    string `json:"source"`
				Stored    string `json:"stored"`
			} `json:"language"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if envelope.Locale != "ko" {
		t.Fatalf("locale = %q, want ko", envelope.Locale)
	}
	if envelope.Data.Language.Source != "flag" || envelope.Data.Language.Effective != "ko" {
		t.Fatalf("report = %+v", envelope.Data.Language)
	}
	if envelope.Data.Language.Stored != "en" {
		t.Fatalf("stored = %q, want the untouched stored value", envelope.Data.Language.Stored)
	}
}

// An unknown settings key warns once but does not discard the valid stored
// language, and a later --set leaves the unknown key and comments in place
// (docs/i18n.md §7; #91 acceptance).
func TestEntryKeepsStoredLanguageBesideAnUnknownKey(t *testing.T) {
	root, getenv := entryEnv(t)
	path := filepath.Join(root, "config.yaml")
	body := "# keep this comment\nlanguage: en\ntheme: dark  # future setting\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, code := runEntry(t, getenv, "language", "--json")
	if code != 0 {
		t.Fatalf("exit = %d\n%s", code, stderr)
	}
	lines := strings.Split(strings.TrimRight(stderr, "\n"), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], "theme") {
		t.Fatalf("stderr = %q, want exactly the one unknown-key warning", stderr)
	}
	var envelope struct {
		Data struct {
			Language struct {
				Effective string `json:"effective"`
				Stored    string `json:"stored"`
			} `json:"language"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if envelope.Data.Language.Stored != "en" || envelope.Data.Language.Effective != "en" {
		t.Fatalf("report = %+v, want stored and effective en", envelope.Data.Language)
	}

	if _, stderr, code := runEntry(t, getenv, "language", "--set", "ko"); code != 0 {
		t.Fatalf("--set exit = %d\n%s", code, stderr)
	}
	updated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# keep this comment", "theme: dark", "language: ko"} {
		if !strings.Contains(string(updated), want) {
			t.Fatalf("--set lost %q:\n%s", want, updated)
		}
	}
}

// A corrupt settings file is one warning line and the command still runs.
func TestEntryWarnsOnceAboutACorruptConfig(t *testing.T) {
	root, getenv := entryEnv(t)
	if err := os.WriteFile(filepath.Join(root, "config.yaml"), []byte("language: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runEntry(t, getenv, "language")
	if code != 0 {
		t.Fatalf("exit = %d\nstderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "언어 설정") {
		t.Fatalf("the command did not run:\n%s", stdout)
	}
	lines := strings.Split(strings.TrimRight(stderr, "\n"), "\n")
	if len(lines) != 1 {
		t.Fatalf("stderr = %q, want exactly one warning line", stderr)
	}
	if !strings.Contains(lines[0], filepath.Join(root, "config.yaml")) {
		t.Fatalf("warning does not name the file: %q", lines[0])
	}
}

// A read leaves no trace: following the system locale is the default.
func TestEntryLanguageReadCreatesNothing(t *testing.T) {
	root, getenv := entryEnv(t)
	if _, stderr, code := runEntry(t, getenv, "language"); code != 0 {
		t.Fatalf("exit = %d\n%s", code, stderr)
	}
	if _, err := os.Lstat(filepath.Join(root, "config.yaml")); !os.IsNotExist(err) {
		t.Fatalf("a read created the config file (err = %v)", err)
	}
}

// A corrupt preference file does not block status either: the command runs, the
// warning is the only stderr line, and the failure is the missing Compose
// project, not the settings file.
func TestEntryStatusStillRunsWithACorruptConfig(t *testing.T) {
	root, getenv := entryEnv(t)
	if err := os.WriteFile(filepath.Join(root, "config.yaml"), []byte("language: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runEntry(t, getenv, "status", "--json")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 for a folder without Compose\nstderr:\n%s", code, stderr)
	}
	lines := strings.Split(strings.TrimRight(stderr, "\n"), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], filepath.Join(root, "config.yaml")) {
		t.Fatalf("stderr = %q, want exactly the one settings warning", stderr)
	}
	var result struct {
		Action string `json:"action"`
	}
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("stdout is not the pure JSON result: %v\n%s", err, stdout)
	}
	if result.Action != "status" {
		t.Fatalf("action = %q, want status to have run", result.Action)
	}
}
