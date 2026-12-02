package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

type stubPlanner struct {
	*stubFeature
	plan     func(ctx context.Context, in core.Invocation) (core.Plan, error)
	planRuns int
}

func (f *stubPlanner) Plan(ctx context.Context, in core.Invocation) (core.Plan, error) {
	f.planRuns++
	if f.plan == nil {
		return core.Plan{Text: i18n.Raw("출처: https://example.test\n버전: v1\n대상 경로: /plugins/docker-compose")}, nil
	}
	return f.plan(ctx, in)
}

func approvalDescriptor(name string) core.Descriptor {
	return core.Descriptor{
		Name:     name,
		Section:  core.SectionInspect,
		Title:    text("설치 " + name),
		Summary:  text("설치."),
		Usage:    usage("dcraft " + name),
		Approval: core.ApprovalInstall,
		Primary:  true,
		Requires: core.Requirements{core.RequirementDockerCLI},
	}
}

func TestApprovalPlannerShowsPlanAndWaitsForConfirmation(t *testing.T) {
	install := &stubPlanner{
		stubFeature: &stubFeature{desc: approvalDescriptor("install-compose"), body: "설치 결과 본문"},
	}
	m := newTestModel(t, install)
	initModel(t, m)

	view := m.View()
	for _, want := range []string{"출처", "버전: v1", "/plugins/docker-compose", "승인", "[enter] 실행", "[esc] 취소"} {
		if !strings.Contains(view, want) {
			t.Fatalf("confirmation view missing %q:\n%s", want, view)
		}
	}
	if install.runs != 0 {
		t.Fatalf("feature ran before confirmation: %d", install.runs)
	}
	if install.planRuns != 1 {
		t.Fatalf("plan runs = %d, want 1", install.planRuns)
	}
}

func TestDecliningApprovalRunsNothing(t *testing.T) {
	install := &stubPlanner{stubFeature: &stubFeature{desc: approvalDescriptor("install-compose"), body: "body"}}
	m := newTestModel(t, install)
	initModel(t, m)

	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))
	if install.runs != 0 {
		t.Fatalf("declining ran the feature: %d", install.runs)
	}
	if install.planRuns != 1 {
		t.Fatalf("declining started another plan: %d", install.planRuns)
	}
	view := m.View()
	if !strings.Contains(view, "아무것도 실행하지 않았음") {
		t.Fatalf("decline result missing:\n%s", view)
	}
}

func TestAcceptingApprovalRunsThroughTheEngineWithTheApproval(t *testing.T) {
	install := &stubPlanner{stubFeature: &stubFeature{desc: approvalDescriptor("install-compose"), body: "설치 결과 본문"}}
	m := newTestModel(t, install)
	initModel(t, m)

	// The panel starts on cancel; move to approve before pressing Enter.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = nm.(*Model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))
	if install.runs != 1 {
		t.Fatalf("accepted feature runs = %d, want 1", install.runs)
	}
	if m.result == nil || m.result.Outcome != core.OutcomeSuccess {
		t.Fatalf("result = %+v", m.result)
	}
	if !strings.Contains(m.View(), "설치 결과 본문") {
		t.Fatalf("result not shown:\n%s", m.View())
	}
}

func TestApprovalWithoutPlannerStillFailsInTheEngine(t *testing.T) {
	install := &stubFeature{desc: approvalDescriptor("install-compose"), body: "body"}
	m := newTestModel(t, install)
	initModel(t, m)
	cmd := approveFocused(t, m)
	feed(t, m, execute(t, cmd))
	if install.runs != 0 {
		t.Fatalf("feature without a planner ran without an approval: %d", install.runs)
	}
	if m.result == nil || m.result.RequiredApproval != core.ApprovalInstall {
		t.Fatalf("result = %+v", m.result)
	}
}

func TestPlanFailureIsShownInsteadOfConfirmation(t *testing.T) {
	install := &stubPlanner{
		stubFeature: &stubFeature{desc: approvalDescriptor("install-compose"), body: "body"},
		plan: func(ctx context.Context, in core.Invocation) (core.Plan, error) {
			return core.Plan{}, core.Fail(core.Diagnostic{
				Category:    core.CategoryComposeReleaseUnavailable,
				Severity:    core.SeverityError,
				Message:     "공식 릴리스 정보 확인 실패.",
				NextActions: []string{"네트워크 연결 확인."},
			})
		},
	}
	m := newTestModel(t, install)
	initModel(t, m)
	view := m.View()
	if !strings.Contains(view, "작업 실패") || !strings.Contains(view, "릴리스 정보 확인 실패") {
		t.Fatalf("plan failure not shown:\n%s", view)
	}
	if strings.Contains(view, "[space] 승인") {
		t.Fatalf("failed plan still offered confirmation:\n%s", view)
	}
	if install.runs != 0 {
		t.Fatalf("failed plan ran the feature: %d", install.runs)
	}
}

