package core

import (
	"errors"

	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/locale"
)

// Language is the report the language command prints: the language in effect,
// why it won, the stored request value, and the file that holds it
// (docs/i18n.md §6.1).
type Language struct {
	Effective  string `json:"effective"`
	Source     string `json:"source"`
	Stored     string `json:"stored"`
	ConfigPath string `json:"config_path"`
}

// LanguageStore persists the user's language preference. The engine is the only
// writer: the CLI and the TUI call SetLanguage and never touch the file.
type LanguageStore interface {
	// StoredLanguage returns the persisted request (auto, ko or en), or "" when
	// nothing has been stored.
	StoredLanguage() (string, error)
	// StoreLanguage persists one validated request value.
	StoreLanguage(value string) error
	// LanguageConfigPath is where the preference lives, whether or not the file
	// exists yet.
	LanguageConfigPath() string
}

// LanguageResolver recomputes the effective language for one stored value. The
// application installs it from the process inputs (flag, environment, system
// locale), so the engine never reads the environment itself.
type LanguageResolver func(stored string) (i18n.Locale, i18n.Source)

var (
	// ErrLanguageInvalid means the value is not auto, ko, en or a locale form
	// of one.
	ErrLanguageInvalid = errors.New("language: unknown value")
	// ErrLanguageNotReady means English was requested while the English
	// catalog is not approved yet.
	ErrLanguageNotReady = errors.New("language: English is not ready")
	// ErrLanguageUnavailable means no preference store is wired in, so the
	// language cannot be changed in this process.
	ErrLanguageUnavailable = errors.New("language: preference store is not configured")
)

// EnglishAvailable reports whether English may be selected. It is the seam the
// language feature reads to build its option list, so no screen reads the
// release gate itself.
func (e *Engine) EnglishAvailable() bool { return e != nil && e.EnglishReady }

// Report returns the language in effect without changing anything.
func (e *Engine) Report() Language {
	report := Language{}
	stored := ""
	if e != nil && e.LanguageStore != nil {
		report.ConfigPath = e.LanguageStore.LanguageConfigPath()
		if value, err := e.LanguageStore.StoredLanguage(); err == nil {
			stored = value
		}
	}
	effective, source := e.effectiveLocale(stored)
	if e != nil && e.Catalog != nil {
		// The catalog is what every surface resolves through, so it is the
		// authority on the language this process is running in.
		effective = e.Catalog.Active()
	}
	report.Effective = string(effective)
	report.Source = string(source)
	report.Stored = stored
	return report
}

// SetLanguage validates the value, writes it through the store and then swaps
// the active catalog. The order matters: a failed write must not change the
// language the process shows, and a stored value must never be a value this
// process refused to run.
func (e *Engine) SetLanguage(value string) (Language, error) {
	if e == nil || e.LanguageStore == nil {
		return Language{}, ErrLanguageUnavailable
	}
	req, ok := locale.ParseRequest(value)
	if !ok {
		return Language{}, ErrLanguageInvalid
	}
	if req == i18n.LocaleEN && !e.EnglishReady {
		return Language{}, ErrLanguageNotReady
	}
	if err := e.LanguageStore.StoreLanguage(string(req)); err != nil {
		return Language{}, err
	}
	if e.Catalog != nil {
		effective, _ := e.effectiveLocale(string(req))
		e.Catalog.SetLocale(effective)
	}
	return e.Report(), nil
}

// effectiveLocale answers "which language do these inputs select". A resolver is
// installed by the application; a directly built engine falls back to the
// stored request, and auto keeps the language the process already runs in
// because only the application can read the system locale.
func (e *Engine) effectiveLocale(stored string) (i18n.Locale, i18n.Source) {
	if e != nil && e.LanguageResolver != nil {
		return e.LanguageResolver(stored)
	}
	if e != nil {
		switch i18n.Locale(stored) {
		case i18n.LocaleKO:
			return i18n.LocaleKO, i18n.SourceConfig
		case i18n.LocaleEN:
			return i18n.LocaleEN, i18n.SourceConfig
		}
		return e.catalog().Active(), i18n.SourceDefault
	}
	return i18n.LocaleKO, i18n.SourceDefault
}
