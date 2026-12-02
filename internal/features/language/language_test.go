package language

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

type fakeService struct {
	report    core.Language
	setReport core.Language
	setErr    error
	got       string
	calls     int
}

func (f *fakeService) Report() core.Language { return f.report }

func (f *fakeService) SetLanguage(value string) (core.Language, error) {
	f.calls++
	f.got = value
	if f.setErr != nil {
		return core.Language{}, f.setErr
	}
	return f.setReport, nil
}

func catalog() *i18n.Catalog { return i18n.MustNew() }

func invocation(cat *i18n.Catalog, options map[string]string) core.Invocation {
	return core.Invocation{Options: options, Catalog: cat}
}

func diagnostics(t *testing.T, err error) []core.Diagnostic {
	t.Helper()
	var ce *core.Error
	if !errors.As(err, &ce) {
		t.Fatalf("error = %v, want a core failure", err)
	}
	return ce.Diagnostics
}

// The feature is the first Targetless command: no project, no services, no
// hooks, no history, no approval, no wizard (docs/i18n.md §8.2, §6.1).
func TestDescriptorIsTargetless(t *testing.T) {
	d := New(&fakeService{}).Descriptor()
	if !d.Targetless {
		t.Fatal("language is not targetless")
	}
	if d.Section != core.SectionConfig {
		t.Fatalf("section = %q, want config", d.Section)
	}
	if d.ReadOnly {
		t.Fatal("language claims to be read-only although --set writes")
	}
	if d.Approval != core.ApprovalNone || d.RecordsHistory || d.SupportsServices ||
		d.Hooks != core.HookNone || d.Wizard || d.Primary || len(d.Requires) != 0 {
		t.Fatalf("descriptor declares a capability a targetless feature cannot have: %+v", d)
	}
	if len(d.Flags) != 1 || d.Flags[0].Name != "set" {
		t.Fatalf("flags = %+v, want only --set", d.Flags)
	}
}

func TestRunWithoutSetReports(t *testing.T) {
	service := &fakeService{report: core.Language{Effective: "ko", Source: "config", Stored: "ko"}}
	feature := New(service)
	cat := catalog()

	payload, err := feature.Run(context.Background(), invocation(cat, map[string]string{}))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if service.calls != 0 {
		t.Fatal("a read called SetLanguage")
	}
	got, ok := payload.(Payload)
	if !ok || got.Language != service.report {
		t.Fatalf("payload = %+v", payload)
	}
	if feature.catalog != cat {
		t.Fatal("the feature did not capture the invocation catalog")
	}
}

func TestRunWithSetStoresThroughTheService(t *testing.T) {
	service := &fakeService{setReport: core.Language{Effective: "en", Source: "config", Stored: "en"}}
	feature := New(service)

	payload, err := feature.Run(context.Background(), invocation(catalog(), map[string]string{"set": "en_US"}))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if service.got != "en_US" {
		t.Fatalf("SetLanguage received %q, want the raw value", service.got)
	}
	if got := payload.(Payload).Language.Stored; got != "en" {
		t.Fatalf("payload stored = %q", got)
	}
}

// A refused value is a decision the caller can change, so it is invalid_option
// (exit 2); a failed write is an environment failure (exit 1).
func TestSetFailureMapsToTheRightExitCode(t *testing.T) {
	cases := []struct {
		name string
		err  error
		cat  core.Category
		want string
	}{
		{"invalid value", core.ErrLanguageInvalid, core.CategoryInvalidOption, "auto, ko, en"},
		{"english not ready", core.ErrLanguageNotReady, core.CategoryInvalidOption, "준비 중"},
		{"store unavailable", core.ErrLanguageUnavailable, core.CategoryInternal, "준비되지 않았음"},
		{"write failed", errors.New("disk full"), core.CategoryStateFailed, "저장 실패"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			feature := New(&fakeService{setErr: tc.err})
			_, err := feature.Run(context.Background(), invocation(catalog(), map[string]string{"set": "en"}))
			diags := diagnostics(t, err)
			if len(diags) != 1 {
				t.Fatalf("diagnostics = %+v, want one", diags)
			}
			if diags[0].Category != tc.cat {
				t.Fatalf("category = %q, want %q", diags[0].Category, tc.cat)
			}
			if !contains(diags[0].Message, tc.want) {
				t.Fatalf("message = %q, want it to contain %q", diags[0].Message, tc.want)
			}
			if len(diags[0].NextActions) == 0 {
				t.Fatal("a failure without a next action hides the fix")
			}
		})
	}
}

func contains(text, want string) bool {
	return len(want) == 0 || (len(text) >= len(want) && indexOf(text, want) >= 0)
}

func indexOf(text, want string) int {
	for i := 0; i+len(want) <= len(text); i++ {
		if text[i:i+len(want)] == want {
			return i
		}
	}
	return -1
}

// A missing service is a wiring error, never a panic.
func TestRunWithoutAServiceFailsLoudly(t *testing.T) {
	_, err := New(nil).Run(context.Background(), invocation(catalog(), nil))
	diags := diagnostics(t, err)
	if diags[0].Category != core.CategoryInternal {
		t.Fatalf("category = %q", diags[0].Category)
	}
}

func TestPresentRendersTheReport(t *testing.T) {
	feature := New(&fakeService{report: core.Language{
		Effective: "ko", Source: "flag", Stored: "en", ConfigPath: "/state/config.yaml",
	}})
	cat := catalog()
	if _, err := feature.Run(context.Background(), invocation(cat, nil)); err != nil {
		t.Fatalf("Run: %v", err)
	}
	out := feature.Present(core.Result{Data: Payload{Language: feature.service.(*fakeService).report}}, 0)
	for _, want := range []string{"언어 설정", "적용: ko (flag)", "저장: en", "/state/config.yaml"} {
		if !contains(out, want) {
			t.Fatalf("report missing %q:\n%s", want, out)
		}
	}
}

func TestPresentNamesAnUnstoredValue(t *testing.T) {
	feature := New(&fakeService{})
	cat := catalog()
	payload := Payload{Language: core.Language{Effective: "ko", Source: "default"}}
	if _, err := feature.Run(context.Background(), invocation(cat, nil)); err != nil {
		t.Fatalf("Run: %v", err)
	}
	out := feature.Present(core.Result{Data: payload}, 0)
	if !contains(out, "저장: 없음") {
		t.Fatalf("report does not name the absent stored value:\n%s", out)
	}
}

// The machine payload carries the documented four fields.
func TestPayloadJSONShape(t *testing.T) {
	data, err := json.Marshal(Payload{Language: core.Language{
		Effective: "en", Source: "config", Stored: "en", ConfigPath: "/state/config.yaml",
	}})
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	var language map[string]json.RawMessage
	if err := json.Unmarshal(raw["language"], &language); err != nil {
		t.Fatal(err)
	}
	if len(language) != 4 || string(language["effective"]) != `"en"` ||
		string(language["source"]) != `"config"` || string(language["stored"]) != `"en"` ||
		string(language["config_path"]) != `"/state/config.yaml"` {
		t.Fatalf("payload = %v", language)
	}
}
