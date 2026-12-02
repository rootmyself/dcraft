package core_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Every result carries the language it ran in, so a finished result keeps its
// own language when the reader switches later (docs/i18n.md §6.3).
func TestResultCarriesTheRunLocale(t *testing.T) {
	feature := &testFeature{desc: readOnlyDescriptor("status")}
	h := newHarness(t, feature)
	cat, err := i18n.New()
	if err != nil {
		t.Fatal(err)
	}
	cat.SetLocale(i18n.LocaleEN)
	h.engine.Catalog = cat

	res := h.run(t, core.Request{Feature: "status"})
	if res.Locale != "en" {
		t.Fatalf("locale = %q, want en", res.Locale)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw["locale"]) != `"en"` {
		t.Fatalf("locale JSON = %s", raw["locale"])
	}
	if string(raw["schema_version"]) != "1" {
		t.Fatalf("schema version moved: %s", raw["schema_version"])
	}
}

func TestPlanReportCarriesThePreviewLocale(t *testing.T) {
	feature := &planningFeature{testFeature: &testFeature{desc: readOnlyDescriptor("status")}, plan: func(ctx context.Context, in core.Invocation) (core.Plan, error) {
		return core.Plan{Text: i18n.Msg("feature.status.title")}, nil
	}}
	h := newHarness(t, feature)
	cat, err := i18n.New()
	if err != nil {
		t.Fatal(err)
	}
	cat.SetLocale(i18n.LocaleEN)
	h.engine.Catalog = cat

	report := h.engine.Plan(context.Background(), core.Request{Feature: "status"}, nil)
	if report.Locale != "en" {
		t.Fatalf("plan locale = %q, want en", report.Locale)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw["locale"]) != `"en"` {
		t.Fatalf("locale JSON = %s", raw["locale"])
	}
}

// The fingerprint binds the resolved inputs, not the language: an approval
// collected in Korean stays valid in English.
func TestPlanFingerprintDoesNotIncludeTheLocale(t *testing.T) {
	feature := &planningFeature{testFeature: &testFeature{desc: readOnlyDescriptor("status")}, plan: func(ctx context.Context, in core.Invocation) (core.Plan, error) {
		return core.Plan{Text: i18n.Msg("feature.status.title")}, nil
	}}
	h := newHarness(t, feature)
	first := h.engine.Plan(context.Background(), core.Request{Feature: "status"}, nil)

	cat, err := i18n.New()
	if err != nil {
		t.Fatal(err)
	}
	cat.SetLocale(i18n.LocaleEN)
	h.engine.Catalog = cat
	second := h.engine.Plan(context.Background(), core.Request{Feature: "status"}, nil)

	if first.Fingerprint == "" || first.Fingerprint != second.Fingerprint {
		t.Fatalf("fingerprint changed with the language: %q → %q", first.Fingerprint, second.Fingerprint)
	}
}
