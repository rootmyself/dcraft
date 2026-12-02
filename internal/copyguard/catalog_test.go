package copyguard

import (
	"regexp"
	"strings"
	"testing"
)

// The catalog tests use the same shape as the Go scanner tests: build a
// throwaway repository root, run the real rule against it, and assert both the
// failure and the message naming the key. A rule tested only on the real
// catalog would be invisible until someone writes the first bad string.

const validKO = `version: 1
messages:
  - id: feature.status.title
    ko: 서비스 상태
`
const validEN = `version: 1
messages:
  - id: feature.status.title
    en: Stack status
`

// A formal Korean ending in ko.yaml is the same copy bug as one in Go source.
func TestKoreanCatalogRejectsFormalEnding(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", `version: 1
messages:
  - id: feature.status.title
    ko: 서비스를 확인합니다
`)
	writeCatalog(t, root, "en.yaml", validEN)
	violations := scanKoreanCatalogs(t, root, formalEnding)
	if len(violations) != 1 {
		t.Fatalf("violations = %d, want 1: %+v", len(violations), violations)
	}
	if !strings.Contains(violations[0].text, "feature.status.title") {
		t.Fatalf("violation does not name the key: %+v", violations[0])
	}
}

// The Korean rules apply to every Korean-shaped catalog field, including a
// plural form, not just `ko`.
func TestKoreanCatalogScansPluralForms(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", `version: 1
messages:
  - id: feature.status.count
    args: [count:int]
    one: "서비스 %d개를 확인하세요"
`)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: feature.status.count
    one: "Service %d"
    other: "%d services"
`)
	violations := scanKoreanCatalogs(t, root, formalEnding)
	if len(violations) != 1 {
		t.Fatalf("violations = %d, want 1: %+v", len(violations), violations)
	}
	if !strings.Contains(violations[0].text, "one") {
		t.Fatalf("violation does not name the one field: %+v", violations[0])
	}
}

// A translationese phrase in the catalog is the same copy bug.
func TestKoreanCatalogRejectsTranslationese(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", `version: 1
messages:
  - id: feature.status.title
    ko: 이를 통해 상태 확인
`)
	writeCatalog(t, root, "en.yaml", validEN)
	if violations := scanKoreanCatalogs(t, root, translationese); len(violations) != 1 {
		t.Fatalf("violations = %d, want 1: %+v", len(violations), violations)
	}
}

// The English rule set is separate: an English text is never judged by a Korean
// ending rule, and a Korean text is never judged by the English punctuation
// rules.
func TestEnglishCatalogRejectsExclamationMark(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", validKO)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: feature.status.title
    en: Stack status!
`)
	violations := scanEnglishCatalogs(t, root)
	if len(violations) != 1 {
		t.Fatalf("violations = %d, want 1: %+v", len(violations), violations)
	}
	if !strings.Contains(violations[0].text, "exclamation") {
		t.Fatalf("violation does not name the rule: %+v", violations[0])
	}
}

// A hint over 60 characters fails. The fixture is 61 characters by
// construction: 60 letters plus the count placeholder.
func TestEnglishCatalogRejectsLongHint(t *testing.T) {
	hint := strings.Repeat("a", 58) + " %d"
	if len(hint) != 61 {
		t.Fatalf("fixture hint length = %d, want 61", len(hint))
	}
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", validKO)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: ui.visual.hint_below
    en: "`+hint+`"
`)
	violations := scanEnglishCatalogs(t, root)
	if len(violations) != 1 {
		t.Fatalf("violations = %d, want 1: %+v", len(violations), violations)
	}
	if !strings.Contains(violations[0].text, "60-character hint") {
		t.Fatalf("violation does not name the ceiling: %+v", violations[0])
	}
}

// A hint of exactly the ceiling passes: the boundary is inclusive, otherwise
// the rule silently shaves a character off the documented limit.
func TestEnglishCatalogAcceptsAHintAtTheCeiling(t *testing.T) {
	hint := strings.Repeat("a", 57) + " %d"
	if len(hint) != 60 {
		t.Fatalf("fixture hint length = %d, want 60", len(hint))
	}
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", validKO)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: ui.visual.hint_below
    en: "`+hint+`"
`)
	if violations := scanEnglishCatalogs(t, root); len(violations) != 0 {
		t.Fatalf("violations = %+v, want none", violations)
	}
}

