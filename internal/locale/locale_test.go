package locale

import (
	"errors"
	"testing"

	"github.com/rootmyself/dcraft/internal/i18n"
)

// Each precedence step is proven on its own, so a step that stops being
// consulted fails here instead of only in a full process test. The order is
// --lang > DCRAFT_LANG > config.yaml > system locale > default
// (docs/i18n.md §5.1).
func TestResolvePrecedence(t *testing.T) {
	cases := []struct {
		name     string
		in       Inputs
		ready    bool
		want     i18n.Locale
		wantSrc  i18n.Source
		warnings int
	}{
		{
			name:    "flag beats every other source",
			in:      Inputs{Flag: i18n.LocaleKO, Env: "en", Stored: "en", System: "en_US.UTF-8"},
			ready:   true,
			want:    i18n.LocaleKO,
			wantSrc: i18n.SourceFlag,
		},
		{
			name:    "env beats config and system",
			in:      Inputs{Env: "en", Stored: "ko", System: "ko_KR.UTF-8"},
			ready:   true,
			want:    i18n.LocaleEN,
			wantSrc: i18n.SourceEnv,
		},
		{
			name:    "config beats system",
			in:      Inputs{Stored: "ko", System: "en_US.UTF-8"},
			ready:   true,
			want:    i18n.LocaleKO,
			wantSrc: i18n.SourceConfig,
		},
		{
			name:    "system locale applies when nothing else is set",
			in:      Inputs{System: "en_US.UTF-8"},
			ready:   true,
			want:    i18n.LocaleEN,
			wantSrc: i18n.SourceLocale,
		},
		{
			name:    "an empty system locale falls to the Korean default",
			in:      Inputs{},
			ready:   true,
			want:    i18n.LocaleKO,
			wantSrc: i18n.SourceDefault,
		},
		{
			name:    "an unsupported system language is Korean before English ships",
			in:      Inputs{System: "ja_JP.UTF-8"},
			want:    i18n.LocaleKO,
			wantSrc: i18n.SourceLocale,
		},
		{
			name:    "flag auto ignores the stored value",
			in:      Inputs{Flag: i18n.LocaleAuto, Stored: "en", System: "ko_KR.UTF-8"},
			ready:   true,
			want:    i18n.LocaleKO,
			wantSrc: i18n.SourceLocale,
		},
		{
			name:    "env auto ignores the stored value",
			in:      Inputs{Env: "auto", Stored: "en", System: "ko_KR.UTF-8"},
			ready:   true,
			want:    i18n.LocaleKO,
			wantSrc: i18n.SourceLocale,
		},
		{
			name:    "stored auto follows the system locale",
			in:      Inputs{Stored: "auto", System: "en_US.UTF-8"},
			ready:   true,
			want:    i18n.LocaleEN,
			wantSrc: i18n.SourceLocale,
		},
		{
			name:     "an invalid env value warns and config still wins",
			in:       Inputs{Env: "fr", Stored: "ko", System: "en_US.UTF-8"},
			ready:    true,
			want:     i18n.LocaleKO,
			wantSrc:  i18n.SourceConfig,
			warnings: 1,
		},
		{
			name:     "env en warns while English is not ready",
			in:       Inputs{Env: "en", System: "en_US.UTF-8"},
			want:     i18n.LocaleKO,
			wantSrc:  i18n.SourceLocale,
			warnings: 1,
		},
		{
			name:     "stored en warns and falls through while English is not ready",
			in:       Inputs{Stored: "en", System: "en_US.UTF-8"},
			want:     i18n.LocaleKO,
			wantSrc:  i18n.SourceLocale,
			warnings: 1,
		},
		{
			name:     "an invalid stored value warns and the system locale applies",
			in:       Inputs{Stored: "fr", System: "ko_KR.UTF-8"},
			ready:    true,
			want:     i18n.LocaleKO,
			wantSrc:  i18n.SourceLocale,
			warnings: 1,
		},
		{
			name:    "the stored value is reported even when the flag wins",
			in:      Inputs{Flag: i18n.LocaleKO, Stored: "en"},
			ready:   true,
			want:    i18n.LocaleKO,
			wantSrc: i18n.SourceFlag,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Resolve(tc.in, tc.ready)
			if got.Locale != tc.want {
				t.Fatalf("locale = %q, want %q", got.Locale, tc.want)
			}
			if got.Source != tc.wantSrc {
				t.Fatalf("source = %q, want %q", got.Source, tc.wantSrc)
			}
			if len(got.Warnings) != tc.warnings {
				t.Fatalf("warnings = %d (%v), want %d", len(got.Warnings), got.Warnings, tc.warnings)
			}
			if want := trimSpace(tc.in.Stored); got.Stored != want {
				t.Fatalf("stored = %q, want %q", got.Stored, want)
			}
		})
	}
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}

