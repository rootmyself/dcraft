package core_test

import (
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// text and usage are the two shapes user-facing descriptor text takes. Tests
// that only exercise the contract do not need a real catalog key, so the helpers
// build raw values and a literal-only skeleton. A test that proves the catalog
// is consulted names a key explicitly.
func text(value string) i18n.Text { return i18n.Raw(value) }

func usage(skeleton string) core.Usage {
	return core.Usage{Segments: []core.UsageSegment{{Literal: skeleton}}}
}

// plain resolves a text in Korean, which is what a reader sees. i18n.Text holds
// a slice, so it is never comparable: a test compares rendered output.
func plain(t testing.TB, value i18n.Text) string {
	t.Helper()
	cat, err := i18n.New()
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return value.String(cat)
}

// plainUsage resolves a command skeleton in Korean.
func plainUsage(t testing.TB, value core.Usage) string {
	t.Helper()
	cat, err := i18n.New()
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return value.String(cat)
}

// catalog loads the embedded catalog once per call. The catalog is immutable
// after load except for its active locale, so a test that switches language owns
// its own instance.
func catalog(t testing.TB) *i18n.Catalog {
	t.Helper()
	cat, err := i18n.New()
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return cat
}
