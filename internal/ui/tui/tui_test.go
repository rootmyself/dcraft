package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rootmyself/dcraft/internal/core"
)

type stubResolver struct{}

func (stubResolver) Resolve(ctx context.Context, req core.TargetRequest, cwd string) (core.Target, []core.Diagnostic, error) {
	return core.Target{ProjectDir: "/project", Files: []string{"/project/compose.yaml"}, EnvFiles: []string{}, Profiles: []string{}}, nil, nil
}

type stubPreflight struct{}

func (stubPreflight) Check(ctx context.Context, requires core.Requirements) core.PreflightReport {
	return core.PreflightReport{Tools: core.ToolInfo{DockerVersion: "29.10.0"}, Diagnostics: []core.Diagnostic{}}
}

type stubState struct{}

func (stubState) StackDir(target core.Target) (string, error) { return "/state", nil }
func (stubState) AppendOperation(target core.Target, rec core.OperationRecord) error {
	return nil
}

type stubClock struct{}

func (stubClock) Now() time.Time { return time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC) }

type stubFeature struct {
	desc    core.Descriptor
	body    string
	runs    int
	outcome core.Outcome
}

func (f *stubFeature) Descriptor() core.Descriptor { return f.desc }
func (f *stubFeature) Run(ctx context.Context, in core.Invocation) (any, error) {
	f.runs++
	if f.outcome == core.OutcomeFailure {
		return nil, core.Fail(core.Diagnostic{
			Category: core.CategoryEngineUnreachable, Severity: core.SeverityError,
			Message: "Docker Engine에 연결 불가.",
		})
	}
	return "payload", nil
}

func (f *stubFeature) Present(res core.Result, width int) string { return f.body }

func descriptor(name string, primary bool) core.Descriptor {
	return core.Descriptor{
		Name: name, Title: text("제목 " + name), Summary: text("요약 " + name),
		Section: core.SectionInspect,
		Usage:   usage("dcraft " + name), ReadOnly: true, Primary: primary,
	}
}

func newTestModel(t *testing.T, features ...core.Feature) *Model {
	t.Helper()
	reg := core.NewRegistry()
	for _, f := range features {
		if err := reg.Register(f); err != nil {
			t.Fatalf("Register: %v", err)
		}
	}
	engine := core.NewEngine(reg, stubResolver{}, stubPreflight{}, stubState{}, stubClock{})
	engine.CWD = func() (string, error) { return "/cwd", nil }
	engine.NewOperationID = func() string { return "op_tui" }
	return NewModel(context.Background(), Options{Engine: engine, Registry: reg})
}

func execute(t *testing.T, cmd tea.Cmd) []tea.Msg {
	t.Helper()
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if msg == nil {
		return nil
	}
	if batch, ok := msg.(tea.BatchMsg); ok {
		var out []tea.Msg
		for _, sub := range batch {
			out = append(out, execute(t, sub)...)
		}
		return out
	}
	return []tea.Msg{msg}
}

func feed(t *testing.T, m *Model, msgs []tea.Msg) {
	t.Helper()
	for _, msg := range msgs {
		nm, cmd := m.Update(msg)
		m = nm.(*Model)
		for _, next := range execute(t, cmd) {
			if _, ok := next.(tea.QuitMsg); ok {
				continue
			}
			nm, _ := m.Update(next)
			m = nm.(*Model)
		}
	}
}

func initModel(t *testing.T, m *Model) {
	t.Helper()
	feed(t, m, execute(t, m.Init()))
}

func isQuit(t *testing.T, cmd tea.Cmd) bool {
	t.Helper()
	for _, msg := range execute(t, cmd) {
		if _, ok := msg.(tea.QuitMsg); ok {
			return true
		}
	}
	return false
}

func TestPrimaryFeatureRendersKoreanStatusScreen(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "서비스 상태 본문"}
	m := newTestModel(t, status)
	initModel(t, m)
	view := m.View()
	for _, want := range []string{"dcraft", "제목 status", "서비스 상태 본문", "[r] 새로고침", "[q] 종료"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
	if status.runs != 1 {
		t.Fatalf("runs = %d, want 1", status.runs)
	}
}

