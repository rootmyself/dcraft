package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// languageStore is the user-config seam. It records the catalog's active
// language at write time so a test can prove the engine wrote before it swapped
// (docs/i18n.md §6.4).
type languageStore struct {
	stored         string
	readErr        error
	writeErr       error
	path           string
	written        []string
	onWrite        func()
	catalogAtWrite i18n.Locale
	catalog        *i18n.Catalog
}

func (s *languageStore) StoredLanguage() (string, error) { return s.stored, s.readErr }

func (s *languageStore) StoreLanguage(value string) error {
	if s.catalog != nil {
		s.catalogAtWrite = s.catalog.Active()
	}
	if s.writeErr != nil {
		return s.writeErr
	}
	s.written = append(s.written, value)
	s.stored = value
	if s.onWrite != nil {
		s.onWrite()
	}
	return nil
}

func (s *languageStore) LanguageConfigPath() string { return s.path }

// languageEngine builds an engine with a Korean catalog, a fake store and the
// resolver the app would install.
func languageEngine(t *testing.T, store *languageStore, ready bool) (*core.Engine, *i18n.Catalog) {
	t.Helper()
	cat, err := i18n.New()
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	cat.SetLocale(i18n.LocaleKO)
	store.catalog = cat
	engine := core.NewEngine(core.NewRegistry(), nil, nil, nil, nil)
	engine.Catalog = cat
	engine.LanguageStore = store
	engine.EnglishReady = ready
	engine.LanguageResolver = func(stored string) (i18n.Locale, i18n.Source) {
		switch stored {
		case "ko":
			return i18n.LocaleKO, i18n.SourceConfig
		case "en":
			return i18n.LocaleEN, i18n.SourceConfig
		}
		return i18n.LocaleKO, i18n.SourceDefault
	}
	return engine, cat
}

// The order under test: validate, then write, then swap. A store that saw the
// new language already active would prove the engine swapped too early.
func TestSetLanguageValidatesWritesThenSwaps(t *testing.T) {
	store := &languageStore{path: "/state/config.yaml"}
	engine, cat := languageEngine(t, store, true)

	report, err := engine.SetLanguage("en_US")
	if err != nil {
		t.Fatalf("SetLanguage: %v", err)
	}
	if got, want := store.written, []string{"en"}; len(got) != 1 || got[0] != want[0] {
		t.Fatalf("stored values = %v, want %v (the reduced value)", got, want)
	}
	if store.catalogAtWrite != i18n.LocaleKO {
		t.Fatalf("catalog was %q while writing; the swap happened before the write", store.catalogAtWrite)
	}
	if cat.Active() != i18n.LocaleEN {
		t.Fatalf("catalog active = %q, want en after the write", cat.Active())
	}
	if report.Stored != "en" || report.Effective != "en" || report.Source != string(i18n.SourceConfig) {
		t.Fatalf("report = %+v", report)
	}
	if report.ConfigPath != "/state/config.yaml" {
		t.Fatalf("config path = %q", report.ConfigPath)
	}
}

func TestSetLanguageRejectsEnglishWhileNotReady(t *testing.T) {
	store := &languageStore{path: "/state/config.yaml"}
	engine, cat := languageEngine(t, store, false)

	if _, err := engine.SetLanguage("en"); !errors.Is(err, core.ErrLanguageNotReady) {
		t.Fatalf("error = %v, want ErrLanguageNotReady", err)
	}
	if len(store.written) != 0 {
		t.Fatalf("a rejected value was written: %v", store.written)
	}
	if cat.Active() != i18n.LocaleKO {
		t.Fatalf("catalog active = %q, want unchanged Korean", cat.Active())
	}
}

func TestSetLanguageRejectsAnUnknownValue(t *testing.T) {
	store := &languageStore{path: "/state/config.yaml"}
	engine, _ := languageEngine(t, store, true)

	for _, value := range []string{"fr", "", "  ", "auto-KR"} {
		if _, err := engine.SetLanguage(value); !errors.Is(err, core.ErrLanguageInvalid) {
			t.Fatalf("SetLanguage(%q) error = %v, want ErrLanguageInvalid", value, err)
		}
	}
	if len(store.written) != 0 {
		t.Fatalf("a rejected value was written: %v", store.written)
	}
}

// A store failure must leave the catalog alone: the process must not claim a
// language change it could not persist.
func TestSetLanguageLeavesTheCatalogOnAStoreFailure(t *testing.T) {
	store := &languageStore{path: "/state/config.yaml", writeErr: errors.New("disk full")}
	engine, cat := languageEngine(t, store, true)

	if _, err := engine.SetLanguage("en"); err == nil {
		t.Fatal("SetLanguage succeeded although the write failed")
	}
	if cat.Active() != i18n.LocaleKO {
		t.Fatalf("catalog active = %q, want unchanged Korean", cat.Active())
	}
}

// Report is what the language command prints: effective, why, stored, path.
func TestLanguageReportNamesTheSourceAndTheStoredValue(t *testing.T) {
	store := &languageStore{stored: "en", path: "/state/config.yaml"}
	engine, cat := languageEngine(t, store, true)
	cat.SetLocale(i18n.LocaleEN)

	report := engine.Report()
	if report.Effective != "en" || report.Source != string(i18n.SourceConfig) {
		t.Fatalf("report = %+v", report)
	}
	if report.Stored != "en" {
		t.Fatalf("stored = %q, want en", report.Stored)
	}
	if report.ConfigPath != "/state/config.yaml" {
		t.Fatalf("config path = %q", report.ConfigPath)
	}
}

func TestLanguageReportWithoutAStoreIsUnavailable(t *testing.T) {
	cat, err := i18n.New()
	if err != nil {
		t.Fatal(err)
	}
	engine := core.NewEngine(core.NewRegistry(), nil, nil, nil, nil)
	engine.Catalog = cat

	report := engine.Report()
	if report.Effective != string(cat.Active()) {
		t.Fatalf("effective = %q, want %q", report.Effective, cat.Active())
	}
	if report.ConfigPath != "" || report.Stored != "" {
		t.Fatalf("report = %+v, want no stored value", report)
	}
	if _, err := engine.SetLanguage("ko"); !errors.Is(err, core.ErrLanguageUnavailable) {
		t.Fatalf("SetLanguage error = %v, want ErrLanguageUnavailable", err)
	}
}

// The invocation carries the catalog the run was started in, so a feature can
// resolve its own diagnostics in the same language (decision D2).
func TestInvocationCarriesTheEngineCatalog(t *testing.T) {
	var got *i18n.Catalog
	feature := &testFeature{
		desc: readOnlyDescriptor("status"),
		run: func(ctx context.Context, in core.Invocation) (any, error) {
			got = in.Catalog
			return nil, nil
		},
	}
	h := newHarness(t, feature)
	if res := h.run(t, core.Request{Feature: "status"}); res.Outcome != core.OutcomeSuccess {
		t.Fatalf("outcome = %q (%+v)", res.Outcome, res.Diagnostics)
	}
	if got == nil {
		t.Fatal("invocation catalog is nil")
	}
	if h.engine.Catalog != nil && got != h.engine.Catalog {
		t.Fatal("invocation catalog is not the engine's catalog")
	}
	if got.Active() != i18n.LocaleKO {
		t.Fatalf("invocation catalog active = %q, want ko", got.Active())
	}
}
