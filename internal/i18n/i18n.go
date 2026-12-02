// Package i18n owns the message catalog and the active user language.
//
// It is a leaf package: nothing under internal/ is imported here, so core and
// the UI layers can depend on it without inverting the dependency rule in
// docs/architecture.md §1.
//
// One YAML file per language is embedded at build time. The loader validates the
// whole catalog before the first string is resolved; a missing key or a
// mismatched % verb is a load failure, never a warning.
package i18n

// Locale is a user language.
type Locale string

// MsgID is a dotted, globally unique key such as "feature.status.title".
type MsgID string

const (
	// LocaleKO is Korean, the canonical catalog language.
	LocaleKO Locale = "ko"
	// LocaleEN is English.
	LocaleEN Locale = "en"
	// LocaleAuto follows the system locale; it is a request value only and
	// never names a catalog.
	LocaleAuto Locale = "auto"
)

// Source records why the effective locale won, from strongest to weakest.
type Source string

const (
	// SourceFlag is the --lang flag.
	SourceFlag Source = "flag"
	// SourceEnv is the DCRAFT_LANG environment variable.
	SourceEnv Source = "env"
	// SourceConfig is the stored user config file.
	SourceConfig Source = "config"
	// SourceLocale is the system locale.
	SourceLocale Source = "locale"
	// SourceDefault is the built-in fallback, Korean.
	SourceDefault Source = "default"
)

// EnglishReady reports whether the English catalog is complete and approved.
//
// It is a package-level variable, not a constant, so the release can flip it in
// one place (docs/i18n.md §4.4). The release default is true: en.yaml is
// complete and every gate is open. A test injects readiness through the
// app/tui/resolver options instead of mutating this variable. If a future
// language is drafted, the default flips back to false so its catalog can be
// finished behind the gate without shipping a half-translated interface.
var EnglishReady = true