func TestQuitKeysQuitWithoutRunningAnotherOperation(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	for _, key := range []string{"q", "ctrl+c"} {
		m := newTestModel(t, status)
		status.runs = 0
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		if key == "ctrl+c" {
			_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
		}
		if !isQuit(t, cmd) {
			t.Fatalf("key %q did not quit", key)
		}
		if status.runs != 0 {
			t.Fatalf("key %q ran a feature: %d", key, status.runs)
		}
	}
}

func TestMenuAndExecutionAreDerivedFromRegistry(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "상태 본문"}
	logs := &stubFeature{desc: descriptor("logs", false), body: "로그 본문"}
	m := newTestModel(t, status, logs)
	initModel(t, m)
	view := m.View()
	for _, want := range []string{"작업", "제목 status", "제목 logs", "[enter] 실행"} {
		if !strings.Contains(view, want) {
			t.Fatalf("menu missing %q:\n%s", want, view)
		}
	}

	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("down")})
	m = nm.(*Model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))
	if logs.runs != 1 {
		t.Fatalf("selected feature runs = %d, want 1", logs.runs)
	}
	if !strings.Contains(m.View(), "로그 본문") {
		t.Fatalf("selected result not shown:\n%s", m.View())
	}
}

func TestRefreshRerunsCurrentFeature(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	m := newTestModel(t, status)
	initModel(t, m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))
	if status.runs != 2 {
		t.Fatalf("runs = %d, want 2", status.runs)
	}
}

func TestNoPrimaryScreenExplainsAndOnlyQuits(t *testing.T) {
	logs := &stubFeature{desc: descriptor("logs", false), body: "logs"}
	m := newTestModel(t, logs)
	if cmd := m.Init(); cmd != nil {
		t.Fatal("model without a primary feature started work")
	}
	view := m.View()
	if !strings.Contains(view, "등록된 기본 화면 없음") {
		t.Fatalf("view = %s", view)
	}
	if !strings.Contains(view, "[q] 종료") {
		t.Fatalf("view missing quit hint: %s", view)
	}
}

func TestStageProgressIsRenderedWhileLoading(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	m := newTestModel(t, status)
	nm, _ := m.Update(stageMsg{stage: core.Stage{
		Name: "preflight", Title: "환경 확인", Status: core.StageSucceeded,
	}})
	m = nm.(*Model)
	view := m.View()
	for _, want := range []string{"작업을 실행하는 중", "환경 확인", "완료"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
}

func TestFailureRendersDiagnosticsAndStages(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), outcome: core.OutcomeFailure}
	m := newTestModel(t, status)
	initModel(t, m)
	view := m.View()
	for _, want := range []string{"작업 실패", "Docker Engine에 연결 불가", "대상 확인", "환경 확인"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
}

func TestViewDoesNotAdvertiseUnimplementedCommands(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	m := newTestModel(t, status)
	initModel(t, m)
	view := m.View()
	for _, forbidden := range []string{"dcraft update", "dcraft logs", "dcraft backup"} {
		if strings.Contains(view, forbidden) {
			t.Fatalf("view advertises unimplemented %q:\n%s", forbidden, view)
		}
	}
}

func TestSuccessWarningsAreVisibleInTheTUI(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	m := newTestModel(t, status)
	initModel(t, m)
	m.result.Diagnostics = []core.Diagnostic{{
		Category: core.CategoryMultipleConfigFiles, Severity: core.SeverityWarning,
		Message: "대상 폴더에 여러 개의 Compose 파일이 있음.",
	}}
	if view := m.View(); !strings.Contains(view, "여러 개의 Compose 파일") {
		t.Fatalf("warning not rendered:\n%s", view)
	}
}

func TestEnterWhileLoadingDoesNotStartSecondOperation(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	logs := &stubFeature{desc: descriptor("logs", false), body: "logs"}
	m := newTestModel(t, status, logs)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Fatalf("enter while loading returned a command")
	}
	if logs.runs != 0 {
		t.Fatalf("logs ran while loading")
	}
}

// --- named environment selection -------------------------------------------

