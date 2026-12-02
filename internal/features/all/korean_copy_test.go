package all

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/deps"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// The Korean registration copy was captured from the build before the descriptor
// fields became message IDs. This test is the proof that the migration moved
// strings without rewriting them: the assembled Korean text must still be
// byte-identical, including `·`, `…`, spacing and `%` verbs
// (docs/i18n.md §12, integration decision D6).
//
// It is also the startup-completeness check for the real registry: every key the
// eighteen features name must resolve, or Register/Validate would already have
// panicked. A failure here names the feature and the field, so a bad key is
// local.
func TestKoreanRegistrationCopyIsByteIdentical(t *testing.T) {
	cat := catalog(t)
	got := registrationCopy(t, cat)
	wantPath := filepath.Join("testdata", "korean-copy.txt")
	want, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatalf("read %s: %v", wantPath, err)
	}
	if string(want) != got {
		for i, line := range diffLines(strings.Split(string(want), "\n"), strings.Split(got, "\n")) {
			if i >= 20 {
				break
			}
			t.Errorf("%s", line)
		}
		t.Fatalf("Korean registration copy changed; the migration must move text, not rewrite it")
	}
}

// registrationCopy renders the assembled Korean registration text in the same
// order and shape the baseline capture used.
func registrationCopy(t *testing.T, cat *i18n.Catalog) string {
	t.Helper()
	reg := core.NewRegistry()
	Register(reg, &deps.Deps{Getenv: func(string) string { return "" }})
	var b strings.Builder
	add := func(format string, args ...any) {
		fmt.Fprintf(&b, format, args...)
		b.WriteByte('\n')
	}
	for _, f := range reg.All() {
		d := f.Descriptor()
		add("## %s", d.Name)
		add("title=%s", strconv.Quote(d.Title.String(cat)))
		add("summary=%s", strconv.Quote(d.Summary.String(cat)))
		add("usage=%s", strconv.Quote(d.Usage.String(cat)))
		for _, fl := range d.Flags {
			add("flag.%s=%s", fl.Name, strconv.Quote(fl.Usage.String(cat)))
		}
		if len(d.Menu) == 0 {
			add("menu=implicit")
			continue
		}
		for _, entry := range d.Menu {
			add("menu.%s.label=%s", entry.Kind, strconv.Quote(entry.Label.String(cat)))
			add("menu.%s.summary=%s", entry.Kind, strconv.Quote(entry.Summary.String(cat)))
		}
	}
	return b.String()
}

// diffLines pairs the two outputs so one run shows every moved line.
func diffLines(want, got []string) []string {
	var out []string
	for i := 0; i < len(want) || i < len(got); i++ {
		var w, g string
		if i < len(want) {
			w = want[i]
		}
		if i < len(got) {
			g = got[i]
		}
		if w != g {
			out = append(out, fmt.Sprintf("line %d:\n  want %s\n  got  %s", i+1, w, g))
		}
	}
	return out
}

// catalog loads the embedded catalog in Korean.
func catalog(t *testing.T) *i18n.Catalog {
	t.Helper()
	cat, err := i18n.New()
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return cat
}
