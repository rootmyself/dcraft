package copyguard

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// The English rules in docs/copy-tone.en.md are mechanical except for tone, so
// the guard checks the shapes that come back when copy is edited quickly.
//
// Key class mapping. A catalog key names its class with a segment that starts
// with a marker, scanning left to right. An exact segment wins over a prefix, so
// `ui.tui.warning.nav_blocked` is a warning and `nav.section.inspect` is a nav
// heading. Putting the class at the front is how a key with two markers says
// which one it means.
//
//	segment prefix                            class                  ceiling
//	nav                                       nav section heading    12
//	badge                                     badge word             12
//	menu                                      menu label             18
//	hint                                      hint line              60
//	table, column                             table column header    14
//	summary                                   one-line summary       90
//	diagnostic, error, failure, warning,      diagnostic sentence   120
//	next_action
//	(no marker)                               one-line summary       90
//
// A diagnostic may end with a period; every other class may not. A key with no
// marker is a summary, not a diagnostic, so an unmarked long string fails
// instead of quietly becoming a sentence.
var copyClasses = []copyClass{
	{name: "nav section heading", markers: []string{"nav"}, ceiling: 12},
	{name: "badge word", markers: []string{"badge"}, ceiling: 12},
	{name: "menu label", markers: []string{"menu"}, ceiling: 18},
	{name: "hint line", markers: []string{"hint"}, ceiling: 60},
	{name: "table column header", markers: []string{"table", "column"}, ceiling: 14},
	{name: "one-line summary", markers: []string{"summary"}, ceiling: 90},
	{
		name:    "diagnostic sentence",
		markers: []string{"diagnostic", "error", "failure", "warning", "next_action"},
		ceiling: 120,
		period:  true,
	},
}

var defaultClass = copyClass{name: "one-line summary", ceiling: 90}

type copyClass struct {
	name    string
	markers []string
	ceiling int
	period  bool
	// perLine measures each line instead of the whole value. Help prose is
	// wrapped by the terminal, so a paragraph is judged one line at a time.
	perLine bool
}

// helpProse is a flag description or usage note. Unlike a label it may end with
// a period, and its ceiling applies per line because that is the unit a terminal
// wraps. The ceiling is generous: the matrix tops out at 200 columns and a line
// is allowed to fill most of it.
var helpProse = copyClass{name: "help prose", ceiling: 220, period: true, perLine: true}

// labelClass is a short label outside the menu: an approval kind or a wizard
// title. It is held to a noun phrase but not to the 18-column sidebar width.
var labelClass = copyClass{name: "label", ceiling: 30}

// classify picks the class named by the key shape. The trailing segment wins
// because a key that names its area (`menu`) and its shape (`summary`) is a
// summary: the ceiling and punctuation rule are about the shape.
func classify(key string) copyClass {
	segments := strings.Split(key, ".")
	switch segments[len(segments)-1] {
	case "label":
		// A menu row has the tight 18-character ceiling; an approval label or
		// a wizard title is a label too, but the menu width does not govern it.
		for _, segment := range segments {
			if segment == "menu" {
				return classNamed("menu label")
			}
		}
		return labelClass
	case "summary":
		return classNamed("one-line summary")
	case "usage", "note", "prompt":
		return helpProse
	}
	if strings.HasPrefix(segments[len(segments)-1], "help") {
		return helpProse
	}
	// An exact segment wins over a prefix, so `ui.tui.warning.nav_blocked` is a
	// warning and not a nav heading. The two passes keep `hint_below` a hint
	// without letting a word that merely starts with `nav` claim the class.
	for _, segment := range segments {
		for _, class := range copyClasses {
			for _, marker := range class.markers {
				if segment == marker {
					return class
				}
			}
		}
	}
	for _, segment := range segments {
		for _, class := range copyClasses {
			for _, marker := range class.markers {
				if strings.HasPrefix(segment, marker+"_") {
					return class
				}
			}
		}
	}
	return defaultClass
}

// concatenationFragments render immediately before a value with no separator,
// so their trailing space is the join rather than prose spacing. The rule still
// applies to the value they are joined with.
var concatenationFragments = map[string]bool{
	"domain.backup.diagnostic.selection_changed_after":     true,
	"domain.backup.diagnostic.selection_changed_before":    true,
	"domain.backup.diagnostic.wizard_image_prefix":         true,
	"domain.backup.inline.availablesources":                true,
	"domain.backup.inline.declaredprefix":                  true,
	"domain.backup.inline.folderprefix":                    true,
	"domain.backup.inline.imageprefix":                     true,
	"domain.backup.inline.mountprefix":                     true,
	"domain.backup.inline.presentfolderprefix":             true,
	"domain.backup.inline.presentimageprefix":              true,
	"domain.backup.inline.serviceprefix":                   true,
	"domain.backup.inline.sharedsome":                      true,
	"domain.backup.inline.volumeoptionprefix":              true,
	"domain.initconfig.inline.existingfilesprefix":         true,
	"domain.initconfig.inline.projectnamelabel":            true,
	"domain.initconfig.inline.requestedoutputprefix":       true,
	"domain.restore.inline.servicelistprefix":              true,
	"domain.rollback.inline.detailcompose":                 true,
	"domain.rollback.inline.detailenv":                     true,
	"domain.rollback.inline.detailenvmissing":              true,
	"domain.rollback.inline.detailfilemissing":             true,
	"domain.rollback.inline.detailnotfolder":               true,
	"domain.rollback.inline.ownerenvironment":              true,
	"domain.status.inline.connectionprefix":                true,
	"domain.update.inline.availableservices":               true,
	"domain.update.inline.ownerenvironment":                true,
	"domain.update.inline.runningprefix":                   true,
	"feature.environments.diagnostic.wizard_config_prefix": true,
	"feature.hooks.diagnostic.wizard_workdir_prefix":       true,
}

