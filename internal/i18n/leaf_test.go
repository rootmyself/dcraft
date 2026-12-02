package i18n_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// internal/i18n is a leaf: core depends on it so it must not depend on core, or
// on anything else under internal/. An import would be invisible at run time,
// which is why this is a source assertion rather than a behavior test. The
// architecture contract is docs/i18n.md §4.1.
func TestPackageImportsNothingUnderInternal(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package dir: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		if strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(".", entry.Name())
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}
			if strings.HasPrefix(importPath, "github.com/rootmyself/dcraft/internal/") &&
				importPath != "github.com/rootmyself/dcraft/internal/i18n" {
				t.Errorf("%s imports %s; internal/i18n must stay a leaf", entry.Name(), importPath)
			}
		}
	}
}