// An ordinary update is not approval-gated: the same read-only plan screen is
// shown as the preview, and one enter runs it without an extra approval kind.
func TestOrdinaryPlannerShowsPlanAndRunsWithoutApproval(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "상태 본문"}
	upd := &stubPlanner{
		stubFeature: &stubFeature{
			desc: core.Descriptor{
				Name: "update", Title: text("갱신"), Summary: text("현재 설정 적용."),
				Section: core.SectionOperate,
				Usage:   usage("dcraft update"), RecordsHistory: true,
			},
			body: "갱신 결과 본문",
		},
		plan: func(context.Context, core.Invocation) (core.Plan, error) {
			return core.Plan{Text: i18n.Raw("예정 작업\n  - web: 이미지 취득(nginx:1.27) 후 적용")}, nil
		},
	}
	m := newTestModel(t, status, upd)
	initModel(t, m)

	// The primary status feature is read-only; select the ordinary update from
	// the menu, exactly as a user would.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("down")})
	m = nm.(*Model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))

	view := m.View()
	for _, want := range []string{"예정 작업", "이미지 취득", "작업 실행 확인", "[enter] 실행", "[esc] 취소"} {
		if !strings.Contains(view, want) {
			t.Fatalf("preview confirmation missing %q:\n%s", want, view)
		}
	}
	if upd.runs != 0 {
		t.Fatalf("ordinary update ran before confirmation: %d", upd.runs)
	}
	if upd.planRuns != 1 {
		t.Fatalf("plan runs = %d, want 1", upd.planRuns)
	}

	// The panel starts on cancel; move to approve before pressing Enter.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = nm.(*Model)
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))
	if upd.runs != 1 {
		t.Fatalf("confirmed update runs = %d, want 1", upd.runs)
	}
	pressKey(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // open the held result
	if m.result == nil || m.result.Outcome != core.OutcomeSuccess {
		t.Fatalf("result = %+v", m.result)
	}
	if m.result.RequiredApproval != "" {
		t.Fatalf("ordinary update required an approval: %q", m.result.RequiredApproval)
	}
	if !strings.Contains(m.View(), "갱신 결과 본문") {
		t.Fatalf("result not shown:\n%s", m.View())
	}
}

// The previous_version approval reuses the same generic plan -> confirm screen
// and passes exactly its own kind; no rollback-specific TUI branch exists.
func TestPreviousVersionApprovalUsesTheGenericScreen(t *testing.T) {
	rb := &stubPlanner{
		stubFeature: &stubFeature{
			desc: core.Descriptor{
				Name: "rollback", Title: text("이전 버전 복원"), Summary: text("직전 정상 버전으로 돌아감."),
				Section:  core.SectionData,
				Usage:    usage("dcraft rollback --approve previous_version"),
				Approval: core.ApprovalPreviousGood, RecordsHistory: true, Primary: true,
				Requires: core.Requirements{core.RequirementDockerCLI},
			},
			body: "복원 결과 본문",
		},
		plan: func(context.Context, core.Invocation) (core.Plan, error) {
			return core.Plan{Text: i18n.Raw("이전 정상 버전 복원 계획\n  - web: sha256:1111 (태그: dcraft-good/app-web:1111)")}, nil
		},
	}
	m := newTestModel(t, rb)
	initModel(t, m)

	view := m.View()
	for _, want := range []string{"이전 정상 버전 복원 계획", "승인", "이전 버전 복원", "previous_version", "[enter] 실행", "[esc] 취소"} {
		if !strings.Contains(view, want) {
			t.Fatalf("confirmation view missing %q:\n%s", want, view)
		}
	}
	if rb.runs != 0 {
		t.Fatalf("rollback ran before approval: %d", rb.runs)
	}

	// The panel starts on cancel; move to approve before pressing Enter.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = nm.(*Model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))
	if rb.runs != 1 {
		t.Fatalf("approved rollback runs = %d, want 1", rb.runs)
	}
	pressKey(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // open the held result
	if m.result == nil || m.result.Outcome != core.OutcomeSuccess {
		t.Fatalf("result = %+v (the previous_version approval was not passed to the engine)", m.result)
	}
	if !strings.Contains(m.View(), "복원 결과 본문") {
		t.Fatalf("result not shown:\n%s", m.View())
	}
}
