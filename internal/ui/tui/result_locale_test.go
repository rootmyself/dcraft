package tui

import (
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// A finished result keeps the language it was produced in. The active catalog
// can change while the result is still on screen; the result's own Locale wins
// so the reader is never shown a half-translated report.
func TestFinishedResultResolvesThroughItsOwnLocale(t *testing.T) {
	active := i18n.MustNew()
	m := &Model{catalog: active}

	korean := core.Result{Locale: string(i18n.LocaleKO)}
	active.SetLocale(i18n.LocaleEN)
	if got := m.catalogForResult(korean).Active(); got != i18n.LocaleKO {
		t.Fatalf("finished Korean result resolved in %q", got)
	}

	english := core.Result{Locale: string(i18n.LocaleEN)}
	if got := m.catalogForResult(english).Active(); got != i18n.LocaleEN {
		t.Fatalf("finished English result resolved in %q", got)
	}

	// A directly assembled result carries no locale; the active catalog is the
	// only language it can have.
	active.SetLocale(i18n.LocaleKO)
	if got := m.catalogForResult(core.Result{}).Active(); got != i18n.LocaleKO {
		t.Fatalf("locale-less result resolved in %q", got)
	}
}
