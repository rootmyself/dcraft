package core

import (
	"fmt"
	"sync"

	"github.com/rootmyself/dcraft/internal/i18n"
)

// validationCatalog is the catalog descriptor text is checked against at
// registration.
//
// Validation asks one question: does this key exist? Key parity is a load-time
// rule in internal/i18n, so the active language cannot change the answer, and a
// single shared catalog answers it for every descriptor. This is not the user's
// language choice: rendering still resolves through the *i18n.Catalog the
// interface was given.
var validationCatalog = sync.OnceValues(func() (*i18n.Catalog, error) {
	return i18n.New()
})

// DefaultCatalog is the embedded catalog the process falls back to before the
// user's language choice is wired in. Ticket 3 stores the resolved locale in one
// catalog instance and injects it; until then the CLI, the TUI and a directly
// built engine resolve through this one, which starts in Korean.
func DefaultCatalog() *i18n.Catalog {
	cat, _ := validationCatalog()
	return cat
}

// resolveText proves one user-facing text can be rendered. A raw value must not
// be blank. A message must name a key the catalog knows, and its arguments are
// resolved too so a typo in a placeholder is caught in the same pass.
//
// The second return value is the unresolved key, which is what the caller names
// in its error.
func resolveText(c *i18n.Catalog, text i18n.Text) (bool, i18n.MsgID) {
	switch text.Kind {
	case i18n.TextRaw:
		return hasContent(text.Raw), ""
	default:
		if text.Msg == "" {
			return false, ""
		}
		if !resolvable(c, text.Msg) {
			return false, text.Msg
		}
		return true, ""
	}
}

// resolvable reports whether the catalog has a message for id. It is defined by
// Catalog.Text's contract: an unknown ID is returned as the ID itself rather
// than silently printing another language's text.
func resolvable(c *i18n.Catalog, id i18n.MsgID) bool {
	if c == nil {
		return false
	}
	return c.Text(id) != string(id)
}

// hasContent reports whether s carries anything but whitespace. It is the one
// emptiness rule the text fields share.
func hasContent(s string) bool {
	for _, r := range s {
		switch r {
		case ' ', '\t', '\n', '\r':
		default:
			return true
		}
	}
	return false
}

// validateText rejects an empty or unresolvable text, naming the field so the
// fix is local.
func validateText(c *i18n.Catalog, feature, field string, text i18n.Text) error {
	if ok, key := resolveText(c, text); !ok {
		return missingTextError(feature, field, key)
	}
	return nil
}

// validateUsage checks the command skeleton and the optional note. Every Arg
// must resolve; the literals are the command itself and are never translated. A
// zero note means "no note", so only a note that names a key is checked.
func validateUsage(c *i18n.Catalog, feature, field string, usage Usage) error {
	if usage.empty(c) {
		return missingTextError(feature, field, "")
	}
	for _, seg := range usage.Segments {
		if seg.Arg == "" {
			continue
		}
		if !resolvable(c, seg.Arg) {
			return missingTextError(feature, field+" placeholder", seg.Arg)
		}
	}
	if usage.Note.Kind == i18n.TextMsg && usage.Note.Msg != "" {
		return validateText(c, feature, field+" note", usage.Note)
	}
	return nil
}

// missingTextError states the feature, the field and, when there is one, the key
// that did not resolve. A key is the only part a reader has to look up, so it is
// quoted exactly as written.
func missingTextError(feature, field string, key i18n.MsgID) error {
	if key == "" {
		return fmt.Errorf("feature %q: %s is required", feature, field)
	}
	return fmt.Errorf("feature %q: %s names message %q, which the catalog does not have", feature, field, key)
}