type stubEnvResolver struct {
	stubResolver
	envs       []core.Environment
	envErr     error
	envCalls   int
	lastTarget core.TargetRequest
	// active is the recorded alias, activeErr fails the read, saveErr fails
	// the write and saved records what the TUI asked to persist.
	active    core.EnvironmentActive
	activeErr error
	saveErr   error
	saved     []string
}

func (r *stubEnvResolver) Environments(ctx context.Context, req core.TargetRequest, cwd string) ([]core.Environment, []core.Diagnostic, error) {
	r.envCalls++
	if r.envErr != nil {
		return nil, nil, r.envErr
	}
	return r.envs, nil, nil
}

func (r *stubEnvResolver) ActiveEnvironment(ctx context.Context, req core.TargetRequest, cwd string) (core.EnvironmentActive, error) {
	if r.activeErr != nil {
		return core.EnvironmentActive{}, r.activeErr
	}
	return r.active, nil
}

func (r *stubEnvResolver) SetActiveEnvironment(ctx context.Context, req core.TargetRequest, cwd, name string) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.saved = append(r.saved, name)
	r.active = core.EnvironmentActive{Name: name}
	return nil
}

func (r *stubEnvResolver) Resolve(ctx context.Context, req core.TargetRequest, cwd string) (core.Target, []core.Diagnostic, error) {
	r.lastTarget = req
	return core.Target{
		ProjectDir:  "/project",
		Files:       []string{"/project/compose.yaml"},
		EnvFiles:    []string{},
		Profiles:    []string{},
		Environment: req.Environment,
	}, nil, nil
}

func newEnvTestModel(t *testing.T, resolver *stubEnvResolver, target core.TargetRequest, features ...*stubFeature) *Model {
	t.Helper()
	reg := core.NewRegistry()
	for _, f := range features {
		if err := reg.Register(f); err != nil {
			t.Fatalf("Register: %v", err)
		}
	}
	engine := core.NewEngine(reg, resolver, stubPreflight{}, stubState{}, stubClock{})
	engine.CWD = func() (string, error) { return "/cwd", nil }
	engine.NewOperationID = func() string { return "op_tui_env" }
	return NewModel(context.Background(), Options{Engine: engine, Registry: reg, Target: target})
}

func envResolver() *stubEnvResolver {
	return &stubEnvResolver{envs: []core.Environment{
		{Name: "dev", Files: []string{"/project/compose.yaml"}, Profiles: []string{"dev"}},
		{Name: "prod", Files: []string{"/project/compose.yaml"}, Profiles: []string{"prod"}},
	}}
}

// envMenuEntries is the two-entry menu the environments feature declares. Tests
// that exercise the environment screens use it instead of the real feature, so
// they do not need a wizard or a config file.
func envMenuEntries(name string) []core.MenuEntry {
	return []core.MenuEntry{
		{Kind: core.MenuRun, Feature: name, Label: text("실행환경 생성"), Summary: text("별칭을 만들거나 제거.")},
		{Kind: core.MenuSwitchEnvironment, Feature: name, Label: text("실행환경 전환"), Summary: text("작업할 실행환경으로 전환."), Order: 1},
	}
}

// openSwitchList puts the cursor on the switch entry and opens the list the way
// the menu does.
func openSwitchList(t *testing.T, m *Model) {
	t.Helper()
	for _, entry := range m.nav().entries {
		if entry.menu.Entry.Kind == core.MenuSwitchEnvironment {
			m.selected = entry.index
			cmd := m.startSelected()
			feed(t, m, execute(t, cmd))
			return
		}
	}
	t.Fatalf("no switch entry in the menu:\n%s", m.View())
}

