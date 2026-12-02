package s3

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/generators"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// The generated S3 scripts record the locale at generation time and render
// their say/die copy in it (docs/i18n.md §6.5). Both variants are covered
// because each carries its own header.
func TestScriptCopyFollowsTheGenerationLocale(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []Mode{ModeSync, ModeTar} {
		layout, err := generators.ResolveLayout(project, "checkout", "scripts/hook.sh", nil)
		if err != nil {
			t.Fatal(err)
		}
		source := "s3://example-bucket/prefix"
		if mode == ModeTar {
			source = "s3://example-bucket/artifact.tar.gz"
		}
		in := Input{Layout: layout, Source: source, Mode: mode}

		in.Catalog = i18n.NewIn(i18n.LocaleKO)
		korean, err := Build(in)
		if err != nil {
			t.Fatal(err)
		}
		in.Catalog = i18n.NewIn(i18n.LocaleEN)
		english, err := Build(in)
		if err != nil {
			t.Fatal(err)
		}
		ko, en := string(korean.Content), string(english.Content)
		if !strings.Contains(ko, "# dcraft locale: ko\n") || !strings.Contains(ko, `printf '오류: `) {
			t.Fatalf("%s Korean script lost the locale header or the error prefix", mode)
		}
		if !strings.Contains(en, "# dcraft locale: en\n") || !strings.Contains(en, `printf 'Error: `) {
			t.Fatalf("%s English script lost the locale header or the error prefix", mode)
		}
		if strings.Contains(en, "S3 원본 주소 입력.") {
			t.Fatalf("%s English script kept a Korean say/die sentence", mode)
		}
		if !strings.Contains(en, "SRC is empty. Check SRC in this file.") {
			t.Fatalf("%s English script lost the translated say/die sentence", mode)
		}
	}
}
