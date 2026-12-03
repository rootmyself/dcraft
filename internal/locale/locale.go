// Package locale resolves the user's interface language.
//
// The order is fixed by docs/i18n.md §5.1: --lang, DCRAFT_LANG, the stored user
// config, the system locale, then Korean. Every source arrives as an argument,
// so a test proves one precedence step without touching the process
// environment and core never has to read it either.
//
// The resolver is pure and returns warnings as unresolved i18n.Text, so the
// caller renders them in the language that actually won.
package locale

import (
	"errors"
	"strings"

	"github.com/rootmyself/dcraft/internal/i18n"
)

// Inputs are the five sources, already read. Flag is the validated --lang
// request and is empty when the flag was absent; the process entry validates it
// with ParseFlag before it reaches here, because an invalid flag is a usage
// error rather than a fallback. Stored is config.yaml's language value.
type Inputs struct {
	Flag   i18n.Locale
	Env    string
	Stored string
	System string
}

// Resolved is one locale resolution: the effective language, why it won, the
// stored value that was offered, and the one-line warnings the caller prints.
type Resolved struct {
	Locale   i18n.Locale
	Source   i18n.Source
	Stored   string
	Warnings []i18n.Text
}

// ErrInvalidValue means the value is not auto, ko, en or a locale form of one.
var ErrInvalidValue = errors.New("locale: unknown language")

// ErrNotReady means English was requested while the English catalog is not
// approved yet (docs/i18n.md §5.2).
var ErrNotReady = errors.New("locale: English is not ready")

// Resolve applies the precedence order. An invalid or unusable source is
// skipped with one warning, never an error: a settings file or an ambient
// environment variable must not block an unrelated command.
func Resolve(in Inputs, englishReady bool) Resolved {
	res := Resolved{Stored: strings.TrimSpace(in.Stored)}

	if in.Flag != "" {
		// The entry validates --lang before it gets here; a value that names no
		// request is treated as absent rather than selecting an unknown
		// language for the process.
		if req, ok := ParseRequest(string(in.Flag)); ok {
			return settle(res, in, req, i18n.SourceFlag, englishReady)
		}
	}
	if value := strings.TrimSpace(in.Env); value != "" {
		switch req, ok := ParseRequest(value); {
		case !ok:
			res.Warnings = append(res.Warnings, i18n.Msg("locale.warning.env_invalid", value))
		case req == i18n.LocaleEN && !englishReady:
			// An environment variable is ambient: it must warn and fall
			// through, never fail a command the user did not aim at language.
			res.Warnings = append(res.Warnings, i18n.Msg("locale.warning.env_not_ready"))
		default:
			return settle(res, in, req, i18n.SourceEnv, englishReady)
		}
	}
	if res.Stored != "" {
		if req, ok := ParseRequest(res.Stored); ok {
			// The stored value obeys the same gate as every other source. An
			// English request before English ships is unusable, so it warns and
			// falls through instead of silently selecting a catalog that is not
			// approved (docs/i18n.md §5.2).
			if req == i18n.LocaleEN && !englishReady {
				res.Warnings = append(res.Warnings, i18n.Msg("locale.warning.stored_not_ready"))
			} else {
				return settle(res, in, req, i18n.SourceConfig, englishReady)
			}
		} else {
			res.Warnings = append(res.Warnings, i18n.Msg("locale.warning.stored_invalid", res.Stored))
		}
	}
	return system(res, in.System, englishReady)
}

// settle turns one accepted request into a resolution. auto means "ignore the
// stored value and follow the terminal", so it resolves through the system
// locale instead of letting the config step run.
func settle(res Resolved, in Inputs, req i18n.Locale, source i18n.Source, englishReady bool) Resolved {
	if req == i18n.LocaleAuto {
		return system(res, in.System, englishReady)
	}
	res.Locale = req
	res.Source = source
	return res
}

// system maps the terminal locale: ko* is Korean, everything else is English
// once English ships. Before that every non-Korean locale stays Korean, so an
// English machine sees the unchanged Korean experience.
func system(res Resolved, value string, englishReady bool) Resolved {
	if strings.TrimSpace(value) == "" {
		res.Locale = i18n.LocaleKO
		res.Source = i18n.SourceDefault
		return res
	}
	res.Source = i18n.SourceLocale
	switch PrimarySubtag(value) {
	case "ko":
		res.Locale = i18n.LocaleKO
	default:
		if englishReady {
			res.Locale = i18n.LocaleEN
			return res
		}
		res.Locale = i18n.LocaleKO
	}
	return res
}

// ParseFlag validates one --lang value and applies the English gate. The entry
// uses it before app.New so an invalid flag fails with exit 2 before any target
// resolution or Docker call.
func ParseFlag(value string, englishReady bool) (i18n.Locale, error) {
	req, ok := ParseRequest(value)
	if !ok {
		return "", ErrInvalidValue
	}
	if req == i18n.LocaleEN && !englishReady {
		return "", ErrNotReady
	}
	return req, nil
}

// ParseRequest reduces one accepted spelling to a request value: auto, ko, en,
// or a locale form such as ko-KR, en_US or ko_KR.UTF-8 reduced to its primary
// subtag. A value that names no language returns false.
func ParseRequest(value string) (i18n.Locale, bool) {
	// auto is a request, not a language tag: "auto-KR" names nothing and must
	// be rejected instead of reduced to auto by the subtag rule.
	if strings.ToLower(strings.TrimSpace(value)) == string(i18n.LocaleAuto) {
		return i18n.LocaleAuto, true
	}
	switch PrimarySubtag(value) {
	case string(i18n.LocaleKO):
		return i18n.LocaleKO, true
	case string(i18n.LocaleEN):
		return i18n.LocaleEN, true
	}
	return "", false
}

// PrimarySubtag keeps the language part of a locale value: ko_KR.UTF-8 → ko,
// en-US → en, C.UTF-8 → c. It is the one spelling rule for the flag, the
// environment, the config file and the terminal locale.
func PrimarySubtag(value string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	if i := strings.IndexAny(v, ".@"); i >= 0 {
		v = v[:i]
	}
	if i := strings.IndexAny(v, "-_"); i >= 0 {
		v = v[:i]
	}
	return v
}

// SystemLocale returns the locale value the process runs under, with the same
// LC_ALL/LC_CTYPE/LANG precedence visual.UTFLocale uses. An unset locale
// returns empty, which resolves to Korean through the default step.
func SystemLocale(getenv func(string) string) string {
	if getenv == nil {
		return ""
	}
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
	}
	return ""
}