func TestEnvironmentSwitchDoesNotRunFeature(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "old result"}
	adminDesc := descriptor("aliases", false)
	adminDesc.Menu = envMenuEntries("aliases")
	admin := &stubFeature{desc: adminDesc}
	resolver := envResolver()
	m := newEnvTestModel(t, resolver, core.TargetRequest{Environment: "dev"}, status, admin)
	initModel(t, m)
	resolver.envs = append(resolver.envs, core.Environment{Name: "stage"})
	openSwitchList(t, m)
	if view := m.View(); !strings.Contains(view, "실행환경 전환") {
		t.Fatalf("switch list missing its own title:\n%s", view)
	}
	// Move to the appended alias; the list opens on the current one.
	m.envSelected = 2
	cmd := press(m, tea.KeyMsg{Type: tea.KeyEnter})
	feed(t, m, execute(t, cmd))
	if view := m.View(); !strings.Contains(view, "stage") {
		t.Fatalf("switch did not update the header:\n%s", view)
	}
	if !strings.Contains(m.View(), "전환 완료") {
		t.Fatalf("switch did not state it completed:\n%s", m.View())
	}
	if len(resolver.saved) != 1 || resolver.saved[0] != "stage" {
		t.Fatalf("active alias was not recorded: %v", resolver.saved)
	}
	if admin.runs != 0 {
		t.Fatalf("switch ran the environment feature: %d", admin.runs)
	}
}

func TestEnvironmentSwitchKeepsLongListSelectionVisible(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "old result"}
	adminDesc := descriptor("aliases", false)
	adminDesc.Menu = envMenuEntries("aliases")
	admin := &stubFeature{desc: adminDesc}
	resolver := envResolver()
	m := newEnvTestModel(t, resolver, core.TargetRequest{Environment: "dev"}, status, admin)
	initModel(t, m)
	resize(t, m, 80, 24)
	for i := 0; i < 30; i++ {
		resolver.envs = append(resolver.envs, core.Environment{Name: fmt.Sprintf("env%02d", i)})
	}
	openSwitchList(t, m)
	// The list opens on the current alias, so the count starts there.
	downs := 30
	for i := 0; i < downs; i++ {
		press(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	if view := m.View(); !strings.Contains(view, "> ") {
		t.Fatalf("no selection is visible:\n%s", view)
	}
	selected := m.envs[m.envSelected].Name
	if view := m.View(); !strings.Contains(view, "> "+selected) {
		t.Fatalf("selected environment %q is not visible:\n%s", selected, view)
	}
	resize(t, m, 40, 18)
	if view := m.View(); !strings.Contains(view, "> "+selected) {
		t.Fatalf("selected environment disappeared after resize:\n%s", view)
	}
	press(m, tea.KeyMsg{Type: tea.KeyHome})
	if view := m.View(); !strings.Contains(view, "> dev") {
		t.Fatalf("home did not select a visible first environment:\n%s", view)
	}
	press(m, tea.KeyMsg{Type: tea.KeyEnd})
	last := m.envs[len(m.envs)-1].Name
	if view := m.View(); !strings.Contains(view, "> "+last) {
		t.Fatalf("end did not select a visible last environment:\n%s", view)
	}
	press(m, tea.KeyMsg{Type: tea.KeyUp})
	press(m, tea.KeyMsg{Type: tea.KeyUp})
	cmd := press(m, tea.KeyMsg{Type: tea.KeyEnter})
	feed(t, m, execute(t, cmd))
	if m.target.Environment != "env27" {
		t.Fatalf("target = %q, want env27", m.target.Environment)
	}
	if view := m.View(); !strings.Contains(view, "전환 완료: env27") {
		t.Fatalf("switch did not state it completed:\n%s", view)
	}
	if admin.runs != 0 {
		t.Fatalf("switch ran the environment feature: %d", admin.runs)
	}
}

func TestEnvironmentIssuanceSelectsNewAlias(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	adminDesc := descriptor("aliases", false)
	adminDesc.Wizard = true
	adminDesc.Menu = envMenuEntries("aliases")
	admin := &wizardStub{desc: adminDesc, steps: core.WizardSpec{
		Title:             text("별칭 발급"),
		EnvironmentAnswer: "name",
		Steps:             []core.WizardStep{{Name: "name", Title: text("이름"), AllowCustom: true}},
	}}
	resolver := envResolver()
	reg := core.NewRegistry()
	for _, f := range []core.Feature{status, admin} {
		if err := reg.Register(f); err != nil {
			t.Fatal(err)
		}
	}
	engine := core.NewEngine(reg, resolver, stubPreflight{}, stubState{}, stubClock{})
	engine.CWD = func() (string, error) { return "/cwd", nil }
	engine.NewOperationID = func() string { return "op_env_create" }
	m := NewModel(context.Background(), Options{Engine: engine, Registry: reg, Target: core.TargetRequest{Environment: "dev"}})
	initModel(t, m)
	m.selected = m.menuIndexFor(core.MenuRun, "aliases")
	feed(t, m, []tea.Msg{tea.KeyMsg{Type: tea.KeyEnter}, tea.KeyMsg{Type: tea.KeyEnter}})
	feed(t, m, []tea.Msg{tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("new")}, tea.KeyMsg{Type: tea.KeyEnter}})
	resolver.envs = append(resolver.envs, core.Environment{Name: "new"})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for _, msg := range execute(t, cmd) {
		_, next := m.Update(msg)
		feed(t, m, execute(t, next))
	}
	if !admin.applied {
		t.Fatalf("issuance did not apply")
	}
	if m.target.Environment != "new" || m.facts.Environment != "new" {
		t.Fatalf("issued alias not selected: target=%q header=%q", m.target.Environment, m.facts.Environment)
	}
	if len(resolver.saved) != 1 || resolver.saved[0] != "new" {
		t.Fatalf("issued alias was not recorded as active: %v", resolver.saved)
	}
	if view := m.View(); !strings.Contains(view, "생성 완료") {
		t.Fatalf("issuance did not state it completed:\n%s", view)
	}
	if status.runs != 2 {
		t.Fatalf("the primary screen did not reopen on the issued alias: runs=%d", status.runs)
	}
}

