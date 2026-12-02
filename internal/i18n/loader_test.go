package i18n_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rootmyself/dcraft/internal/i18n"
)

// Each case is one rule from docs/i18n.md §4.4. The fixtures are deliberately
// small: a rule that only fails on a large catalog is a rule that will not fail
// when someone edits a real key.
func TestLoaderRejectsBrokenCatalogs(t *testing.T) {
	cases := []struct {
		name string
		ko   string
		en   string
		// want is a fragment of the error. A broad match keeps the test from
		// pinning wording that the next ticket may improve, while still
		// proving which rule fired.
		want string
	}{
		{
			name: "key missing in English",
			ko: `version: 1
messages:
  - id: feature.status.title
    ko: 서비스 상태
  - id: feature.status.summary
    ko: 서비스 요약
`,
			en: `version: 1
messages:
  - id: feature.status.title
    en: Stack status
`,
			want: "missing key",
		},
		{
			name: "key missing in Korean",
			ko: `version: 1
messages:
  - id: feature.status.title
    ko: 서비스 상태
`,
			en: `version: 1
messages:
  - id: feature.status.title
    en: Stack status
  - id: feature.status.summary
    en: Stack summary
`,
			want: "missing key",
		},
		{
			name: "empty Korean text",
			ko: `version: 1
messages:
  - id: feature.status.title
    ko: ""
`,
			en: `version: 1
messages:
  - id: feature.status.title
    en: Stack status
`,
			want: "has no text",
		},
		{
			name: "whitespace-only English text",
			ko: `version: 1
messages:
  - id: feature.status.title
    ko: 서비스 상태
`,
			en: `version: 1
messages:
  - id: feature.status.title
    en: "   "
`,
			want: "empty text",
		},
		{
			name: "verb count differs",
			ko: `version: 1
messages:
  - id: ui.visual.hint_below
    args: [count:int]
    ko: "↓ %d개 더 있음"
`,
			en: `version: 1
messages:
  - id: ui.visual.hint_below
    en: "%d more below (%d)"
`,
			want: "% verbs do not match",
		},
		{
			name: "verb order differs",
			ko: `version: 1
messages:
  - id: ui.visual.hint_below
    args: [count:int, label:string]
    ko: "%d개 %s"
`,
			en: `version: 1
messages:
  - id: ui.visual.hint_below
    en: "%s: %d"
`,
			want: "% verbs do not match",
		},
		{
			name: "verb type differs",
			ko: `version: 1
messages:
  - id: ui.visual.hint_below
    args: [count:int]
    ko: "%d개 더 있음"
`,
			en: `version: 1
messages:
  - id: ui.visual.hint_below
    en: "%s more below"
`,
			want: "% verbs do not match",
		},
		{
			name: "declared int used with string verb",
			ko: `version: 1
messages:
  - id: ui.visual.hint_below
    args: [count:int]
    ko: "%s개 더 있음"
`,
			en: `version: 1
messages:
  - id: ui.visual.hint_below
    en: "%s more below"
`,
			want: "used with %s",
		},
		{
			name: "Korean plural without English other",
			ko: `version: 1
messages:
  - id: feature.status.count
    args: [count:int]
    one: "서비스 %d개"
`,
			en: `version: 1
messages:
  - id: feature.status.count
    en: "Service %d"
`,
			want: "plural pair exists in one language only",
		},
		{
			name: "English one without other",
			ko: `version: 1
messages:
  - id: feature.status.count
    args: [count:int]
    ko: "서비스 %d개"
`,
			en: `version: 1
messages:
  - id: feature.status.count
    one: "Service %d"
`,
			want: "one without other",
		},
		{
			name: "duplicate ID in Korean",
			ko: `version: 1
messages:
  - id: feature.status.title
    ko: 서비스 상태
  - id: feature.status.title
    ko: 상태
`,
			en: `version: 1
messages:
  - id: feature.status.title
    en: Stack status
`,
			want: "duplicate id",
		},
		{
			name: "duplicate ID in English",
			ko: `version: 1
messages:
  - id: feature.status.title
    ko: 서비스 상태
`,
			en: `version: 1
messages:
  - id: feature.status.title
    en: Stack status
  - id: feature.status.title
    en: Status
`,
			want: "duplicate id",
		},
		{
			name: "unknown YAML key in Korean",
			ko: `version: 1
messages:
  - id: feature.status.title
    ko: 서비스 상태
    korean: 상태
`,
			en: `version: 1
messages:
  - id: feature.status.title
    en: Stack status
`,
			want: "field korean not found",
		},
		{
			name: "unknown YAML key at the root",
			ko: `version: 1
locales:
  - ko
messages:
  - id: feature.status.title
    ko: 서비스 상태
`,
			en: `version: 1
messages:
  - id: feature.status.title
    en: Stack status
`,
			want: "field locales not found",
		},
		{
			name: "language field in the wrong file",
			ko: `version: 1
messages:
  - id: feature.status.title
    ko: 서비스 상태
`,
			en: `version: 1
messages:
  - id: feature.status.title
    ko: Stack status
`,
			want: "field ko not found",
		},
		{
			name: "unknown argument type",
			ko: `version: 1
messages:
  - id: ui.visual.hint_below
    args: [count:float]
    ko: "%d개 더 있음"
`,
			en: `version: 1
messages:
  - id: ui.visual.hint_below
    en: "%d more below"
`,
			want: "unknown type",
		},
		{
			name: "argument without a type",
			ko: `version: 1
messages:
  - id: ui.visual.hint_below
    args: [count]
    ko: "%d개 더 있음"
`,
			en: `version: 1
messages:
  - id: ui.visual.hint_below
    en: "%d more below"
`,
			want: "not name:type",
		},
		{
			name: "unsupported version",
			ko: `version: 2
messages:
  - id: feature.status.title
    ko: 서비스 상태
`,
			en: `version: 2
messages:
  - id: feature.status.title
    en: Stack status
`,
			want: "unsupported version",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := i18n.NewFromFS(fstest.MapFS{
				"ko.yaml": {Data: []byte(tc.ko)},
				"en.yaml": {Data: []byte(tc.en)},
			})
			if err == nil {
				t.Fatal("NewFromFS accepted a broken catalog")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want it to mention %q", err, tc.want)
			}
		})
	}
}

// A file that is not valid YAML at all must fail the load instead of yielding
// an empty catalog that silently renders IDs.
func TestLoaderRejectsMalformedYAML(t *testing.T) {
	_, err := i18n.NewFromFS(fstest.MapFS{
		"ko.yaml": {Data: []byte("version: 1\nmessages: [")},
		"en.yaml": {Data: []byte(fixtureEN)},
	})
	if err == nil {
		t.Fatal("NewFromFS accepted malformed YAML")
	}
}

// The real embedded catalog is part of the contract: it must satisfy the loader
// before the first string moves.
func TestEmbeddedCatalogLoads(t *testing.T) {
	cat, err := i18n.New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := cat.Text("feature.status.title"); got != "서비스 상태" {
		t.Fatalf("embedded Korean title = %q", got)
	}
	cat.SetLocale(i18n.LocaleEN)
	if got := cat.Text("feature.status.title"); got != "Stack status" {
		t.Fatalf("embedded English title = %q", got)
	}
}
