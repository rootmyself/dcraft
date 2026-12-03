package upgrade_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	feature "github.com/rootmyself/dcraft/internal/features/upgrade"
	"github.com/rootmyself/dcraft/internal/i18n"
	behavior "github.com/rootmyself/dcraft/internal/upgrade"
)

type fakeDownloader struct {
	metadata  []byte
	getCalls  int
	downloads int
}

func (f *fakeDownloader) Get(ctx context.Context, url string) ([]byte, error) {
	f.getCalls++
	return f.metadata, nil
}

func (f *fakeDownloader) Download(ctx context.Context, url, dest string) error {
	f.downloads++
	return os.WriteFile(dest, []byte("unused"), 0o600)
}

func newFeature(t *testing.T, downloader *fakeDownloader, current, executable string) *feature.Feature {
	t.Helper()
	return feature.New(behavior.New(behavior.Config{
		Downloader:     downloader,
		Installer:      nil,
		Runner:         nil,
		ReleaseBaseURL: "https://releases.example/dcraft",
		GOOS:           "darwin",
		GOARCH:         "arm64",
		CurrentVersion: current,
		Executable:     func() (string, error) { return executable, nil },
	}))
}

func checksumAsset(tag string) []byte {
	return []byte("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef  dcraft_" + tag + "_darwin_arm64\n")
}

func engineFor(t *testing.T, f *feature.Feature) *core.Engine {
	t.Helper()
	registry := core.NewRegistry()
	if err := registry.Register(f); err != nil {
		t.Fatalf("register: %v", err)
	}
	engine := core.NewEngine(registry, nil, nil, nil, nil)
	engine.NewOperationID = func() string { return "op_upgrade" }
	return engine
}

func TestDescriptorIsATargetlessConfigFeature(t *testing.T) {
	d := newFeature(t, &fakeDownloader{}, "v1.0.0", "/tmp/dcraft").Descriptor()
	if d.Name != "upgrade" {
		t.Fatalf("name = %q", d.Name)
	}
	if !d.Targetless {
		t.Fatal("upgrade is not targetless")
	}
	if d.Section != core.SectionConfig {
		t.Fatalf("section = %q, want config", d.Section)
	}
	if d.Approval != core.ApprovalNone {
		t.Fatalf("static approval = %q, want none (conditional approval owns it)", d.Approval)
	}
	if d.ReadOnly || d.RecordsHistory || d.SupportsServices || d.Hooks != core.HookNone ||
		d.Wizard || d.Primary || len(d.Requires) != 0 {
		t.Fatalf("descriptor declares an incompatible capability: %+v", d)
	}
	flags := map[string]bool{}
	for _, fl := range d.Flags {
		flags[fl.Name] = true
	}
	if len(d.Flags) != 2 || !flags["check"] || !flags["to"] {
		t.Fatalf("flags = %+v, want --check and --to", d.Flags)
	}
	if len(d.Menu) != 1 || d.Menu[0].Order != 5 || d.Menu[0].Label.String(i18n.MustNew()) != "도구 갱신" {
		t.Fatalf("menu = %+v, want one order-5 도구 갱신 entry", d.Menu)
	}
}

// --check is the one read-only path: it runs without approval and changes
// nothing. Every other run needs the dedicated tool_upgrade approval.
func TestCheckNeedsNoApprovalAndNormalRunNeedsToolUpgrade(t *testing.T) {
	f := newFeature(t, &fakeDownloader{}, "v1.0.0", "/tmp/dcraft")
	check, err := f.RequiredApproval(context.Background(), core.Invocation{Options: map[string]string{"check": "true"}})
	if err != nil || check != core.ApprovalNone {
		t.Fatalf("--check approval = %q, %v; want none", check, err)
	}
	// BoolOption also accepts "1"; the approval gate must agree with the
	// behavior's check resolution.
	checkOne, err := f.RequiredApproval(context.Background(), core.Invocation{Options: map[string]string{"check": "1"}})
	if err != nil || checkOne != core.ApprovalNone {
		t.Fatalf("--check=1 approval = %q, %v; want none", checkOne, err)
	}
	normal, err := f.RequiredApproval(context.Background(), core.Invocation{Options: map[string]string{}})
	if err != nil || normal != core.ApprovalToolUpgrade {
		t.Fatalf("normal approval = %q, %v; want tool_upgrade", normal, err)
	}
}