// The issued alias comes from the spec's declared answer, so the TUI adopts it
// for any feature that declares one, whatever its step is named.
func TestEnvironmentIssuanceSelectsDeclaredAnswerStep(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	adminDesc := descriptor("aliases", false)
	adminDesc.Wizard = true
	adminDesc.Menu = envMenuEntries("aliases")
	admin := &wizardStub{desc: adminDesc, steps: core.WizardSpec{
		Title:             text("별칭 발급"),
		EnvironmentAnswer: "alias",
		Steps:             []core.WizardStep{{Name: "alias", Title: text("별칭"), AllowCustom: true}},
	}}
	resolver := envResolver()
	reg := core.NewRegistry()
	for _, f := range []core.Feature{status, admin} {
		if err := reg.Register(f); err != nil {
			t.Fatal(err)
		}
	}
	engine := core.NewEngine(reg, resolver, stubPreflight{}, stubState{}, stubClock{})
	engine.CWD = func() (string, error) { return "/cwd", nil }
	engine.NewOperationID = func() string { return "op_env_create" }
	m := NewModel(context.Background(), Options{Engine: engine, Registry: reg, Target: core.TargetRequest{Environment: "dev"}})
	initModel(t, m)
	m.selected = m.menuIndexFor(core.MenuRun, "aliases")
	feed(t, m, []tea.Msg{tea.KeyMsg{Type: tea.KeyEnter}, tea.KeyMsg{Type: tea.KeyEnter}})
	feed(t, m, []tea.Msg{tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("stage")}, tea.KeyMsg{Type: tea.KeyEnter}})
	resolver.envs = append(resolver.envs, core.Environment{Name: "stage"})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for _, msg := range execute(t, cmd) {
		_, next := m.Update(msg)
		feed(t, m, execute(t, next))
	}
	if !admin.applied {
		t.Fatalf("issuance did not apply")
	}
	if m.target.Environment != "stage" || m.facts.Environment != "stage" {
		t.Fatalf("issued alias not selected: target=%q header=%q", m.target.Environment, m.facts.Environment)
	}
}

func TestEnvironmentSelectionIsRequiredWhenAliasesExist(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	resolver := envResolver()
	m := newEnvTestModel(t, resolver, core.TargetRequest{}, status)
	initModel(t, m)
	view := m.View()
	for _, want := range []string{"실행환경 선택", "dev", "prod", "작업할 실행환경 선택", "[q] 종료"} {
		if !strings.Contains(view, want) {
			t.Fatalf("selection view missing %q:\n%s", want, view)
		}
	}
	if status.runs != 0 {
		t.Fatalf("feature ran before an explicit environment selection: %d", status.runs)
	}
	if strings.Contains(view, "> dev") || strings.Contains(view, "> prod") {
		t.Fatalf("a default environment was preselected:\n%s", view)
	}
}