// Each English shape has its own failure so a regression names the rule.
func TestEnglishCatalogRejectsBrokenShapes(t *testing.T) {
	cases := []struct {
		name string
		key  string
		text string
		want string
	}{
		{name: "trailing period on a label", key: "feature.status.title", text: "Stack status.", want: "trailing period"},
		{name: "trailing question mark on a hint", key: "ui.visual.hint_below", text: "Run this task?", want: "question mark"},
		{name: "double space", key: "feature.status.title", text: "Stack  status", want: "double space"},
		{name: "trailing space", key: "feature.status.title", text: "Stack status ", want: "trailing space"},
		{name: "menu label over 18", key: "menu.data_backup.label", text: strings.Repeat("a", 19), want: "18-character menu label"},
		{name: "nav heading over 12", key: "nav.section.inspect", text: strings.Repeat("a", 13), want: "12-character nav section heading"},
		{name: "badge over 12", key: "ui.badge.approval", text: strings.Repeat("a", 13), want: "12-character badge word"},
		{name: "table column over 14", key: "ui.table.column.header", text: strings.Repeat("a", 15), want: "14-character table column header"},
		{name: "summary over 90", key: "feature.status.summary", text: strings.Repeat("a", 91), want: "90-character one-line summary"},
		{name: "diagnostic over 120", key: "error.engine.unreachable", text: strings.Repeat("a", 121) + ".", want: "120-character diagnostic sentence"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeCatalog(t, root, "ko.yaml", validKO)
			writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: `+tc.key+`
    en: "`+tc.text+`"
`)
			violations := scanEnglishCatalogs(t, root)
			if len(violations) == 0 {
				t.Fatalf("no violation for %q", tc.text)
			}
			joined := violations[0].text
			for _, v := range violations[1:] {
				joined += " | " + v.text
			}
			if !strings.Contains(joined, tc.want) {
				t.Fatalf("violations = %q, want one mentioning %q", joined, tc.want)
			}
		})
	}
}

// A diagnostic sentence is the one class allowed to end with a period. This
// pins that the default is not accidentally the diagnostic class.
func TestEnglishDiagnosticMayEndWithAPeriod(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", validKO)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: error.engine.unreachable
    en: Docker Desktop is not running. Start Docker Desktop.
`)
	if violations := scanEnglishCatalogs(t, root); len(violations) != 0 {
		t.Fatalf("violations = %+v, want none", violations)
	}
}

// The Korean rule set must not fire on English punctuation, and the English rule
// set must not fire on a formal Korean ending. The two guards are separate on
// purpose (docs/copy-tone.en.md).
func TestCatalogRulesDoNotCrossLanguages(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", `version: 1
messages:
  - id: feature.status.title
    ko: 서비스를 확인합니다!
`)
	writeCatalog(t, root, "en.yaml", validEN)
	if violations := scanKoreanCatalogs(t, root, formalEnding); len(violations) != 1 {
		t.Fatalf("Korean violations = %d, want 1", len(violations))
	}
	if violations := scanEnglishCatalogs(t, root); len(violations) != 0 {
		t.Fatalf("English scanner judged ko.yaml: %+v", violations)
	}
}

// The real catalog is guarded by the same rules the fixtures prove. This is the
// test that fails when someone adds a key with a formal ending or a long label.
// It reports every language before failing so one run shows the whole problem.
func TestProductCatalogCopyTone(t *testing.T) {
	var found []violation
	for _, rule := range []*regexp.Regexp{formalEnding, danglingDetail, translationese} {
		found = append(found, scanKoreanCatalogs(t, repoRoot(t), rule)...)
	}
	found = append(found, scanEnglishCatalogs(t, repoRoot(t))...)
	if len(found) == 0 {
		return
	}
	for _, v := range found {
		t.Errorf("%s:%d: %s", v.file, v.line, v.text)
	}
	t.Fatalf("%d catalog texts break a copy rule; see docs/copy-tone.md and docs/copy-tone.en.md", len(found))
}