func TestNonInteractiveRunWithoutApprovalFailsWithExitTwo(t *testing.T) {
	downloader := &fakeDownloader{metadata: checksumAsset("v1.0.0")}
	executable := "/tmp/dcraft-does-not-need-to-exist"
	engine := engineFor(t, newFeature(t, downloader, "v1.0.0", executable))

	res := engine.Run(context.Background(), core.Request{Feature: "upgrade"}, nil)
	if res.Outcome != core.OutcomeFailure || res.RequiredApproval != core.ApprovalToolUpgrade {
		t.Fatalf("result = %+v, want tool_upgrade failure", res)
	}
	if res.ExitCode() != 2 {
		t.Fatalf("exit = %d, want 2", res.ExitCode())
	}
	if len(res.Diagnostics) == 0 || res.Diagnostics[0].Category != core.CategoryApprovalRequired {
		t.Fatalf("diagnostics = %+v, want approval_required", res.Diagnostics)
	}
	if downloader.getCalls != 0 {
		t.Fatalf("unapproved run reached the network: %d calls", downloader.getCalls)
	}
}

func TestCheckRunsWithoutApprovalAndDoesNotDownloadTheBinary(t *testing.T) {
	downloader := &fakeDownloader{metadata: checksumAsset("v1.0.0")}
	executable := "/tmp/dcraft-check-only"
	engine := engineFor(t, newFeature(t, downloader, "v1.0.0", executable))

	res := engine.Run(context.Background(), core.Request{
		Feature: "upgrade",
		Options: map[string]string{"check": "true"},
	}, nil)
	if res.Outcome != core.OutcomeSuccess {
		t.Fatalf("outcome = %q diagnostics=%+v", res.Outcome, res.Diagnostics)
	}
	if downloader.getCalls != 1 || downloader.downloads != 0 {
		t.Fatalf("check network calls = %d gets, %d downloads; want 1, 0", downloader.getCalls, downloader.downloads)
	}
	payload, ok := res.Data.(behavior.Payload)
	if !ok || !payload.Upgrade.Check || payload.Upgrade.Changed {
		t.Fatalf("payload = %#v, want a check with no change", res.Data)
	}
}

func TestApprovedRunReachesTheBehavior(t *testing.T) {
	downloader := &fakeDownloader{metadata: checksumAsset("v1.0.0")}
	executable := "/tmp/dcraft-approved"
	engine := engineFor(t, newFeature(t, downloader, "v1.0.0", executable))

	res := engine.Run(context.Background(), core.Request{
		Feature:   "upgrade",
		Approvals: []core.ApprovalKind{core.ApprovalToolUpgrade},
	}, nil)
	if res.Outcome != core.OutcomeSuccess {
		t.Fatalf("outcome = %q diagnostics=%+v", res.Outcome, res.Diagnostics)
	}
	payload, ok := res.Data.(behavior.Payload)
	if !ok || payload.Upgrade.Changed || payload.Upgrade.TargetVersion != "v1.0.0" {
		t.Fatalf("payload = %#v", res.Data)
	}
}

