package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// TestNoKoreanLiteralsInProductionGo is the mechanical end of the migration
// (docs/i18n.md §9.2). Every user-facing Korean string must come from the
// catalog, so a production Go file under internal/ or cmd/ may not contain a
// Hangul string literal. Comments are Korean on purpose and are not literals;
// tests and testdata are out of scope because fixtures quote the expected copy.
//
// An exception is a literal that is another tool's output or an exact command,
// never prose. It is listed with the reason it cannot move, so a reviewer can
// judge it.
func TestNoKoreanLiteralsInProductionGo(t *testing.T) {
	root := moduleRoot(t)
	for _, dir := range []string{"internal", "cmd"} {
		walkProductionGo(t, filepath.Join(root, dir), func(rel, path string) {
			if allowedPackage(rel) {
				return
			}
			checkFile(t, rel, path)
		})
	}
}

// allowedPackage names packages another ticket still owns. The list shrinks as
// the migration progresses and disappears with ticket 6; a package listed here
// is invisible to this gate on purpose.
var allowedPackages = []string{
	// Ticket 5's remaining surfaces, removed phase by phase as they migrate.
	"internal/ui/cli/",
	"internal/ui/tui/",
	"cmd/dcraft/",
	// Ticket 6: the feature and domain packages.
	"internal/features/",
	"internal/generators/",
	"internal/initconfig/",
	"internal/lifecycle/",
	"internal/compose/",
	"internal/target/",
	"internal/update/",
	"internal/backup/",
	"internal/restore/",
	"internal/rollback/",
	"internal/environments/",
	"internal/hooks/",
	"internal/secretref/",
	"internal/composeinstall/",
	"internal/selector/",
	"internal/artifacts/",
	"internal/identity/",
	"internal/readiness/",
}

func allowedPackage(rel string) bool {
	rel = filepath.ToSlash(rel)
	for _, prefix := range allowedPackages {
		if strings.HasPrefix(rel, prefix) {
			return true
		}
	}
	return false
}

// allowedLiterals excuses one literal by exact text. The reason is mandatory:
// the test below rejects an entry without one, so the list stays reviewable.
var allowedLiterals = map[string]string{}

func allowedLiteral(rel, text string) bool {
	_, ok := allowedLiterals[filepath.ToSlash(rel)+"\x00"+text]
	return ok
}

func TestEveryKoreanLiteralAllowanceHasAReason(t *testing.T) {
	for key, reason := range allowedLiterals {
		file, text, ok := strings.Cut(key, "\x00")
		if !ok || strings.TrimSpace(file) == "" || strings.TrimSpace(text) == "" {
			t.Errorf("allowance %q does not name a file and a literal", key)
		}
		if strings.TrimSpace(reason) == "" {
			t.Errorf("allowance %q has no reason", key)
		}
	}
}

// checkFile parses one file and fails on every Hangul string literal and on a
// Korean i18n.Raw value, which would otherwise hide prose in a "data" wrapper.
func checkFile(t *testing.T, rel, path string) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.BasicLit:
			if n.Kind != token.STRING {
				return true
			}
			text, err := strconv.Unquote(n.Value)
			if err != nil || !containsHangul(text) {
				return true
			}
			if allowedLiteral(rel, text) {
				return true
			}
			t.Errorf("%s:%d Korean string literal; move it to the catalog:\n\t%s",
				rel, fset.Position(n.Pos()).Line, strings.TrimSpace(text))
		case *ast.CallExpr:
			if !isRawCall(n) {
				return true
			}
			for _, arg := range n.Args {
				lit, ok := arg.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				text, err := strconv.Unquote(lit.Value)
				if err == nil && containsHangul(text) {
					t.Errorf("%s:%d i18n.Raw carries Korean; Raw is for data, not prose:\n\t%s",
						rel, fset.Position(lit.Pos()).Line, strings.TrimSpace(text))
				}
			}
		}
		return true
	})
}

// isRawCall reports an i18n.Raw(...) call. A locally defined Raw would be a
// different function, but the package name is the only stable marker and this
// repository has exactly one Raw helper.
func isRawCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Raw"
}

func containsHangul(s string) bool {
	for _, r := range s {
		if r >= 0xAC00 && r <= 0xD7A3 {
			return true
		}
	}
	return false
}

// walkProductionGo visits every non-test Go file, skipping testdata: a fixture
// may quote Korean copy on purpose.
func walkProductionGo(t *testing.T, base string, visit func(rel, path string)) {
	t.Helper()
	err := filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(moduleRoot(t), path)
		if err != nil {
			return err
		}
		visit(filepath.ToSlash(rel), path)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", base, err)
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate gate source")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}