func TestEnvironmentSelectionRequiresAKeyBeforeRunning(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	m := newEnvTestModel(t, envResolver(), core.TargetRequest{}, status)
	initModel(t, m)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Fatalf("enter with no selection returned a command")
	}
	if status.runs != 0 {
		t.Fatalf("enter with no selection ran the feature")
	}
}

func TestEnvironmentSelectionKeyboardChoosesAndRuns(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "본문"}
	resolver := envResolver()
	m := newEnvTestModel(t, resolver, core.TargetRequest{}, status)
	initModel(t, m)

	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = nm.(*Model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))

	if status.runs != 1 {
		t.Fatalf("runs = %d, want 1", status.runs)
	}
	if resolver.lastTarget.Environment != "dev" {
		t.Fatalf("selected environment = %q, want dev", resolver.lastTarget.Environment)
	}
	if !strings.Contains(m.View(), "본문") {
		t.Fatalf("result not shown:\n%s", m.View())
	}
}

func TestEnvironmentSelectionCanChooseLaterEntry(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "본문"}
	resolver := envResolver()
	m := newEnvTestModel(t, resolver, core.TargetRequest{}, status)
	initModel(t, m)
	for i := 0; i < 2; i++ {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = nm.(*Model)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))
	if resolver.lastTarget.Environment != "prod" {
		t.Fatalf("selected environment = %q, want prod", resolver.lastTarget.Environment)
	}
}

func TestQuitFromEnvironmentSelectionRunsNothing(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	m := newEnvTestModel(t, envResolver(), core.TargetRequest{}, status)
	initModel(t, m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	m = nm.(*Model)
	if !isQuit(t, cmd) {
		t.Fatal("q did not quit from the selection screen")
	}
	if status.runs != 0 {
		t.Fatalf("quitting from selection ran the feature: %d", status.runs)
	}
}

func TestExplicitEnvironmentSkipsTheSelectionScreen(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "본문"}
	resolver := envResolver()
	m := newEnvTestModel(t, resolver, core.TargetRequest{Environment: "prod"}, status)
	initModel(t, m)
	if strings.Contains(m.View(), "실행환경 선택") {
		t.Fatalf("explicit --env still prompted:\n%s", m.View())
	}
	if status.runs != 1 {
		t.Fatalf("runs = %d, want 1", status.runs)
	}
	if resolver.lastTarget.Environment != "prod" {
		t.Fatalf("environment = %q", resolver.lastTarget.Environment)
	}
}

func TestNoAliasesRunsThePrimaryFeatureWithoutSelection(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "본문"}
	resolver := &stubEnvResolver{}
	m := newEnvTestModel(t, resolver, core.TargetRequest{}, status)
	initModel(t, m)
	if strings.Contains(m.View(), "실행환경 선택") {
		t.Fatalf("selection screen shown without aliases:\n%s", m.View())
	}
	if status.runs != 1 {
		t.Fatalf("runs = %d, want 1", status.runs)
	}
	if resolver.lastTarget.Environment != "" {
		t.Fatalf("environment changed without aliases: %q", resolver.lastTarget.Environment)
	}
}

func mutatingDescriptor(name string) core.Descriptor {
	d := descriptor(name, false)
	d.ReadOnly = false
	d.RecordsHistory = true
	// A mutating feature belongs to the operate section; the result hold is a
	// property of that section, not of the descriptor's body.
	d.Section = core.SectionOperate
	return d
}

