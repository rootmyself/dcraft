package i18n_test

import (
	"testing"
	"testing/fstest"

	"github.com/rootmyself/dcraft/internal/i18n"
)

// The fixture set is the one from docs/i18n.md §4.4: enough keys to exercise a
// plain label, a formatted hint and an English plural pair.
const (
	fixtureKO = `version: 1
messages:
  - id: feature.status.title
    ko: 서비스 상태
  - id: ui.visual.hint_below
    args: [count:int]
    ko: "↓ %d개 더 있음 · PgUp/PgDn"
  - id: feature.status.count
    args: [count:int]
    one: "서비스 %d개"
`
	fixtureEN = `version: 1
messages:
  - id: feature.status.title
    en: Stack status
  - id: ui.visual.hint_below
    en: "%d more below · PgUp/PgDn"
  - id: feature.status.count
    one: "Service %d"
    other: "%d services"
`
)

func mustLoad(t *testing.T, ko, en string) *i18n.Catalog {
	t.Helper()
	cat, err := i18n.NewFromFS(fstest.MapFS{
		"ko.yaml": {Data: []byte(ko)},
		"en.yaml": {Data: []byte(en)},
	})
	if err != nil {
		t.Fatalf("NewFromFS: %v", err)
	}
	return cat
}

// English copy is approved and shipping (ticket 7). The gate must stay open:
// closing it would silently return every English locale to Korean.
func TestEnglishReadyIsEnabled(t *testing.T) {
	if !i18n.EnglishReady {
		t.Fatal("EnglishReady = false; the approved English catalog is gated")
	}
}

// A new catalog starts in Korean and a switch is visible on the next lookup,
// without rebuilding the catalog.
func TestCatalogDefaultsToKoreanAndSwitchesImmediately(t *testing.T) {
	cat := mustLoad(t, fixtureKO, fixtureEN)
	if got := cat.Active(); got != i18n.LocaleKO {
		t.Fatalf("Active() = %q, want %q", got, i18n.LocaleKO)
	}
	if got := cat.Text("feature.status.title"); got != "서비스 상태" {
		t.Fatalf("Korean title = %q", got)
	}
	cat.SetLocale(i18n.LocaleEN)
	if got := cat.Active(); got != i18n.LocaleEN {
		t.Fatalf("Active() after switch = %q, want %q", got, i18n.LocaleEN)
	}
	if got := cat.Text("feature.status.title"); got != "Stack status" {
		t.Fatalf("English title = %q", got)
	}
}

// For answers "how does this text read in that locale" without switching the
// catalog the UI is drawing in. A displayed result resolves through it so a
// language switch cannot retranslate what is already on screen.
func TestForResolvesAnExplicitLocaleWithoutSwitching(t *testing.T) {
	cat := mustLoad(t, fixtureKO, fixtureEN)
	en := cat.For(i18n.LocaleEN)
	if got := en.Text("feature.status.title"); got != "Stack status" {
		t.Fatalf("For(en) title = %q", got)
	}
	if got := en.Active(); got != i18n.LocaleEN {
		t.Fatalf("For(en) Active() = %q", got)
	}
	if got := cat.Active(); got != i18n.LocaleKO {
		t.Fatalf("For(en) switched the source catalog to %q", got)
	}
	if got := cat.Text("feature.status.title"); got != "서비스 상태" {
		t.Fatalf("source catalog title after For = %q", got)
	}
	// A locale that names no loaded catalog leaves the source language alone
	// instead of silently becoming the first loaded one.
	if got := cat.For(i18n.Locale("fr")).Active(); got != i18n.LocaleKO {
		t.Fatalf("For(unknown) Active() = %q", got)
	}
	cat.SetLocale(i18n.LocaleEN)
	if got := cat.For(i18n.Locale("fr")).Active(); got != i18n.LocaleEN {
		t.Fatalf("For(unknown) from English Active() = %q", got)
	}
}

// A message renders its declared arguments; a raw value is data and never
// depends on the catalog.
func TestTextRendersArgumentsAndRawValues(t *testing.T) {
	cat := mustLoad(t, fixtureKO, fixtureEN)
	if got, want := i18n.Msg("ui.visual.hint_below", 3).String(cat), "↓ 3개 더 있음 · PgUp/PgDn"; got != want {
		t.Fatalf("formatted hint = %q, want %q", got, want)
	}
	raw := i18n.Raw("/work/acme-platform")
	if got := raw.String(nil); got != "/work/acme-platform" {
		t.Fatalf("raw value = %q", got)
	}
}

// A hint whose counts change every frame is stored as a template and formatted
// per draw. Template therefore returns the text with its verbs intact; Text
// would leave %!d(MISSING) because no argument was supplied.
func TestTemplateKeepsArgumentsUnapplied(t *testing.T) {
	cat := mustLoad(t, fixtureKO, fixtureEN)
	if got, want := cat.Template("ui.visual.hint_below"), "↓ %d개 더 있음 · PgUp/PgDn"; got != want {
		t.Fatalf("Template = %q, want %q", got, want)
	}
	if got, want := cat.Text("ui.visual.hint_below", 3), "↓ 3개 더 있음 · PgUp/PgDn"; got != want {
		t.Fatalf("Text = %q, want %q", got, want)
	}
}

// English selects singular and plural forms; Korean keeps its single form.
func TestPluralFormsFollowTheActiveLanguage(t *testing.T) {
	cat := mustLoad(t, fixtureKO, fixtureEN)
	if got := cat.Text("feature.status.count", 1); got != "서비스 1개" {
		t.Fatalf("Korean count 1 = %q", got)
	}
	if got := cat.Text("feature.status.count", 4); got != "서비스 4개" {
		t.Fatalf("Korean count 4 = %q", got)
	}
	cat.SetLocale(i18n.LocaleEN)
	if got := cat.Text("feature.status.count", 1); got != "Service 1" {
		t.Fatalf("English count 1 = %q", got)
	}
	if got := cat.Text("feature.status.count", 4); got != "4 services" {
		t.Fatalf("English count 4 = %q", got)
	}
}

// A typo must be visible in the output rather than silently replaced by another
// language's text. The loader rejects an incomplete catalog, so this only fires
// when a caller invents a key.
func TestUnknownMessageIDIsVisible(t *testing.T) {
	cat := mustLoad(t, fixtureKO, fixtureEN)
	if got := cat.Text("feature.status.missing"); got != "feature.status.missing" {
		t.Fatalf("unknown id rendered %q, want the id itself", got)
	}
}

// Catalog is read on every render while the TUI can switch the locale at the
// same time; the race detector is the real assertion here.
func TestCatalogIsSafeForConcurrentReadAndSwitch(t *testing.T) {
	cat := mustLoad(t, fixtureKO, fixtureEN)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 200; i++ {
			cat.SetLocale(i18n.LocaleEN)
			cat.SetLocale(i18n.LocaleKO)
		}
	}()
	for i := 0; i < 200; i++ {
		switch got := cat.Text("feature.status.title"); got {
		case "서비스 상태", "Stack status":
		default:
			t.Fatalf("title = %q during a switch", got)
		}
	}
	<-done
}