// classNamed returns a class from the table by name, so a trailing shape and a
// key prefix agree on the same ceiling.
func classNamed(name string) copyClass {
	for _, class := range copyClasses {
		if class.name == name {
			return class
		}
	}
	return defaultClass
}

// scanEnglishCatalogs applies every English rule to en.yaml.
func scanEnglishCatalogs(t *testing.T, root string) []violation {
	t.Helper()
	var out []violation
	for _, path := range catalogFiles(t, root) {
		if filepath.Base(path) != "en.yaml" {
			continue
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatalf("relative path for %s: %v", path, err)
		}
		rel = filepath.ToSlash(rel)
		for _, entry := range catalogTexts(t, path, rel) {
			out = append(out, checkEnglish(entry)...)
		}
	}
	return out
}

// checkEnglish returns one violation per broken rule, naming the rule so the
// fix is local.
func checkEnglish(entry catalogText) []violation {
	if catalogAllowed(entry.file, entry.text) {
		return nil
	}
	class := classify(entry.key)
	var out []violation
	add := func(rule string) {
		out = append(out, violation{
			file: entry.file,
			line: entry.line,
			text: entry.key + "." + entry.field + ": " + rule + ": " + strings.TrimSpace(entry.text),
		})
	}
	lines := []string{entry.text}
	// A value with a newline is a block of lines, not one sentence: each line is
	// the unit a terminal wraps. Leading indentation is layout, so it is ignored
	// when looking for accidental double spaces and when measuring the ceiling.
	if class.perLine || strings.Contains(entry.text, "\n") {
		lines = strings.Split(entry.text, "\n")
	}
	for _, line := range lines {
		content := strings.TrimLeft(line, " \t")
		switch {
		case strings.Contains(content, "!"):
			add("no exclamation mark")
		case strings.Contains(content, "  "):
			add("no double space")
		case strings.HasSuffix(line, " ") && !concatenationFragments[entry.key]:
			add("no trailing space")
		}
		if length := utf8.RuneCountInString(content); length > class.ceiling {
			add("over the " + strconv.Itoa(class.ceiling) + "-character " + class.name + " ceiling")
		}
	}
	if !class.period && strings.HasSuffix(entry.text, ".") {
		add("no trailing period on a " + class.name)
	}
	if !class.period && strings.HasSuffix(entry.text, "?") {
		add("no trailing question mark on a " + class.name)
	}
	return out
}

// allowance is one catalog text that may break a copy rule. Text is a substring
// match, so a quoted value stays allowlisted when the words around it change;
// Reason is required and explains why the text is data, not prose.
type allowance struct {
	text   string
	reason string
}

// catalogAllowlist names catalog text that may break a rule, keyed by the
// repository-relative catalog path. Both scanners consult it, so a Korean and
// an English exception are written in the same place.
var catalogAllowlist = map[string][]allowance{
	"internal/i18n/catalog/ko.yaml": {
		{
			text:   "# dcraft Git 호스트 스크립트",
			reason: "a generated script's header comments document the artifact like a README; copyguard has always skipped a script's # lines (tone_test.go), and moving the header into the catalog keeps that exemption",
		},
		{
			text:   "# dcraft S3 호스트 스크립트",
			reason: "a generated script's header comments document the artifact like a README; copyguard has always skipped a script's # lines (tone_test.go), and moving the header into the catalog keeps that exemption",
		},
	},
}

func catalogAllowed(rel, text string) bool {
	for _, entry := range catalogAllowlist[rel] {
		if strings.Contains(text, entry.text) {
			return true
		}
	}
	return false
}

// TestEveryCatalogAllowanceHasAReason makes the "carry a reason" rule
// mechanical: an exception without a reason cannot be reviewed.
func TestEveryCatalogAllowanceHasAReason(t *testing.T) {
	for file, entries := range catalogAllowlist {
		for _, entry := range entries {
			if strings.TrimSpace(entry.reason) == "" {
				t.Errorf("%s: allowance %q has no reason", file, entry.text)
			}
			if strings.TrimSpace(entry.text) == "" {
				t.Errorf("%s: allowance with an empty text", file)
			}
		}
	}
}

// writeCatalog writes one catalog file into a throwaway repository root, so a
// rule is tested without editing the real catalog.
func writeCatalog(t *testing.T, root, name, body string) {
	t.Helper()
	dir := filepath.Join(root, catalogDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}