func TestMutatingFeatureConfirmsTargetAndEffectBeforeRunning(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "상태 본문"}
	up := &stubFeature{desc: mutatingDescriptor("up"), body: "시작 본문"}
	m := newTestModel(t, status, up)
	initModel(t, m)

	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("down")})
	m = nm.(*Model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	view := m.View()
	for _, want := range []string{copyOf(msgConfirmTitle), "제목 up", "대상", "범위", "스택 전체", "효과", "요약 up", "변경", "[enter] 실행", "[esc] 취소"} {
		if !strings.Contains(view, want) {
			t.Fatalf("confirmation missing %q:\n%s", want, view)
		}
	}
	if up.runs != 0 {
		t.Fatalf("mutating feature ran before confirmation: %d", up.runs)
	}

	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft}) // the panel starts on cancel
	m = nm.(*Model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))
	if up.runs != 1 {
		t.Fatalf("confirmed feature runs = %d, want 1", up.runs)
	}
	// The run finished, so the screen states completion and waits for Enter.
	if !strings.Contains(m.View(), "완료 · enter 계속") {
		t.Fatalf("the finished screen does not state completion:\n%s", m.View())
	}
	pressKey(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "시작 본문") {
		t.Fatalf("result not shown:\n%s", m.View())
	}
}

func TestConfirmationShowsRequestedTargetAndProjectName(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	up := &stubFeature{desc: mutatingDescriptor("up"), body: "up"}
	reg := core.NewRegistry()
	for _, f := range []core.Feature{status, up} {
		if err := reg.Register(f); err != nil {
			t.Fatal(err)
		}
	}
	engine := core.NewEngine(reg, stubResolver{}, stubPreflight{}, stubState{}, stubClock{})
	engine.CWD = func() (string, error) { return "/cwd", nil }
	engine.NewOperationID = func() string { return "op_tui" }
	m := NewModel(context.Background(), Options{
		Engine: engine, Registry: reg,
		Target: core.TargetRequest{Path: "/work/app", ProjectName: "chosen"},
	})
	initModel(t, m)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("down")})
	m = nm.(*Model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	view := m.View()
	for _, want := range []string{"/work/app", "chosen"} {
		if !strings.Contains(view, want) {
			t.Fatalf("confirmation missing %q:\n%s", want, view)
		}
	}
}

func TestEscapeCancelsConfirmationWithoutRunning(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	up := &stubFeature{desc: mutatingDescriptor("up"), body: "up"}
	m := newTestModel(t, status, up)
	initModel(t, m)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("down")})
	m = nm.(*Model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(*Model)
	if up.runs != 0 {
		t.Fatalf("escaped confirmation ran the feature: %d", up.runs)
	}
	if strings.Contains(m.View(), copyOf(msgConfirmTitle)) {
		t.Fatalf("confirmation still visible:\n%s", m.View())
	}
	if !strings.Contains(m.View(), "body") {
		t.Fatalf("previous result lost:\n%s", m.View())
	}
}

func TestQuitFromConfirmationDoesNotRunFeature(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	up := &stubFeature{desc: mutatingDescriptor("up"), body: "up"}
	for _, key := range []string{"q", "ctrl+c"} {
		m := newTestModel(t, status, up)
		initModel(t, m)
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("down")})
		m = nm.(*Model)
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = nm.(*Model)
		var cmd tea.Cmd
		if key == "q" {
			nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		} else {
			nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
		}
		m = nm.(*Model)
		if !isQuit(t, cmd) {
			t.Fatalf("key %q did not quit from confirmation", key)
		}
		if up.runs != 0 {
			t.Fatalf("key %q ran the feature", key)
		}
	}
}

func TestQuitIsRefusedWhileAMutatingOperationIsRunning(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	up := &stubFeature{desc: mutatingDescriptor("up"), body: "up"}
	m := newTestModel(t, status, up)
	initModel(t, m)
	// Start an operation without executing its command, so the model stays in
	// the loading state while the quit key is handled.
	if cmd := m.begin(up); cmd == nil {
		t.Fatal("begin returned no command")
	}
	for _, key := range []string{"q", "ctrl+c"} {
		var cmd tea.Cmd
		if key == "q" {
			nm, c := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
			m = nm.(*Model)
			cmd = c
		} else {
			nm, c := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
			m = nm.(*Model)
			cmd = c
		}
		if isQuit(t, cmd) {
			t.Fatalf("key %q quit during a mutating operation", key)
		}
		if !strings.Contains(m.View(), "진행 중") {
			t.Fatalf("key %q gave no in-progress explanation:\n%s", key, m.View())
		}
	}
}

