package copyguard

import (
	"strings"
	"testing"
)

// A CLI flag description and a usage note are prose, not a TUI label: they wrap
// in a terminal and the copy rule for a sentence is "sentence case, ends with a
// period" (docs/copy-tone.en.md rule 2). The guard therefore must have a class
// for them, or the first feature that moves its help text into the catalog is
// rejected for writing a correct sentence.
func TestEnglishHelpProseMayEndWithAPeriod(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", validKO)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: feature.backup.flag.output.usage
    en: Folder to save the backup in. A relative path resolves against the working folder.
  - id: feature.status.usage.note
    en: "Shows the stack state. Re-run after changing the configuration."
`)
	if violations := scanEnglishCatalogs(t, root); len(violations) != 0 {
		t.Fatalf("violations = %+v, want none", violations)
	}
}

// Help prose is measured per line, because a line is what a terminal wraps. A
// paragraph that wraps into short lines must not fail a label ceiling.
func TestEnglishHelpProseIsMeasuredPerLine(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", validKO)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: feature.logs.usage.note
    en: "First line of the guidance.\nSecond line of the guidance.\nThird line."
`)
	if violations := scanEnglishCatalogs(t, root); len(violations) != 0 {
		t.Fatalf("violations = %+v, want none", violations)
	}
}

// A trailing shape segment names the class, because a key that states its area
// (`menu`) and its shape (`summary`) is classified by the shape: the ceiling and
// the punctuation rule are about the shape.
func TestTrailingShapeSegmentNamesTheClass(t *testing.T) {
	cases := map[string]string{
		"feature.status.menu.run.label":   "menu label",
		"feature.status.menu.run.summary": "one-line summary",
		"feature.status.summary":          "one-line summary",
		"feature.backup.flag.image.usage": "help prose",
		"feature.backup.usage.note":       "help prose",
		"nav.section.inspect":             "nav section heading",
		"ui.visual.hint_below":            "hint line",
		"error.engine.unreachable":        "diagnostic sentence",
	}
	for key, want := range cases {
		if got := classify(key).name; got != want {
			t.Errorf("classify(%q) = %q, want %q", key, got, want)
		}
	}
}

// An exact segment beats a prefix. `nav_blocked` is a warning, not a nav
// heading, even though the word starts with `nav`.
func TestExactSegmentBeatsPrefix(t *testing.T) {
	if got := classify("ui.tui.warning.nav_blocked").name; got != "diagnostic sentence" {
		t.Errorf("classify(nav_blocked) = %q, want diagnostic sentence", got)
	}
	if got := classify("ui.visual.hint_below").name; got != "hint line" {
		t.Errorf("classify(hint_below) = %q, want hint line", got)
	}
}

// A multi-line plan body is a block of lines. The total is longer than the
// diagnostic ceiling, but each line is the unit a terminal wraps, so the
// paragraph must pass when no single line is over the ceiling.
func TestEnglishBlockIsMeasuredPerLine(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", validKO)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: feature.gitgen.diagnostic.plan_prereq_body
    en: "`+strings.Repeat("a", 100)+`\n`+strings.Repeat("b", 100)+`"
`)
	if violations := scanEnglishCatalogs(t, root); len(violations) != 0 {
		t.Fatalf("violations = %+v, want none", violations)
	}
}

// Each line of a block still has to fit the class ceiling.
func TestEnglishBlockLineStillHasACeiling(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", validKO)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: feature.gitgen.diagnostic.plan_prereq_body
    en: "short line\n`+strings.Repeat("b", 121)+`"
`)
	violations := scanEnglishCatalogs(t, root)
	if len(violations) != 1 || !strings.Contains(violations[0].text, "120-character diagnostic") {
		t.Fatalf("violations = %+v, want the diagnostic ceiling", violations)
	}
}

// A catalog value that concatenates directly with another value keeps its
// trailing space; the same text in a plain summary is still a copy error.
func TestConcatenationFragmentKeepsItsJoinSpace(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", validKO)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: domain.status.inline.connectionprefix
    en: "Connections: "
`)
	if violations := scanEnglishCatalogs(t, root); len(violations) != 0 {
		t.Fatalf("fragment violations = %+v, want none", violations)
	}
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: domain.status.inline.summary
    en: "Connections: "
`)
	violations := scanEnglishCatalogs(t, root)
	if len(violations) != 1 || !strings.Contains(violations[0].text, "trailing space") {
		t.Fatalf("violations = %+v, want a trailing space error", violations)
	}
}

// A menu label is still a label: the summary beside it being prose does not make
// the label long.
func TestMenuLabelCeilingStillApplies(t *testing.T) {
	root := t.TempDir()
	writeCatalog(t, root, "ko.yaml", validKO)
	writeCatalog(t, root, "en.yaml", `version: 1
messages:
  - id: feature.status.menu.run.label
    en: "`+strings.Repeat("a", 19)+`"
`)
	violations := scanEnglishCatalogs(t, root)
	if len(violations) == 0 || !strings.Contains(violations[0].text, "18-character menu label") {
		t.Fatalf("violations = %+v, want a menu label ceiling", violations)
	}
}
