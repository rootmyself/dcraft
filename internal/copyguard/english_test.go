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
// with a marker, scanning left to right, so `ui.visual.hint_below` is a hint and
// `nav.section.inspect` is a nav heading. Putting the class at the front is how
// a key with two markers says which one it means.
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
}

// classify picks the class named by the key prefix.
func classify(key string) copyClass {
	for _, segment := range strings.Split(key, ".") {
		for _, class := range copyClasses {
			for _, marker := range class.markers {
				if segment == marker || strings.HasPrefix(segment, marker+"_") {
					return class
				}
			}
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
	switch {
	case strings.Contains(entry.text, "!"):
		add("no exclamation mark")
	case strings.Contains(entry.text, "  "):
		add("no double space")
	case strings.HasSuffix(entry.text, " ") || strings.HasSuffix(entry.text, "\t"):
		add("no trailing space")
	}
	if !class.period && strings.HasSuffix(entry.text, ".") {
		add("no trailing period on a " + class.name)
	}
	if !class.period && strings.HasSuffix(entry.text, "?") {
		add("no trailing question mark on a " + class.name)
	}
	if length := utf8.RuneCountInString(entry.text); length > class.ceiling {
		add("over the " + strconv.Itoa(class.ceiling) + "-character " + class.name + " ceiling")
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
var catalogAllowlist = map[string][]allowance{}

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