func TestPresentAndDocumentFollowTheResultLanguage(t *testing.T) {
	f := newFeature(t, &fakeDownloader{}, "v1.0.0", "/usr/local/bin/dcraft")
	data := behavior.Payload{Upgrade: behavior.Info{
		Changed:          true,
		CurrentVersion:   "v1.0.0",
		TargetVersion:    "v1.1.0",
		Destination:      "/usr/local/bin/dcraft",
		ChecksumVerified: true,
		VersionOutput:    "dcraft v1.1.0 (commit none, built unknown, darwin/arm64, go1.27.4)",
	}}

	korean := f.Present(core.Result{Data: data, Locale: "ko"}, 0)
	if !strings.Contains(korean, "도구 버전 변경 완료") || !strings.Contains(korean, "체크섬 확인함") {
		t.Fatalf("Korean presentation:\n%s", korean)
	}
	english := f.Present(core.Result{Data: data, Locale: "en"}, 0)
	if !strings.Contains(english, "Tool version changed") || !strings.Contains(english, "Checksum verified") {
		t.Fatalf("English presentation:\n%s", english)
	}
	if strings.Contains(english, "도구 갱신") {
		t.Fatalf("English presentation kept Korean text:\n%s", english)
	}
	document := f.Document(core.Result{Data: data, Locale: "en"})
	if len(document.Blocks) != 1 || document.Blocks[0].Kind != core.BlockValueLines {
		t.Fatalf("document = %+v, want one value-lines block", document)
	}
	if !strings.Contains(core.ValueLinesText(document.Blocks[0].Lines), "Tool version changed") {
		t.Fatalf("English document:\n%s", core.ValueLinesText(document.Blocks[0].Lines))
	}
}

// A --check --to <older tag> is a direction-neutral "change available", not an
// "update available" claim.
func TestCheckPresentationIsDirectionNeutral(t *testing.T) {
	f := newFeature(t, &fakeDownloader{}, "v2.0.0", "/usr/local/bin/dcraft")
	data := behavior.Payload{Upgrade: behavior.Info{
		Check:          true,
		Changed:        true,
		CurrentVersion: "v2.0.0",
		TargetVersion:  "v1.5.0",
		Destination:    "/usr/local/bin/dcraft",
	}}

	korean := f.Present(core.Result{Data: data, Locale: "ko"}, 0)
	if !strings.Contains(korean, "변경 가능: v2.0.0 → v1.5.0") {
		t.Fatalf("Korean check presentation:\n%s", korean)
	}
	english := f.Present(core.Result{Data: data, Locale: "en"}, 0)
	if !strings.Contains(english, "Change available: v2.0.0 → v1.5.0") {
		t.Fatalf("English check presentation:\n%s", english)
	}
}

func TestCheckPlanListsNoApproval(t *testing.T) {
	downloader := &fakeDownloader{metadata: checksumAsset("v1.0.0")}
	executable := "/tmp/dcraft-check-plan"
	engine := engineFor(t, newFeature(t, downloader, "v1.0.0", executable))

	report := engine.Plan(context.Background(), core.Request{
		Feature: "upgrade",
		Options: map[string]string{"check": "true"},
	}, nil)
	if report.Failed() {
		t.Fatalf("plan failed: %+v", report.Diagnostics)
	}
	if len(report.RequiredApprovals) != 0 {
		t.Fatalf("check plan approvals = %v, want none", report.RequiredApprovals)
	}
	if !strings.Contains(report.Text, "도구 갱신 확인") {
		t.Fatalf("plan text = %q", report.Text)
	}
}

func TestPlanListsTheToolUpgradeApproval(t *testing.T) {
	downloader := &fakeDownloader{metadata: checksumAsset("v1.0.0")}
	executable := "/tmp/dcraft-plan"
	engine := engineFor(t, newFeature(t, downloader, "v1.0.0", executable))

	report := engine.Plan(context.Background(), core.Request{Feature: "upgrade"}, nil)
	if report.Failed() {
		t.Fatalf("plan failed: %+v", report.Diagnostics)
	}
	if len(report.RequiredApprovals) != 1 || report.RequiredApprovals[0] != core.ApprovalToolUpgrade {
		t.Fatalf("required approvals = %v, want tool_upgrade", report.RequiredApprovals)
	}
	if !strings.Contains(report.Text, "도구 갱신 계획") {
		t.Fatalf("plan text = %q", report.Text)
	}
}
