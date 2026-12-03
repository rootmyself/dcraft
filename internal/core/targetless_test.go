package core_test

import (
	"context"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
)

// A Targetless feature runs with no project at all, so the engine must not
// resolve a target or check Docker for it. The descriptor is the only place the
// capability is declared (docs/i18n.md §8.2).
func targetlessDescriptor(name string) core.Descriptor {
	return core.Descriptor{
		Name:       name,
		Section:    core.SectionConfig,
		Title:      text("언어"),
		Summary:    text("언어 설정"),
		Usage:      usage("dcraft " + name),
		Targetless: true,
	}
}

func TestTargetlessDescriptorIsAccepted(t *testing.T) {
	d := targetlessDescriptor("language")
	if err := register(t, core.NewRegistry(), d); err != nil {
		t.Fatalf("Register: %v", err)
	}
}

// Every forbidden combination is rejected at registration, so a feature cannot
// quietly claim both "no project" and "change the stack".
func TestTargetlessRejectsContradictoryCapabilities(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*core.Descriptor)
	}{
		{"services", func(d *core.Descriptor) { d.SupportsServices = true }},
		{"hooks", func(d *core.Descriptor) { d.Hooks = core.HookUpUpdate }},
		{"history", func(d *core.Descriptor) { d.RecordsHistory = true }},
		{"approval", func(d *core.Descriptor) { d.Approval = core.ApprovalInstall }},
		{"wizard", func(d *core.Descriptor) { d.Wizard = true }},
		{"primary", func(d *core.Descriptor) { d.Primary = true }},
		{"requires", func(d *core.Descriptor) { d.Requires = core.Requirements{core.RequirementDockerCLI} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := targetlessDescriptor("language")
			tc.mutate(&d)
			err := register(t, core.NewRegistry(), d)
			if err == nil {
				t.Fatalf("Targetless combined with %s was accepted", tc.name)
			}
			if !strings.Contains(err.Error(), "targetless") {
				t.Fatalf("error does not name the targetless rule: %v", err)
			}
		})
	}
}

func TestRunSkipsTargetResolutionAndPreflightForATargetlessFeature(t *testing.T) {
	var got core.Invocation
	feature := &testFeature{
		desc: targetlessDescriptor("language"),
		run: func(ctx context.Context, in core.Invocation) (any, error) {
			got = in
			return "language", nil
		},
	}
	h := newHarness(t, feature)
	res := h.run(t, core.Request{Feature: "language"})

	if res.Outcome != core.OutcomeSuccess {
		t.Fatalf("outcome = %q (%+v)", res.Outcome, res.Diagnostics)
	}
	if h.resolver.called {
		t.Fatal("target resolution ran for a targetless feature")
	}
	if h.preflight.called {
		t.Fatal("preflight ran for a targetless feature")
	}
	if got.Target.ProjectDir != "" || got.Target.Environment != "" || len(got.Target.Files) != 0 || len(got.Target.EnvFiles) != 0 || len(got.Target.Profiles) != 0 {
		t.Fatalf("invocation target = %+v, want zero", got.Target)
	}
	// The empty target must still serialise as the normalised shape, so a JSON
	// consumer keeps one schema.
	if res.Target.ProjectDir != "" || res.Target.Environment != "" || res.Target.Files == nil {
		t.Fatalf("result target = %+v, want the empty normalised shape", res.Target)
	}
	for _, name := range stageNames(res) {
		if name == "resolve_target" || name == "preflight" {
			t.Fatalf("targetless run produced stage %q (%v)", name, stageNames(res))
		}
	}
}

func TestPlanSkipsTargetResolutionAndPreflightForATargetlessFeature(t *testing.T) {
	feature := &planningTargetless{testFeature: &testFeature{desc: targetlessDescriptor("language")}}
	h := newHarness(t, feature)
	report := h.engine.Plan(context.Background(), core.Request{Feature: "language"}, nil)

	if report.Outcome != core.OutcomeSuccess {
		t.Fatalf("outcome = %q (%+v)", report.Outcome, report.Diagnostics)
	}
	if h.resolver.called || h.preflight.called {
		t.Fatal("plan resolved a target or checked the environment")
	}
	if report.Target.ProjectDir != "" || len(report.Target.Files) != 0 {
		t.Fatalf("report target = %+v, want the empty normalised shape", report.Target)
	}
}

func TestInputsSkipTargetResolutionAndPreflightForATargetlessFeature(t *testing.T) {
	feature := &inputTargetless{testFeature: &testFeature{desc: targetlessDescriptor("language")}}
	h := newHarness(t, feature)
	report := h.engine.Inputs(context.Background(), core.Request{Feature: "language"}, nil)

	if report.Outcome != core.OutcomeSuccess {
		t.Fatalf("outcome = %q (%+v)", report.Outcome, report.Diagnostics)
	}
	if h.resolver.called || h.preflight.called {
		t.Fatal("inputs resolved a target or checked the environment")
	}
	if report.Target.ProjectDir != "" {
		t.Fatalf("report target = %+v, want empty", report.Target)
	}
}

