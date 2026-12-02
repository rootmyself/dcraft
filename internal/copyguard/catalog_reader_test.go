package copyguard

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// catalogDir is the one directory the review contract names. A catalog that
// moves elsewhere is invisible to this guard on purpose: the path is the
// contract, and a silent second location would be worse than a visible move.
const catalogDir = "internal/i18n/catalog"

// catalogText is one text value from a language catalog: the message it belongs
// to, the field that holds it (`ko`, `en`, `one`, `other`) and its source line.
type catalogText struct {
	file  string
	line  int
	key   string
	field string
	text  string
}

// catalogFiles lists every YAML catalog under root. A missing directory is a
// failure, not an empty scan: the catalog path is the contract, so a move must
// break the guard instead of silently stopping the check.
func catalogFiles(t *testing.T, root string) []string {
	t.Helper()
	base := filepath.Join(root, catalogDir)
	var files []string
	err := filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", base, err)
	}
	return files
}

// catalogTexts reads every message text of one catalog file. It walks the YAML
// nodes instead of decoding into structs so a new text field, or a new language
// file, is scanned without editing this reader: every scalar in a message except
// `id` is prose.
func catalogTexts(t *testing.T, path, rel string) []catalogText {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	if len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	var out []catalogText
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != "messages" {
			continue
		}
		for _, message := range root.Content[i+1].Content {
			if message.Kind != yaml.MappingNode {
				continue
			}
			id := mappingScalar(message, "id")
			for j := 0; j+1 < len(message.Content); j += 2 {
				field := message.Content[j].Value
				value := message.Content[j+1]
				if field == "id" || value.Kind != yaml.ScalarNode {
					continue
				}
				out = append(out, catalogText{
					file: rel, line: value.Line, key: id, field: field, text: value.Value,
				})
			}
		}
	}
	return out
}

func mappingScalar(node *yaml.Node, key string) string {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key && node.Content[i+1].Kind == yaml.ScalarNode {
			return node.Content[i+1].Value
		}
	}
	return ""
}

// scanKoreanCatalogs applies one Korean copy rule to every catalog that is not
// the English one. A future third catalog is scanned, because it is Korean-shaped
// until it is explicitly excluded.
func scanKoreanCatalogs(t *testing.T, root string, rule *regexp.Regexp) []violation {
	t.Helper()
	var out []violation
	for _, path := range catalogFiles(t, root) {
		if filepath.Base(path) == "en.yaml" {
			continue
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatalf("relative path for %s: %v", path, err)
		}
		out = append(out, scanCatalogTexts(catalogTexts(t, path, filepath.ToSlash(rel)), rule)...)
	}
	return out
}

// scanCatalogTexts matches a rule line by line, the way the Go scanner treats a
// multi-line literal. A catalog text is a fragment, so each line stands alone.
func scanCatalogTexts(texts []catalogText, rule *regexp.Regexp) []violation {
	var out []violation
	for _, entry := range texts {
		if catalogAllowed(entry.file, entry.text) {
			continue
		}
		for i, line := range strings.Split(entry.text, "\n") {
			if rule.MatchString(line) {
				out = append(out, violation{
					file: entry.file, line: entry.line + i, text: describeCatalogText(entry),
				})
			}
		}
	}
	return out
}

// describeCatalogText names the message and field so a fix is local even when a
// catalog line is long.
func describeCatalogText(entry catalogText) string {
	return entry.key + "." + entry.field + ": " + strings.TrimSpace(entry.text)
}
