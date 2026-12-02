package userconfig

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// newStore builds a store over a private root, the same shape the state
// directory uses. The root itself is created 0700 because the read side refuses
// a shared directory.
func newStore(t *testing.T) *Store {
	t.Helper()
	root := filepath.Join(t.TempDir(), "state")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	return New(root)
}

// A read must never create the directory or the file: following the system
// locale is the default and leaves no trace (docs/i18n.md §7).
func TestLoadMissingFileCreatesNothing(t *testing.T) {
	root := filepath.Join(t.TempDir(), "absent")
	store := New(root)
	cfg, problem := store.Load()
	if problem != nil {
		t.Fatalf("problem = %+v, want none", problem)
	}
	if cfg.Language != "" {
		t.Fatalf("language = %q, want empty", cfg.Language)
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		t.Fatalf("a read created %s (err = %v)", root, err)
	}
}

func TestLoadReadsTheLanguageValue(t *testing.T) {
	store := newStore(t)
	if err := os.WriteFile(store.Path(), []byte("language: auto\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, problem := store.Load()
	if problem != nil {
		t.Fatalf("problem = %+v, want none", problem)
	}
	if cfg.Language != "auto" {
		t.Fatalf("language = %q, want auto", cfg.Language)
	}
}

// A settings file must never block a command: every failure is one warning and
// the run continues with the next source.
func TestLoadReportsOneProblemPerFile(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantKey string
	}{
		{"malformed yaml", "language: [\n", "locale.warning.config_malformed"},
		{"root is not a mapping", "- ko\n", "locale.warning.config_malformed"},
		{"language is not a scalar", "language: [ko]\n", "locale.warning.config_malformed"},
		{"unknown key", "language: ko\ntheme: dark\n", "locale.warning.config_unknown_key"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newStore(t)
			if err := os.WriteFile(store.Path(), []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, problem := store.Load()
			if problem == nil {
				t.Fatal("problem = nil, want one warning")
			}
			if string(problem.Key) != tc.wantKey {
				t.Fatalf("problem key = %q, want %q", problem.Key, tc.wantKey)
			}
			if tc.name == "unknown key" && cfg.Language != "ko" {
				t.Fatalf("the known key was lost with the unknown one: %q", cfg.Language)
			}
		})
	}
}

// A value the schema does not know is the resolver's warning, not a read
// failure: the file still parses, so it is returned as written.
func TestLoadKeepsAnUnknownValueForTheResolver(t *testing.T) {
	store := newStore(t)
	if err := os.WriteFile(store.Path(), []byte("language: fr\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, problem := store.Load()
	if problem != nil {
		t.Fatalf("problem = %+v, want none", problem)
	}
	if cfg.Language != "fr" {
		t.Fatalf("language = %q, want fr", cfg.Language)
	}
}

// An unknown key warns, but it must not discard the language the file does
// declare: the reader has already printed the one warning, and the report must
// still name the stored value (docs/i18n.md §7, user story 13).
func TestStoredLanguageKeepsTheKnownValueBesideAnUnknownKey(t *testing.T) {
	store := newStore(t)
	if err := os.WriteFile(store.Path(), []byte("language: en\ntheme: dark\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stored, err := store.StoredLanguage()
	if err != nil {
		t.Fatalf("StoredLanguage: %v", err)
	}
	if stored != "en" {
		t.Fatalf("stored = %q, want en", stored)
	}
	cfg, problem := store.Load()
	if problem == nil || string(problem.Key) != "locale.warning.config_unknown_key" {
		t.Fatalf("the unknown key stopped warning: %+v", problem)
	}
	if cfg.Language != "en" {
		t.Fatalf("the known key was lost: %q", cfg.Language)
	}
}

// The first --set creates the directory 0700 and the file 0600, then a later
// read finds it (docs/i18n.md §7).
func TestStoreLanguageCreatesPrivateDirectoryAndFile(t *testing.T) {
	root := filepath.Join(t.TempDir(), "state")
	store := New(root)
	if err := store.StoreLanguage("en"); err != nil {
		t.Fatalf("StoreLanguage: %v", err)
	}
	info, err := os.Lstat(root)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Fatalf("directory mode = %04o, want 0700", perm)
	}
	info, err = os.Lstat(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("file mode = %04o, want 0600", perm)
	}
	cfg, problem := store.Load()
	if problem != nil {
		t.Fatalf("problem = %+v, want none", problem)
	}
	if cfg.Language != "en" {
		t.Fatalf("language = %q, want en", cfg.Language)
	}
}

// A future theme: key and every comment must survive a language change, so an
// older binary cannot destroy a newer one's settings.
func TestStoreLanguagePreservesUnknownKeysAndComments(t *testing.T) {
	store := newStore(t)
	body := `# dcraft user settings
language: ko   # the reader's language
theme: dark
`
	if err := os.WriteFile(store.Path(), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := store.StoreLanguage("auto"); err != nil {
		t.Fatalf("StoreLanguage: %v", err)
	}
	data, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, want := range []string{"# dcraft user settings", "theme: dark", "language: auto", "# the reader's language"} {
		if !strings.Contains(got, want) {
			t.Fatalf("rewritten file lost %q:\n%s", want, got)
		}
	}
}

// A missing file is not an error on the write path either: --set creates it.
func TestStoreLanguageCreatesTheFile(t *testing.T) {
	store := newStore(t)
	if err := store.StoreLanguage("ko"); err != nil {
		t.Fatalf("StoreLanguage: %v", err)
	}
	data, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) != "language: ko" {
		t.Fatalf("file = %q", data)
	}
}

// A corrupt file is reported as corrupt on read, but --set must refuse to
// overwrite it: the user's file is evidence, not scratch space.
func TestStoreLanguageRefusesToOverwriteACorruptFile(t *testing.T) {
	store := newStore(t)
	body := "language: [\n"
	if err := os.WriteFile(store.Path(), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	err := store.StoreLanguage("ko")
	if err == nil {
		t.Fatal("StoreLanguage succeeded on a corrupt file")
	}
	var cfgErr *Error
	if !asError(err, &cfgErr) || cfgErr.Kind != KindMalformed {
		t.Fatalf("error = %v, want KindMalformed", err)
	}
	data, readErr := os.ReadFile(store.Path())
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != body {
		t.Fatalf("corrupt file was rewritten: %q", data)
	}
}

func TestStoreLanguageRejectsAnEmptyValue(t *testing.T) {
	store := newStore(t)
	if err := store.StoreLanguage("  "); err == nil {
		t.Fatal("StoreLanguage accepted an empty value")
	}
}

func TestLanguageConfigPathIsStableWhetherOrNotTheFileExists(t *testing.T) {
	store := newStore(t)
	want := filepath.Join(store.root, FileName)
	if got := store.LanguageConfigPath(); got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
}

// asError is a tiny local errors.As so the test reads in one line.
func asError(err error, target **Error) bool {
	for err != nil {
		if e, ok := err.(*Error); ok {
			*target = e
			return true
		}
		unwrapper, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = unwrapper.Unwrap()
	}
	return false
}

// The helper process runs one locked write. It exists so the lock can be proven
// across real processes instead of only inside one test binary.
func TestUserconfigHelperProcess(t *testing.T) {
	mode := os.Getenv("DCRAFT_USERCONFIG_HELPER")
	if mode == "" {
		t.Skip("helper process")
	}
	root := os.Getenv("DCRAFT_USERCONFIG_ROOT")
	store := New(root)
	switch mode {
	case "set":
		if err := store.StoreLanguage(os.Getenv("DCRAFT_USERCONFIG_VALUE")); err != nil {
			t.Fatalf("StoreLanguage: %v", err)
		}
	case "wait-set":
		start := time.Now()
		if err := store.StoreLanguage(os.Getenv("DCRAFT_USERCONFIG_VALUE")); err != nil {
			t.Fatalf("StoreLanguage: %v", err)
		}
		t.Logf("waited_ms=%d", time.Since(start).Milliseconds())
	}
}

// helperCommand builds one child test process over the same root, with its
// combined output captured so a failure explains itself.
func helperCommand(t *testing.T, root, mode, value string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	out := &bytes.Buffer{}
	cmd := exec.Command(os.Args[0], "-test.run=TestUserconfigHelperProcess", "-test.v")
	cmd.Env = append(os.Environ(),
		"DCRAFT_USERCONFIG_HELPER="+mode,
		"DCRAFT_USERCONFIG_ROOT="+root,
		"DCRAFT_USERCONFIG_VALUE="+value,
	)
	cmd.Stdout = out
	cmd.Stderr = out
	return cmd, out
}

// Two writers serialise on config.lock. The parent holds the lock; the child's
// write must wait for it instead of racing it.
func TestStoreLanguageWaitsForAnotherProcess(t *testing.T) {
	store := newStore(t)
	release, err := acquireLock(store.root)
	if err != nil {
		t.Fatalf("acquireLock: %v", err)
	}
	cmd, out := helperCommand(t, store.root, "wait-set", "en")
	if err := cmd.Start(); err != nil {
		release()
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	release()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("child: %v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "waited_ms=") {
		t.Fatalf("child did not report its wait:\n%s", out.String())
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if !strings.Contains(line, "waited_ms=") {
			continue
		}
		value := strings.TrimSpace(line)
		value = value[strings.Index(value, "waited_ms=")+len("waited_ms="):]
		waited, err := strconv.Atoi(strings.Fields(value)[0])
		if err != nil {
			t.Fatalf("waited_ms = %q: %v", value, err)
		}
		if waited < 100 {
			t.Fatalf("child waited %dms; it did not block on the lock", waited)
		}
	}
	cfg, problem := store.Load()
	if problem != nil {
		t.Fatalf("problem = %+v", problem)
	}
	if cfg.Language != "en" {
		t.Fatalf("language = %q, want en", cfg.Language)
	}
}

// Two --set processes at once leave one valid value, never a half-written file
// and never a lost update.
func TestConcurrentWritersLeaveOneValidValue(t *testing.T) {
	store := newStore(t)
	first, firstOut := helperCommand(t, store.root, "set", "ko")
	second, secondOut := helperCommand(t, store.root, "set", "en")
	if err := first.Start(); err != nil {
		t.Fatal(err)
	}
	if err := second.Start(); err != nil {
		t.Fatal(err)
	}
	if err := first.Wait(); err != nil {
		t.Fatalf("first writer: %v\n%s", err, firstOut.String())
	}
	if err := second.Wait(); err != nil {
		t.Fatalf("second writer: %v\n%s", err, secondOut.String())
	}
	cfg, problem := store.Load()
	if problem != nil {
		t.Fatalf("the file is not one valid document: %+v", problem)
	}
	if cfg.Language != "ko" && cfg.Language != "en" {
		t.Fatalf("language = %q, want the value one writer stored", cfg.Language)
	}
}