func TestServicesDoesNotTouchTheProjectForATargetlessFeature(t *testing.T) {
	feature := &serviceTargetless{testFeature: &testFeature{desc: targetlessDescriptor("language")}}
	h := newHarness(t, feature)
	h.engine.Services(context.Background(), core.Request{Feature: "language"}, nil)

	if h.resolver.called || h.preflight.called {
		t.Fatal("services resolved a target or checked the environment")
	}
}

func TestTargetlessFeatureDoesNotResolveReadOnlyIdentity(t *testing.T) {
	var got core.Invocation
	feature := &testFeature{
		desc: func() core.Descriptor {
			d := targetlessDescriptor("language")
			d.ReadOnly = true
			return d
		}(),
		run: func(ctx context.Context, in core.Invocation) (any, error) {
			got = in
			return nil, nil
		},
	}
	h := newHarness(t, feature)
	if res := h.run(t, core.Request{Feature: "language"}); res.Outcome != core.OutcomeSuccess {
		t.Fatalf("outcome = %q (%+v)", res.Outcome, res.Diagnostics)
	}
	if got.Target.ProjectName != "" {
		t.Fatalf("a targetless feature resolved a project name: %+v", got.Target)
	}
}

// A targetless feature may still need a conditional approval: the decision is
// based on its own options, not on a project. The engine must enforce it in Run
// and list it in Plan, while the descriptor itself declares none.
type targetlessConditional struct {
	*testFeature
	kind core.ApprovalKind
	ran  bool
	plan bool
	got  core.Target
}

func (f *targetlessConditional) RequiredApproval(ctx context.Context, in core.Invocation) (core.ApprovalKind, error) {
	f.got = in.Target
	return f.kind, nil
}

func (f *targetlessConditional) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.ran = true
	return "upgraded", nil
}

func (f *targetlessConditional) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	f.plan = true
	return core.Plan{Text: text("도구 갱신 계획")}, nil
}

func TestTargetlessConditionalApprovalIsEnforcedInRun(t *testing.T) {
	feature := &targetlessConditional{
		testFeature: &testFeature{desc: targetlessDescriptor("upgrade")},
		kind:        core.ApprovalToolUpgrade,
	}
	h := newHarness(t, feature)

	res := h.run(t, core.Request{Feature: "upgrade"})
	if res.Outcome != core.OutcomeFailure {
		t.Fatalf("outcome = %q, want failure", res.Outcome)
	}
	if res.RequiredApproval != core.ApprovalToolUpgrade {
		t.Fatalf("required approval = %q, want tool_upgrade", res.RequiredApproval)
	}
	if res.ExitCode() != 2 {
		t.Fatalf("exit = %d, want 2", res.ExitCode())
	}
	actions := strings.Join(res.Diagnostics[0].NextActions, " ")
	if len(res.Diagnostics[0].NextActions) != 3 || !strings.Contains(actions, "--approve tool_upgrade") {
		t.Fatalf("approval actions = %v, want the three tool_upgrade help messages", res.Diagnostics[0].NextActions)
	}
	if feature.ran {
		t.Fatal("targetless feature ran without its conditional approval")
	}
	if feature.got.ProjectDir != "" || feature.got.Environment != "" ||
		len(feature.got.Files) != 0 || len(feature.got.EnvFiles) != 0 ||
		len(feature.got.Profiles) != 0 || feature.got.ProjectName != "" {
		t.Fatalf("conditional approval saw target %+v, want the zero value", feature.got)
	}

	res = h.run(t, core.Request{
		Feature:   "upgrade",
		Approvals: []core.ApprovalKind{core.ApprovalToolUpgrade},
	})
	if res.Outcome != core.OutcomeSuccess {
		t.Fatalf("approved outcome = %q diagnostics=%+v", res.Outcome, res.Diagnostics)
	}
	if !feature.ran {
		t.Fatal("targetless feature did not run after the approval")
	}
}

func TestTargetlessConditionalApprovalIsListedInPlan(t *testing.T) {
	feature := &targetlessConditional{
		testFeature: &testFeature{desc: targetlessDescriptor("upgrade")},
		kind:        core.ApprovalToolUpgrade,
	}
	h := newHarness(t, feature)

	report := h.engine.Plan(context.Background(), core.Request{Feature: "upgrade"}, nil)
	if report.Failed() {
		t.Fatalf("plan failed: %+v", report.Diagnostics)
	}
	if len(report.RequiredApprovals) != 1 || report.RequiredApprovals[0] != core.ApprovalToolUpgrade {
		t.Fatalf("required approvals = %v, want tool_upgrade", report.RequiredApprovals)
	}
	if !feature.plan {
		t.Fatal("plan did not reach the targetless feature")
	}
	if feature.ran {
		t.Fatal("plan ran the feature")
	}
}

type planningTargetless struct {
	*testFeature
}

func (f *planningTargetless) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	return core.Plan{Text: text("계획")}, nil
}

type inputTargetless struct {
	*testFeature
}

func (f *inputTargetless) Inputs(ctx context.Context, in core.Invocation) ([]core.InputField, error) {
	return nil, nil
}

func (f *inputTargetless) WithInputs(req core.Request, values map[string]string) (core.Request, error) {
	return req, nil
}

type serviceTargetless struct {
	*testFeature
}

func (f *serviceTargetless) Services(ctx context.Context, in core.Invocation) ([]core.ServiceStatus, error) {
	return nil, nil
}
