package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rootmyself/dcraft/internal/app"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// privateRoot builds the state root the way dcraft creates it: t.TempDir is 0755
// on some platforms, and the read path refuses a shared directory.
func privateRoot(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

// getenvFor returns one state root and nothing else, so a test never depends on
// the developer's locale or DCRAFT_LANG.
func getenvFor(dir string) func(string) string {
	return func(key string) string {
		if key == "DCRAFT_STATE_DIR" {
			return dir
		}
		return ""
	}
}

func boolPtr(v bool) *bool { return &v }

// app.New builds one catalog and injects it into the engine and the language
// seam, so a switch is visible everywhere (docs/i18n.md §6.4).
func TestNewSharesOneCatalogEverywhere(t *testing.T) {
	dir := privateRoot(t)
	application, err := app.New(app.Options{Getenv: getenvFor(dir)})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	if application.Catalog == nil {
		t.Fatal("catalog is nil")
	}
	if application.Engine.Catalog != application.Catalog {
		t.Fatal("the engine holds a different catalog")
	}
	if application.Deps.Language != application.Engine {
		t.Fatal("the language seam is not the engine")
	}
	if got := application.Catalog.Active(); got != i18n.LocaleKO {
		t.Fatalf("active = %q, want ko", got)
	}
}

func TestNewReadsTheStoredLanguage(t *testing.T) {
	dir := privateRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("language: ko\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	application, err := app.New(app.Options{Getenv: getenvFor(dir)})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	report := application.Engine.Report()
	if report.Stored != "ko" || report.Effective != "ko" || report.Source != string(i18n.SourceConfig) {
		t.Fatalf("report = %+v", report)
	}
	if report.ConfigPath != filepath.Join(dir, "config.yaml") {
		t.Fatalf("config path = %q", report.ConfigPath)
	}
}

// The flag outranks the stored value and is named as the source.
func TestNewPrefersTheFlagOverTheStoredValue(t *testing.T) {
	dir := privateRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("language: en\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	application, err := app.New(app.Options{
		Getenv:       getenvFor(dir),
		LocaleFlag:   i18n.LocaleKO,
		EnglishReady: boolPtr(true),
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	report := application.Engine.Report()
	if report.Effective != "ko" || report.Source != string(i18n.SourceFlag) {
		t.Fatalf("report = %+v", report)
	}
	if report.Stored != "en" {
		t.Fatalf("stored = %q, want the value the flag did not change", report.Stored)
	}
}

// DCRAFT_LANG is ambient: an unusable value warns once and the stored value
// still applies.
func TestNewWarnsOnceAboutAnUnusableEnvironmentValue(t *testing.T) {
	dir := privateRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("language: ko\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	application, err := app.New(app.Options{
		Getenv: func(key string) string {
			switch key {
			case "DCRAFT_STATE_DIR":
				return dir
			case "DCRAFT_LANG":
				return "fr"
			}
			return ""
		},
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	if len(application.Warnings) != 1 {
		t.Fatalf("warnings = %v, want one line", application.Warnings)
	}
	if got := application.Catalog.Active(); got != i18n.LocaleKO {
		t.Fatalf("active = %q, want ko", got)
	}
}

// A corrupt settings file is one warning and the app still builds: a preference
// file must never block a command (docs/i18n.md §7).
func TestNewWarnsOnceAboutACorruptConfig(t *testing.T) {
	dir := privateRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("language: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	application, err := app.New(app.Options{Getenv: getenvFor(dir)})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	if len(application.Warnings) != 1 {
		t.Fatalf("warnings = %v, want exactly one line", application.Warnings)
	}
	if got := application.Catalog.Active(); got != i18n.LocaleKO {
		t.Fatalf("active = %q, want the default ko", got)
	}
}