func TestReadOnlyStatusStillQuitsWhileLoading(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	m := newTestModel(t, status)
	if cmd := m.begin(status); cmd == nil {
		t.Fatal("begin returned no command")
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	m = nm.(*Model)
	if !isQuit(t, cmd) {
		t.Fatalf("read-only loading screen refused to quit:\n%s", m.View())
	}
}

func TestRefreshOfAMutatingFeatureAlsoConfirms(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	up := &stubFeature{desc: mutatingDescriptor("up"), body: "up"}
	m := newTestModel(t, status, up)
	initModel(t, m)
	// Confirm and run up once.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("down")})
	m = nm.(*Model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft}) // the panel starts on cancel
	m = nm.(*Model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(*Model)
	feed(t, m, execute(t, cmd))
	if up.runs != 1 {
		t.Fatalf("first run = %d", up.runs)
	}
	pressKey(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // leave the held completion
	// r must ask again instead of silently changing the stack.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	m = nm.(*Model)
	if up.runs != 1 {
		t.Fatalf("r reran a mutating feature without confirmation: %d", up.runs)
	}
	if !strings.Contains(m.View(), copyOf(msgConfirmTitle)) {
		t.Fatalf("refresh did not ask for confirmation:\n%s", m.View())
	}
}

func TestCtrlCDuringMutatingOperationRequestsSafeCancellation(t *testing.T) {
	status := &stubFeature{desc: descriptor("status", true), body: "body"}
	up := &stubFeature{desc: mutatingDescriptor("up"), body: "up"}
	m := newTestModel(t, status, up)
	initModel(t, m)
	if cmd := m.begin(up); cmd == nil {
		t.Fatal("begin returned no command")
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	m = nm.(*Model)
	if isQuit(t, cmd) {
		t.Fatal("ctrl+c quit instead of requesting cancellation")
	}
	if m.runCtx == nil || m.runCtx.Err() != context.Canceled {
		t.Fatalf("run context was not canceled: %v", m.runCtx)
	}
	if !strings.Contains(m.View(), "중단 요청됨") {
		t.Fatalf("no cancellation notice:\n%s", m.View())
	}
	// The engine reports the canceled result; the screen must show it.
	nm, _ = m.Update(resultMsg{res: core.Result{
		SchemaVersion: core.SchemaVersion,
		Action:        "up",
		Outcome:       core.OutcomeCanceled,
		Diagnostics: []core.Diagnostic{{
			Category: core.CategoryCanceled, Severity: core.SeverityWarning,
			Message: "작업이 중단되었음. 이미 완료된 단계의 효과는 남아 있을 수 있음.",
		}},
	}})
	m = nm.(*Model)
	if !strings.Contains(m.View(), "작업 중단") || !strings.Contains(m.View(), "남아 있을 수") {
		t.Fatalf("canceled result not shown:\n%s", m.View())
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	m = nm.(*Model)
	if !isQuit(t, cmd) {
		t.Fatal("q did not quit after the canceled result")
	}
}

type panicVerifyFeature struct {
	*stubFeature
}

func (f *panicVerifyFeature) Verify(context.Context, core.Invocation, any) error {
	panic("verifier exploded")
}

// A panicking verifier must be reported as a failed result, never crash the
// TUI process.
func TestVerifierPanicRendersFailureInsteadOfCrashing(t *testing.T) {
	feature := &panicVerifyFeature{stubFeature: &stubFeature{
		desc: descriptor("status", true),
		body: "상태 본문",
	}}
	m := newTestModel(t, feature)
	initModel(t, m)

	if m.result == nil {
		t.Fatal("panicking verifier produced no result")
	}
	if m.result.Outcome != core.OutcomeFailure {
		t.Fatalf("outcome = %q, want failure", m.result.Outcome)
	}
	found := false
	for _, d := range m.result.Diagnostics {
		if d.Category == core.CategoryInternal {
			found = true
		}
	}
	if !found {
		t.Fatalf("diagnostics = %+v, want internal_error", m.result.Diagnostics)
	}
	if m.result.Data != nil {
		t.Fatalf("data = %#v on failure, want omitted", m.result.Data)
	}
	if !strings.Contains(m.View(), "작업 실패") {
		t.Fatalf("failure screen not rendered:\n%s", m.View())
	}
}