// A request value accepts the two documented spellings plus a full locale,
// because the same value is also a shell's LANG.
func TestParseRequestAcceptsLocaleForms(t *testing.T) {
	cases := map[string]i18n.Locale{
		"auto":        i18n.LocaleAuto,
		"ko":          i18n.LocaleKO,
		"en":          i18n.LocaleEN,
		"ko-KR":       i18n.LocaleKO,
		"en_US":       i18n.LocaleEN,
		"EN_us.UTF-8": i18n.LocaleEN,
		"ko_KR.UTF-8": i18n.LocaleKO,
		"  en  ":      i18n.LocaleEN,
	}
	for value, want := range cases {
		got, ok := ParseRequest(value)
		if !ok {
			t.Fatalf("ParseRequest(%q) rejected a supported value", value)
		}
		if got != want {
			t.Fatalf("ParseRequest(%q) = %q, want %q", value, got, want)
		}
	}
}

func TestParseRequestRejectsUnknownValues(t *testing.T) {
	for _, value := range []string{"", "   ", "fr", "japanese", "auto-KR", "auto_US"} {
		if got, ok := ParseRequest(value); ok {
			t.Fatalf("ParseRequest(%q) = %q, want rejection", value, got)
		}
	}
}

// The flag gate is separate from the resolver so the process entry can refuse
// en with exit 2 before any work happens.
func TestParseFlagAppliesTheEnglishGate(t *testing.T) {
	if _, err := ParseFlag("en", false); !errors.Is(err, ErrNotReady) {
		t.Fatalf("ParseFlag(en, false) error = %v, want ErrNotReady", err)
	}
	if got, err := ParseFlag("en", true); err != nil || got != i18n.LocaleEN {
		t.Fatalf("ParseFlag(en, true) = %q, %v", got, err)
	}
	if got, err := ParseFlag("ko-KR", false); err != nil || got != i18n.LocaleKO {
		t.Fatalf("ParseFlag(ko-KR, false) = %q, %v", got, err)
	}
	if got, err := ParseFlag("auto", false); err != nil || got != i18n.LocaleAuto {
		t.Fatalf("ParseFlag(auto, false) = %q, %v", got, err)
	}
	if _, err := ParseFlag("fr", true); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("ParseFlag(fr, true) error = %v, want ErrInvalidValue", err)
	}
}

func TestSystemLocaleUsesTheDocumentedPrecedence(t *testing.T) {
	getenv := func(values map[string]string) func(string) string {
		return func(key string) string { return values[key] }
	}
	cases := []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"LANG": "ko_KR.UTF-8"}, "ko_KR.UTF-8"},
		{map[string]string{"LANG": "ko_KR.UTF-8", "LC_CTYPE": "en_US.UTF-8"}, "en_US.UTF-8"},
		{map[string]string{"LANG": "ko_KR.UTF-8", "LC_CTYPE": "en_US.UTF-8", "LC_ALL": "ja_JP"}, "ja_JP"},
		{map[string]string{"LC_ALL": "  "}, ""},
		{nil, ""},
	}
	for _, tc := range cases {
		if got := SystemLocale(getenv(tc.env)); got != tc.want {
			t.Fatalf("SystemLocale(%v) = %q, want %q", tc.env, got, tc.want)
		}
	}
	if got := SystemLocale(nil); got != "" {
		t.Fatalf("SystemLocale(nil) = %q, want empty", got)
	}
}

func TestPrimarySubtag(t *testing.T) {
	cases := map[string]string{
		"ko_KR.UTF-8": "ko",
		"en-US":       "en",
		"C.UTF-8":     "c",
		"POSIX":       "posix",
		"":            "",
		"  EN  ":      "en",
	}
	for value, want := range cases {
		if got := PrimarySubtag(value); got != want {
			t.Fatalf("PrimarySubtag(%q) = %q, want %q", value, got, want)
		}
	}
}
