// Package tui renders the interactive screen. It is assembled entirely from
// the feature registry and invokes features only through the common engine.
package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
	"github.com/rootmyself/dcraft/internal/stack"
	"github.com/rootmyself/dcraft/internal/stack/present"
	"github.com/rootmyself/dcraft/internal/ui/tui/visual"
)

// Options are the shared TUI dependencies.
type Options struct {
	Engine   *core.Engine
	Registry *core.Registry
	Target   core.TargetRequest
	// Theme overrides theme detection. It exists for tests and for a future
	// caller that has already resolved the terminal profile; nil means the
	// TUI resolves it once from the environment.
	Theme *visual.Theme
	// SpinnerInterval overrides the working animation cadence. Tests inject a
	// short interval and drive the tick deterministically; production keeps the
	// default.
	SpinnerInterval time.Duration
	// MarqueeInterval overrides the sidebar animation cadence.
	MarqueeInterval time.Duration
	// MarqueeTick schedules a tick; nil uses Bubble Tea's timer.
	MarqueeTick func(time.Duration, func(time.Time) tea.Msg) tea.Cmd
	// MouseNow supplies the clock used to detect double clicks.
	MouseNow func() time.Time
	// Catalog is the one mutable catalog the process resolved. The TUI resolves
	// every label through it, so a language switch shows on the next render.
	// Nil uses the engine's catalog and then a Korean one, which keeps a
	// directly assembled model working.
	Catalog *i18n.Catalog
}

// Run starts the interactive program. Normal quit (q or ctrl+c) does not touch
// services. Mutating features ask for confirmation first; ctrl+c during a
// mutating operation requests safe cancellation and keeps the screen for the
// canceled result.
func Run(ctx context.Context, opts Options) error {
	m := NewModel(ctx, opts)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion(), tea.WithContext(ctx))
	_, err := p.Run()
	return err
}

type phase int

const (
	phaseNoPrimary phase = iota
	phaseLoadingEnvironments
	phaseSelectingEnvironment
	phaseLoadingServices
	phaseSelectingServices
	phaseLoading
	phasePlanning
	phaseConfirm
	phaseLoadingInputs
	phaseForm
	phaseWizardLoading
	phaseWizardStep
	phaseWizardPreview
	phaseReady
)

// envScreen is why the environment list is open. The two openings share one row
// list but not one title or one outcome: the startup screen picks the target the
// session starts on, and the menu entry switches the current one.
type envScreen int

const (
	// envScreenStartup is the opening selection when no active alias applies.
	envScreenStartup envScreen = iota
	// envScreenSwitch is the menu entry's switch list.
	envScreenSwitch
)

// Confirmation buttons are fixed positions in the panel's pinned row. The
// default focus is cancel: one Enter must never approve a stack change.
const (
	confirmButtonApprove = 0
	confirmButtonCancel  = 1
)

// Model is the Bubble Tea model. It is exported for behavior tests.
type Model struct {
	ctx      context.Context
	engine   *core.Engine
	registry *core.Registry
	target   core.TargetRequest
	// catalog is the one mutable catalog the process resolved; every label the
	// model renders is resolved through it in the active language.
	catalog *i18n.Catalog
	// words is the visual vocabulary resolved once per frame. The catalog can
	// switch between frames, so it is rebuilt in View, never cached across one.
	words visual.Words
	// resultCat caches the catalog of a finished result's own language. A
	// displayed result must not be retranslated by a later language switch, so
	// the render resolves through Result.Locale instead of the active catalog.
	resultCat    *i18n.Catalog
	resultLocale string

	features []core.Feature
	primary  core.Feature
	active   core.Feature
	selected int

	// filter narrows the menu by title or summary and filtering is true while
	// "/" has the keyboard. navExpanded is the single-column menu's tab state:
	// it changes the one-row summary, never the row count.
	filter      string
	filtering   bool
	navExpanded bool

	envs        []core.Environment
	envSelected int
	// envScreen is why the environment list is open. It decides the title and
	// what confirming a row does.
	envScreen envScreen
	// envNotice is the one line shown above the environment list, for a saved
	// active alias that could not be used and for an environment screen that
	// had nothing to open.
	envNotice string
	// envCreated is the alias a successful wizard apply issued; the reload
	// selects it and the run starts on it.
	envCreated string
	// envNotices are the one-time completions of an environment change. They
	// are drawn under the result and cleared by the next key or run.
	envNotices []string

	phase        phase
	result       *core.Result
	currentStage *core.Stage
	// stages is every stage the engine reported this run, in report order,
	// with a repeated name replacing its earlier snapshot. planStages is the
	// sequence the phase is expected to pass through, so the timeline can mark
	// the stages that are still ahead. Both are cleared when a new run starts.
	stages     []core.Stage
	planStages []core.Stage
	events     chan core.Stage
	pending    core.Feature
	notice     string
	runCtx     context.Context
	runCancel  context.CancelFunc
	width      int
	height     int

	// spinnerFrame and spinnerInterval drive the working animation. The frame
	// is an index into the theme's spin glyphs; the interval is injected so a
	// test can advance the animation without waiting on a wall clock.
	spinnerFrame    int
	spinnerInterval time.Duration
	marquee         marqueeState
	marqueeInterval time.Duration
	marqueeTick     func(time.Duration, func(time.Time) tea.Msg) tea.Cmd
	mouseNow        func() time.Time
	mouseTarget     string
	mouseAt         time.Time

	// theme is resolved once in NewModel and injected into every renderer.
	// facts holds the last observed header values; neither is a global and
	// nothing re-reads the environment during a redraw.
	theme visual.Theme
	facts visual.Facts
	// stackRunning reports the last observation that at least one service was
	// running. It is the TUI's own reading of the snapshot it drew, used to warn
	// a guided flow that the folder is not a blank slate; it is never a Docker
	// query of its own.
	stackRunning bool

	// The body scrolls: body is the viewport over the scrollable rows, and
	// detailOpen switches the result body to the full-value view. The detail's
	// own position is kept separately so closing it returns to the table.
	body         visual.Viewport
	detailOpen   bool
	detailScroll visual.Viewport
	// resultDismissed hides a result sheet so the menu is reachable again. A
	// long result owns the screen while it scrolls; esc puts it away without
	// discarding the value (r re-reads, any feature reruns).
	resultDismissed bool

	// helpOpen is the "?" keymap panel; confirmScroll is the open panel's
	// first visible row. Both are screen state, never persisted: a new flow
	// starts at the top.
	helpOpen      bool
	confirmScroll int
	// confirmButton is the focused button of an open confirmation panel. It
	// starts on cancel so Enter never approves a destructive action by
	// accident, and the arrow keys move it.
	confirmButton int
	// discardOpen is the sidebar-click confirmation. It is a one-decision
	// panel: accept discards the collected answers and navigates, cancel
	// returns to the screen with every answer intact. pendingNav is the feature
	// the click asked for.
	discardOpen bool
	pendingNav  int

	// pendingApproval and planText hold the generic confirmation state. Any
	// approval-gated feature that implements core.Planner reuses this screen;
	// no feature-specific branch is added here. pendingApprovals carries every
	// independent approval one plan needs (for example a feature approval and
	// script_trust).
	pendingApproval  core.ApprovalKind
	pendingApprovals []core.ApprovalKind
	approvedHooks    []core.HookEntry
	planText         string
	planFingerprint  string

	// req carries the feature input collected from the interactive form. A
	// feature that implements core.InputProvider fills it before running; the
	// CLI never uses this path.
	req core.Request
	// Service scope selection is generic: any feature whose descriptor
	// declares SupportsServices and that does not collect its own input sees
	// the same read-only list before its normal plan/confirm/run path.
	serviceFeature core.Feature
	serviceOptions []core.ServiceStatus
	serviceCursor  int
	serviceChecked []bool
	serviceWhole   bool
	// serviceScope is how the current scope screen behaves: most features keep
	// the whole-stack row, and a feature that needs a named service demands a
	// selection instead.
	serviceScope scopeMode
	// serviceCap caps how many services the screen may collect. Zero means no
	// cap.
	serviceCap int
	// live is non-nil while a feature attaches to a running process. The TUI
	// renders its output and forwards keys for core.LiveAttach.
	live   *liveState
	liveCh chan struct{}
	// liveTop is the first visible output row and liveFollow keeps the window
	// on the tail. The header above the output is fixed and never scrolls, so
	// the service, instance, command and the "still running" state stay
	// readable while the reader walks back through the log.
	liveTop    int
	liveFollow bool
	// progress is the opt-in output of a long `up` run. It is cleared when the
	// run completes: there is no post-run log panel.
	progress       *progressState
	progressCh     chan struct{}
	progressTop    int
	progressFollow bool
	// heldResult is a successful result waiting for the reader: the progress
	// screen stays as it finished, with the run's own log still readable, until
	// Enter opens the result. A failure is shown at once, because the cause is
	// what the reader needs next.
	heldResult *core.Result
	// progressDone reports that the run finished and its log is being kept for
	// the reader instead of being replaced by the result screen.
	progressDone bool
	// pendingEnvAlias and pendingEnvRemoval remember an environment change that
	// arrived with a held result, so releasing the hold can finish the same
	// destination the run would have reached directly.
	pendingEnvAlias   string
	pendingEnvRemoval string
	// lastLive keeps the tail of the last live output so the management view
	// still shows what the process printed after the screen closes.
	lastLive []string
	form     *formState
	// Wizard state is generic: the feature supplies the steps and the effect
	// preview, the TUI only collects answers with the keyboard.
	wizardFeature    core.Feature
	wizardSpec       core.WizardSpec
	wizardStep       int
	wizardChoice     int
	wizardInput      string
	wizardItems      []string
	wizardEditing    bool
	wizardAnswers    map[string]string
	wizardChecked    map[string]bool
	wizardPreview    string
	wizardPreviewErr error
	// wizardNotice is guidance about the answer being typed (an empty
	// required value). It is drawn inline under that field, not as a
	// screen-level notice: the problem must stay next to the value to fix.
	wizardNotice     string
	wizardAwaiting   bool
	wizardApplying   bool
	wizardCanceled   bool
	wizardReturnRes  *core.Result
	wizardReturnFeat core.Feature
}

// NewModel builds the initial screen without running anything.
func NewModel(ctx context.Context, opts Options) *Model {
	if ctx == nil {
		ctx = context.Background()
	}
	catalog := opts.Catalog
	if catalog == nil && opts.Engine != nil {
		catalog = opts.Engine.Catalog
	}
	if catalog == nil {
		catalog = i18n.MustNew()
	}
	m := &Model{
		ctx: ctx, engine: opts.Engine, registry: opts.Registry, target: opts.Target, envSelected: -1,
		catalog: catalog,
		words:   visual.ResolveWords(catalog),
		theme:   resolveTheme(nil, opts.Theme),
		facts:   initialFacts(opts.Target),
	}
	m.spinnerInterval = opts.SpinnerInterval
	m.marqueeInterval = opts.MarqueeInterval
	m.marqueeTick = opts.MarqueeTick
	m.mouseNow = opts.MouseNow
	if m.mouseNow == nil {
		m.mouseNow = time.Now
	}
	if m.marqueeTick == nil {
		m.marqueeTick = tea.Tick
	}
	if m.marqueeInterval <= 0 {
		m.marqueeInterval = defaultMarqueeInterval
	}
	if m.spinnerInterval <= 0 {
		m.spinnerInterval = defaultSpinnerInterval
	}
	m.req = core.Request{Target: opts.Target}
	if opts.Registry != nil {
		m.features = opts.Registry.All()
		if primary, ok := opts.Registry.Primary(); ok {
			m.primary = primary
			m.active = primary
		}
	}
	if m.primary == nil {
		m.phase = phaseNoPrimary
		return m
	}
	// The cursor follows the primary feature, never registration order: the
	// screen opening on the primary entry is what the menu says is running. It
	// is set before any startup screen can return early, so the first menu frame
	// always marks the feature whose result is about to arrive.
	m.selected = m.primaryMenuIndex()
	if opts.Engine != nil && opts.Target.Environment == "" && opts.Engine.SupportsEnvironments() {
		m.phase = phaseLoadingEnvironments
		return m
	}
	m.phase = phaseLoading
	m.events = make(chan core.Stage, 64)
	return m
}

type resultMsg struct{ res core.Result }

type stageMsg struct{ stage core.Stage }

type planMsg struct{ report core.PlanReport }

type inputsMsg struct {
	feature core.Feature
	report  core.InputsReport
}

type liveTickMsg struct{}

type progressTickMsg struct{}

type environmentListMsg struct {
	envs []core.Environment
	err  error
	// active is the alias the project recorded as active. It is read in the
	// same pass as the list so the startup screen can start on it directly.
	active core.EnvironmentActive
	// startup marks the one list read that opens the session. Only that read
	// consults the recorded alias; the switch list and a post-wizard reload
	// always show the list.
	startup bool
}

type servicesMsg struct {
	feature core.Feature
	report  core.ServicesReport
}

func (m *Model) Init() tea.Cmd {
	switch m.phase {
	case phaseLoadingEnvironments:
		return m.listEnvironmentsCmd()
	case phaseLoading:
		return m.start(m.active)
	default:
		return nil
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if tick, ok := msg.(marqueeTickMsg); ok {
		m.advanceMarquee(tick)
		return m, m.scheduleMarquee()
	}
	model, cmd := m.update(msg)
	next := m.scheduleMarquee()
	if cmd == nil {
		return model, next
	}
	if next == nil {
		return model, cmd
	}
	return model, tea.Batch(cmd, next)
}

func (m *Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		return m, m.updateMouse(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// The child's grid is the body band, so a resize must reach it: a
		// full-screen child that keeps the old size draws outside its region.
		m.resizeLive()
		return m, nil
	case stageMsg:
		st := msg.stage
		m.currentStage = &st
		m.observeStage(st)
		if m.phase == phaseLoading || m.phase == phasePlanning {
			return m, waitStageCmd(m.events)
		}
		return m, nil
	case spinnerTickMsg:
		return m, m.spinOneFrame()
	case planMsg:
		m.currentStage = nil
		// The plan's own stages are what the confirmation screen continues
		// from: the same timeline shape, with the run's remaining stages still
		// marked as pending. A failed plan makes no promise about a run.
		m.stages = append([]core.Stage{}, msg.report.Stages...)
		m.planStages = nil
		if msg.report.Failed() {
			res := msg.report.Result()
			m.result = &res
			m.phase = phaseReady
			return m, nil
		}
		if m.active != nil {
			m.setPlan(runPending(core.PlannedStages(m.active, m.catalog), msg.report))
		}
		m.observeTarget(msg.report.Target)
		m.observeTools(msg.report.Tools)
		m.planText = msg.report.Text
		m.planFingerprint = msg.report.Fingerprint
		m.approvedHooks = append([]core.HookEntry{}, msg.report.Hooks...)
		required := append([]core.ApprovalKind{}, msg.report.RequiredApprovals...)
		if m.active != nil {
			if own := m.active.Descriptor().Approval; own != core.ApprovalNone {
				required = append(required, own)
			}
		}
		required = uniqueApprovalKinds(required)
		if len(required) > 0 {
			m.pendingApprovals = required
			m.pendingApproval = required[0]
		} else {
			// Ordinary update: the plan is the preview; one deliberate
			// confirmation runs it without an extra approval kind.
			m.pending = m.active
		}
		m.phase = phaseConfirm
		m.confirmScroll = 0
		m.confirmButton = confirmButtonCancel
		return m, nil
	case environmentListMsg:
		if m.phase != phaseLoadingEnvironments {
			return m, nil
		}
		if m.envCreated != "" {
			if msg.err == nil {
				m.envs = msg.envs
			} else {
				m.notice = m.text(msgEnvReloadFailed, msg.err.Error())
			}
			m.target.Environment = m.envCreated
			m.facts.Environment = m.envCreated
			m.envCreated = ""
			m.phase = phaseReady
			return m, nil
		}
		if msg.startup && msg.err == nil && msg.active.Name != "" && !msg.active.Invalid {
			// A recorded alias the project still registers starts the session
			// directly: the reader already made this choice once.
			m.target.Environment = msg.active.Name
			m.facts.Environment = msg.active.Name
			return m, m.start(m.primary)
		}
		if msg.startup && msg.err == nil && msg.active.Name != "" {
			// The value no longer names a usable alias. It is stated above the
			// list and left in the file: this screen does not edit a value the
			// reader has not chosen again.
			m.envNotice = m.text(msgEnvActiveInvalid, msg.active.Name)
		}
		if msg.err != nil {
			m.envNotice = ""
			if m.envScreen == envScreenSwitch {
				m.phase = phaseReady
				m.notice = m.text(msgEnvSwitchFailed)
				return m, nil
			}
			return m, m.start(m.primary)
		}
		if m.envScreen == envScreenSwitch {
			if len(msg.envs) == 0 {
				// Nothing to switch to: the menu states the next action
				// instead of opening an empty list.
				m.phase = phaseReady
				m.notice = m.text(msgEnvSwitchEmpty)
				return m, nil
			}
			m.envs = msg.envs
			m.envSelected = m.currentEnvironmentIndex()
			m.phase = phaseSelectingEnvironment
			return m, nil
		}
		m.envs = msg.envs
		m.envSelected = -1
		if len(msg.envs) == 0 {
			// No alias exists, so there is nothing to choose: the primary
			// screen starts on the standard Compose inputs.
			return m, m.start(m.primary)
		}
		m.phase = phaseSelectingEnvironment
		return m, nil
	case servicesMsg:
		if m.phase != phaseLoadingServices || m.serviceFeature == nil {
			return m, nil
		}
		if msg.feature == nil || msg.feature.Descriptor().Name != m.serviceFeature.Descriptor().Name {
			return m, nil
		}
		if msg.report.Failed() {
			// A service list that cannot be read is a failure, not an empty
			// stack. Nothing runs and no confirmation is offered.
			res := msg.report.Result()
			m.active = msg.feature
			m.result = &res
			m.phase = phaseReady
			m.resetServiceSelection()
			return m, nil
		}
		m.observeTarget(msg.report.Target)
		m.observeTools(msg.report.Tools)
		m.observeServices(msg.report.Services)
		m.serviceOptions = append([]core.ServiceStatus{}, msg.report.Services...)
		m.serviceChecked = make([]bool, len(m.serviceOptions))
		m.serviceCursor = 0
		m.serviceWhole = true
		m.phase = phaseSelectingServices
		return m, nil
	case inputsMsg:
		if m.phase != phaseLoadingInputs {
			return m, nil
		}
		if msg.report.Failed() {
			res := msg.report.Result()
			m.result = &res
			m.phase = phaseReady
			return m, nil
		}
		m.observeTarget(msg.report.Target)
		m.observeTools(msg.report.Tools)
		if len(msg.report.Fields) == 0 {
			return m, m.begin(msg.feature)
		}
		m.form = newFormState(msg.feature, msg.report.Fields, m.req)
		m.phase = phaseForm
		return m, nil
	case liveTickMsg:
		if m.live == nil {
			return m, nil
		}
		return m, waitLiveCmd(m.liveCh)
	case progressTickMsg:
		if m.progress == nil {
			return m, nil
		}
		return m, waitProgressCmd(m.progressCh)
	case resultMsg:
		if m.wizardCanceled {
			// A canceled wizard step run may deliver its result after the
			// user already returned to the previous screen.
			m.wizardCanceled = false
			return m, nil
		}
		res := msg.res
		// A finished run normally reports the language still in effect. A
		// language save is the one run that swaps it before the result lands:
		// the new frame is drawn in the new language, while the result keeps
		// the locale it recorded. That switch refreshes cached words and must
		// not reset the reader's place.
		switched := res.Locale != "" && res.Locale != string(m.catalog.Active())
		m.currentStage = nil
		// A result ends the run, so the timeline stops animating. The reported
		// stages come from the result itself; a failed or canceled run keeps
		// the stages that never ran so their absence is visible next to the
		// diagnostics.
		m.stages = append([]core.Stage{}, res.Stages...)
		if res.Outcome == core.OutcomeSuccess {
			m.planStages = nil
		}
		m.observeTarget(res.Target)
		m.observeTools(res.Tools)
		m.observeResultRunning(res)
		if m.runCancel != nil {
			m.runCancel()
			m.runCancel = nil
			m.runCtx = nil
		}
		// The running log belongs to the run. It is dropped before the result
		// is drawn, so no stale pane competes with the result document.
		held := !m.wizardAwaiting && m.holdCompletion(res)
		if !held {
			m.closeProgress()
		}
		if m.wizardAwaiting {
			m.wizardAwaiting = false
			m.beginWizardSteps(res)
			return m, nil
		}
		created := ""
		removedAlias := ""
		if m.wizardApplying && res.Outcome == core.OutcomeSuccess && m.wizardSpec.EnvironmentAnswer != "" {
			if action := strings.TrimSpace(m.wizardAnswers["action"]); action == "remove" {
				removedAlias = strings.TrimSpace(m.wizardAnswers[m.wizardSpec.EnvironmentAnswer])
			} else {
				created = strings.TrimSpace(m.wizardAnswers[m.wizardSpec.EnvironmentAnswer])
			}
		}
		if m.wizardApplying {
			m.wizardApplying = false
			m.wizardFeature = nil
			m.wizardSpec = core.WizardSpec{}
			m.wizardAnswers = nil
			m.wizardPreview = ""
			m.wizardPreviewErr = nil
		}
		if held {
			// The success report waits for Enter. The screen keeps the finished
			// progress log, so the run's own output is still there when the
			// reader decides to look at the result.
			if created != "" {
				m.heldResult = &res
				m.pendingEnvAlias = created
				return m, nil
			}
			if removedAlias != "" {
				m.heldResult = &res
				m.pendingEnvRemoval = removedAlias
				return m, nil
			}
			return m, nil
		}
		m.result = &res
		m.phase = phaseReady
		m.notice = ""
		m.resultDismissed = false
		if switched {
			m.noteLanguageSwitch()
			m.detailOpen = false
			m.detailScroll = visual.Viewport{}
		} else {
			m.resetScrollState()
		}
		if m.live != nil {
			if res.Outcome == core.OutcomeCanceled {
				m.notice = m.text(msgLiveStopped)
			}
			// A detach already kept the screen; a run that ended on its own
			// keeps it here, before the view is released.
			m.lastLive = tailOrKeep(m.captureLiveTail(), m.lastLive)
			m.closeLive()
		}
		// An alias change is the same destination as a switch: the alias becomes
		// active, the project config records it, and the primary screen reopens
		// on it. A removal clears the record so the project returns to the
		// standard Compose inputs.
		if created != "" {
			return m, m.activateCreatedEnvironment(created)
		}
		if removedAlias != "" {
			return m, m.clearRemovedEnvironment(removedAlias)
		}
		return m, nil
	case tea.KeyMsg:
		// A completion notice lives until the next key: it described the change
		// that just happened, and the first action afterwards starts a new
		// screen state.
		if len(m.envNotices) > 0 {
			m.envNotices = nil
		}
		// The help panel is the outermost layer: while it is open it owns
		// every key, and closing it runs nothing.
		if m.helpOpen {
			return m, m.updateHelpKey(msg)
		}
		// The sidebar-click confirmation is a one-decision panel: it owns the
		// keys so esc keeps the answers and enter is the only accept.
		if m.discardOpen {
			return m.updateDiscardKey(msg)
		}
		// The filter owns the keyboard while "/" is active: q and r are text,
		// not commands, so a search can contain any letter.
		if m.filtering {
			return m, m.updateFilterKey(msg)
		}
		if m.form != nil {
			return m.updateFormKey(msg)
		}
		if m.live != nil {
			return m.updateLiveKey(msg)
		}
		if m.updateProgressKey(msg) {
			return m, nil
		}
		if m.progressDone {
			// The run finished and its log is on screen. Enter opens the report;
			// q ends the session without it. No other key has a meaning here.
			switch msg.String() {
			case "enter":
				return m.releaseHeldResult()
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}
		// Body scrolling runs before the phase handlers: PgUp/PgDn, Home/End
		// and g/G have no other meaning on a result screen. The detail view
		// owns every key while it is open, so esc/d close it instead of
		// clearing the screen.
		if m.detailOpen {
			return m, m.detailKey(msg)
		}
		if handled, cmd := m.scrollKey(msg); handled {
			return m, cmd
		}
		if m.phase == phaseSelectingServices {
			return m.updateServiceKey(msg)
		}
		if m.phase == phaseConfirm {
			if msg.String() == "?" {
				m.openHelp()
				return m, nil
			}
			return m.updateConfirmKey(msg)
		}
		switch msg.String() {
		case "q":
			if m.wizardTextInput() {
				// A typed value may legitimately contain q; the wizard
				// handler below receives it.
				break
			}
			if m.phase == phaseLoading && m.active != nil && !m.active.Descriptor().ReadOnly {
				// A mutating Compose process is still running. Quitting here
				// would orphan a hidden change; say so instead of hiding it.
				m.notice = m.text(msgBusyQuit)
				return m, nil
			}
			return m, tea.Quit
		case "ctrl+c":
			if m.phase == phaseLoading && m.active != nil && !m.active.Descriptor().ReadOnly {
				// Safe interruption: stop the external process, keep the
				// screen open so the canceled result and partial effects are
				// reported. A later q quits.
				if m.runCancel != nil {
					m.runCancel()
					m.runCancel = nil
				}
				m.notice = m.text(msgCanceling)
				return m, nil
			}
			return m, tea.Quit
		case "esc":
			if m.phase == phaseSelectingEnvironment {
				m.phase = phaseReady
				m.envNotice = ""
				return m, nil
			}
			if m.isWizardPhase() {
				if m.phase == phaseWizardStep && m.wizardEditing {
					m.wizardEditing = false
					m.wizardInput = ""
					m.wizardNotice = ""
					return m, nil
				}
				m.cancelWizard()
				return m, nil
			}
			if m.navMenuVisible() && m.filter != "" {
				// esc clears the filter: the whole registry comes back and the
				// cursor stays on the same feature when it is still visible.
				m.filter = ""
				m.filtering = false
				m.keepSelectionVisible()
			}
			// A result sheet that covers the menu is put away, not acted on:
			// nothing was selected, so nothing must run. A short result that
			// leaves the menu visible keeps its previous behaviour (esc is a
			// no-op), so an accidental key does not blank the screen.
			if m.phase == phaseReady && m.result != nil && !m.resultDismissed && m.resultScrolls() {
				m.resultDismissed = true
				m.body = visual.Viewport{}
			}
			return m, nil
		}
		if m.navMenuVisible() {
			switch msg.String() {
			case "/":
				m.filtering = true
				return m, nil
			case "tab", "shift+tab":
				// The single-column summary expands in place. It is one row
				// either way, so the content keeps its height. Only the
				// medium layout has that row; elsewhere tab has no meaning
				// and must not pretend it did something.
				if m.layoutMode() == visual.ModeMedium {
					m.navExpanded = !m.navExpanded
				}
				return m, nil
			}
		}
		if m.isWizardPhase() {
			return m, m.updateWizard(msg)
		}
		if m.phase == phaseSelectingEnvironment {
			switch msg.String() {
			case "?":
				m.openHelp()
				return m, nil
			case "up", "k":
				if len(m.envs) > 0 {
					if m.envSelected <= 0 {
						m.envSelected = len(m.envs) - 1
					} else {
						m.envSelected--
					}
				}
			case "down", "j":
				if len(m.envs) > 0 {
					m.envSelected = (m.envSelected + 1) % len(m.envs)
				}
			case "pgup":
				m.envSelected = max(0, m.envSelected-max(1, m.currentViewport().Visible()))
			case "pgdown":
				m.envSelected = min(len(m.envs)-1, max(0, m.envSelected)+max(1, m.currentViewport().Visible()))
			case "home", "g":
				m.envSelected = 0
			case "end", "G":
				m.envSelected = len(m.envs) - 1
			case "enter":
				return m, m.chooseEnvironment()
			}
			return m, nil
		}
		switch msg.String() {
		case "?":
			// Help is available on every screen that advertises it. It only
			// shows the current screen's keys and closes with esc; it never
			// runs anything.
			m.openHelp()
			return m, nil
		case "d":
			if m.phase == phaseReady && m.hasDetail() {
				m.openDetail()
				return m, nil
			}
			return m, nil
		case "r":
			if m.phase != phaseReady {
				return m, nil
			}
			if m.resultDismissed && m.result != nil {
				m.resultDismissed = false
				return m, nil
			}
			// Refresh follows the selected menu entry: switching an environment
			// is a screen, so r reopens that list instead of running the
			// feature behind it.
			return m, m.startSelected()
		case "up", "k":
			if m.navMenuVisible() {
				if m.selectionVisible() {
					m.moveSelection(-1)
				} else if m.resultScrolls() {
					m.applyScroll(func(v *visual.Viewport) { v.Move(-1) })
				}
			}
			return m, nil
		case "down", "j":
			if m.navMenuVisible() {
				if m.selectionVisible() {
					m.moveSelection(1)
				} else if m.resultScrolls() {
					m.applyScroll(func(v *visual.Viewport) { v.Move(1) })
				}
			}
			return m, nil
		case "enter":
			// While the result sheet covers the menu, or a filter has hidden
			// the navigation, the highlighted feature is not visible; running
			// it would act on an unseen selection.
			if m.selectionVisible() {
				return m, m.startSelected()
			}
			return m, nil
		}
	}
	return m, nil
}

// chooseEnvironment is Enter on an environment row. The screen's reason decides
// the outcome: the startup screen starts the primary feature on the chosen
// target, and the switch list only changes the target and reopens the primary
// screen so the switch is never a blank body.
func (m *Model) chooseEnvironment() tea.Cmd {
	if m.envSelected < 0 || m.envSelected >= len(m.envs) {
		return nil
	}
	chosen := m.envs[m.envSelected].Name
	if m.envScreen == envScreenSwitch {
		return m.switchEnvironment(chosen)
	}
	return m.startWithEnvironment(chosen)
}

// currentEnvironmentIndex is the row of the target's environment, or -1 when the
// target has none. The switch list opens on the current one so the reader sees
// where they are before moving.
func (m *Model) currentEnvironmentIndex() int {
	for i, env := range m.envs {
		if env.Name == m.target.Environment {
			return i
		}
	}
	return -1
}

// switchEnvironment moves the target to name, records it as the active alias and
// reopens the primary screen. A failure to record the alias never undoes the
// switch: the target already moved, so the reader keeps it and is told the alias
// did not stick.
func (m *Model) switchEnvironment(name string) tea.Cmd {
	m.envNotice = ""
	if name == m.target.Environment {
		m.phase = phaseReady
		m.notice = m.text(msgEnvAlreadyCurrent, name)
		return nil
	}
	m.target.Environment = name
	m.facts.Environment = name
	m.result = nil
	m.resultDismissed = false
	m.resetScrollState()
	notices := []string{m.text(msgEnvSwitched, name)}
	if err := m.saveActiveEnvironment(name); err != nil {
		notices = append(notices, m.text(msgEnvActiveSaveFailed))
	}
	return m.finishEnvironmentChange(notices)
}

// activateCreatedEnvironment adopts the alias a successful apply issued: it
// becomes the target, the project config records it as active, and the primary
// screen reopens on it. The wizard itself only creates the alias; activating it
// uses the same path as a switch.
func (m *Model) activateCreatedEnvironment(name string) tea.Cmd {
	m.target.Environment = name
	m.facts.Environment = name
	m.result = nil
	m.resultDismissed = false
	m.resetScrollState()
	notices := []string{m.text(msgEnvCreatedNotice, name)}
	if err := m.saveActiveEnvironment(name); err != nil {
		notices = append(notices, m.text(msgEnvActiveSaveFailed))
	}
	return m.finishEnvironmentChange(notices)
}

// clearRemovedEnvironment handles the removal of an alias. Removing the active
// one clears the record and returns the project to the standard Compose inputs,
// because a target naming a removed alias would fail on the next run.
func (m *Model) clearRemovedEnvironment(name string) tea.Cmd {
	notices := []string{m.text(msgEnvRemovedNotice, name)}
	if m.target.Environment == name {
		m.target.Environment = ""
		m.facts.Environment = ""
	}
	if err := m.saveActiveEnvironment(m.target.Environment); err != nil {
		notices = append(notices, m.text(msgEnvActiveSaveFailed))
	}
	m.result = nil
	m.resultDismissed = false
	m.resetScrollState()
	return m.finishEnvironmentChange(notices)
}

// saveActiveEnvironment records the chosen alias so the next session opens on it.
// The engine writes the project config through the resolver's own layer; the TUI
// never touches the file. A resolver without the capability is not an error,
// just a choice that does not persist.
func (m *Model) saveActiveEnvironment(name string) error {
	if m.engine == nil {
		return nil
	}
	_, err := m.engine.SetActiveEnvironment(m.ctx, m.target, name)
	return err
}

// startWithEnvironment is the startup screen's confirm: it starts the primary
// feature on the chosen target and records the choice so the next session opens
// on it.
func (m *Model) startWithEnvironment(name string) tea.Cmd {
	m.target.Environment = name
	m.facts.Environment = name
	if err := m.saveActiveEnvironment(name); err != nil {
		m.notice = m.text(msgEnvActiveSaveFailed)
	} else {
		m.envNotice = ""
	}
	return m.start(m.primary)
}

// finishEnvironmentChange shows the completed notices and reopens the primary
// screen when it is safe to run on its own. A mutating primary would ask for a
// confirmation or open a wizard, so an environment change never launches it by
// itself.
func (m *Model) finishEnvironmentChange(notices []string) tea.Cmd {
	m.envNotices = notices
	m.selected = m.primaryMenuIndex()
	m.phase = phaseReady
	if m.primary == nil || !m.primary.Descriptor().ReadOnly {
		return nil
	}
	return m.start(m.primary)
}

// startSelected opens the menu entry the cursor points at.
func (m *Model) startSelected() tea.Cmd {
	entry, ok := m.selectedMenu()
	if !ok {
		return nil
	}
	return m.startMenu(entry.menu)
}

// startMenu opens one menu entry. A switch entry opens the list instead of
// running the feature behind it.
func (m *Model) startMenu(menu core.Menu) tea.Cmd {
	if menu.Entry.Kind == core.MenuSwitchEnvironment {
		return m.openEnvironmentSwitch()
	}
	return m.start(menu.Feature)
}

// openEnvironmentSwitch opens the switch list from the menu.
func (m *Model) openEnvironmentSwitch() tea.Cmd {
	m.envScreen = envScreenSwitch
	m.envNotice = ""
	m.envSelected = -1
	m.phase = phaseLoadingEnvironments
	return m.listEnvironmentsCmd()
}

// primaryMenuIndex is the navigation index of the primary feature's first entry.
func (m *Model) primaryMenuIndex() int {
	if m.primary == nil {
		return -1
	}
	return m.menuIndexForFeature(m.primary.Descriptor().Name)
}

func (m *Model) listEnvironmentsCmd() tea.Cmd {
	engine := m.engine
	ctx := m.ctx
	req := m.target
	// Only the startup read consults the recorded alias. The switch list and
	// the post-wizard reload always show the list.
	startup := m.envScreen == envScreenStartup && m.phase == phaseLoadingEnvironments && m.envCreated == ""
	return func() tea.Msg {
		envs, _, err := engine.Environments(ctx, req)
		msg := environmentListMsg{envs: envs, err: err, startup: startup}
		if startup && err == nil {
			msg.active, _ = engine.ActiveEnvironment(ctx, req)
		}
		return msg
	}
}

// plansBeforeRun reports whether a feature can describe its planned work
// before it runs. Such a feature sees a read-only plan first: approval-gated
// features collect their independent approval on that screen, and an ordinary
// update simply confirms the same target and planned work once.
func plansBeforeRun(f core.Feature) bool {
	if f == nil {
		return false
	}
	if f.Descriptor().Hooks != core.HookNone {
		// up/update need the hook plan and the independent script_trust
		// decision before anything runs, even when no Planner is registered.
		return true
	}
	_, ok := f.(core.Planner)
	return ok
}

// uniqueApprovalKinds keeps each independent approval once, in request order.
func uniqueApprovalKinds(kinds []core.ApprovalKind) []core.ApprovalKind {
	out := make([]core.ApprovalKind, 0, len(kinds))
	seen := map[core.ApprovalKind]bool{}
	for _, kind := range kinds {
		if kind == core.ApprovalNone || seen[kind] {
			continue
		}
		seen[kind] = true
		out = append(out, kind)
	}
	return out
}

// start begins a user-selected feature. Nothing runs until a supporting
// feature has first offered the current stack's service scope and the user
// has confirmed or narrowed it. The confirmation/plan path stays the same:
// this only fills Request.Services before it.
func (m *Model) start(f core.Feature) tea.Cmd {
	if f == nil {
		return nil
	}
	m.ensureRequest(f)
	m.pending = nil
	if m.wantsServiceSelection(f) {
		return m.beginServiceSelection(f)
	}
	return m.startRunPath(f)
}

// startRunPath is the existing menu/refresh decision without another service
// screen: guided features collect their own answers, input-provider features
// open their form, planned/read-only features go to the plan, and every other
// mutating feature asks for confirmation first.
func (m *Model) startRunPath(f core.Feature) tea.Cmd {
	if f == nil {
		return nil
	}
	if f.Descriptor().Wizard {
		return m.beginWizard(f)
	}
	if _, ok := f.(core.InputProvider); ok && m.engine != nil {
		m.active = f
		m.result = nil
		m.currentStage = nil
		m.notice = ""
		m.pending = nil
		m.phase = phaseLoadingInputs
		req := m.requestFor(f)
		engine := m.engine
		return func() tea.Msg {
			return inputsMsg{feature: f, report: engine.Inputs(m.ctx, req, nil)}
		}
	}
	if f.Descriptor().ReadOnly || plansBeforeRun(f) {
		return m.begin(f)
	}
	m.pending = f
	// The screen is a bare confirmation with no plan behind it, so no stage
	// sequence is known; a previous run's timeline must not leak into it.
	m.stages = nil
	m.planStages = nil
	m.phase = phaseConfirm
	m.confirmScroll = 0
	m.confirmButton = confirmButtonCancel
	m.notice = ""
	return nil
}

// wantsServiceSelection reports whether the generic scope screen applies. A
// feature that collects its own service input (the exec form or a wizard's
// steps) keeps that existing interaction; no feature name is checked.
func (m *Model) wantsServiceSelection(f core.Feature) bool {
	if f == nil || m.engine == nil {
		return false
	}
	d := f.Descriptor()
	if !d.SupportsServices || d.Wizard {
		return false
	}
	_, hasOwnInput := f.(core.InputProvider)
	return !hasOwnInput
}

func (m *Model) beginServiceSelection(f core.Feature) tea.Cmd {
	m.serviceFeature = f
	m.serviceOptions = nil
	m.serviceCursor = 0
	m.serviceChecked = nil
	m.serviceScope = scopeWholeStack
	m.serviceCap = 0
	if scope, ok := f.(core.ServiceScope); ok {
		if scope.RequiresServiceScope() {
			m.serviceScope = scopeRequired
		}
		m.serviceCap = scope.MaxServices()
	}
	// A scope that demands a selection starts with nothing chosen and the
	// cursor on the first service; the whole-stack mode starts on that row.
	m.serviceWhole = m.serviceScope == scopeWholeStack
	if m.serviceScope == scopeRequired {
		m.serviceCursor = 0
	}
	// The table starts at its first row, never at the previous screen's scroll
	// position: the select screen measures different rows than a result body.
	m.body = visual.Viewport{}
	m.req.Feature = f.Descriptor().Name
	m.req.Target = m.target
	// Never let a previous run's scope leak into this one before the user
	// chooses again.
	m.req.Services = nil
	m.notice = ""
	m.phase = phaseLoadingServices
	engine := m.engine
	ctx := m.ctx
	req := m.req
	return func() tea.Msg {
		return servicesMsg{feature: f, report: engine.Services(ctx, req, nil)}
	}
}

func (m *Model) resetServiceSelection() {
	m.serviceFeature = nil
	m.serviceOptions = nil
	m.serviceCursor = 0
	m.serviceChecked = nil
	m.serviceWhole = true
	m.serviceScope = scopeWholeStack
	m.serviceCap = 0
	// The table window is reset with the rows it measured: a later screen with
	// a different service count must not start mid-list.
	m.body = visual.Viewport{}
}

// serviceRowCount is how many cursor positions the scope table has: the whole
// stack row when it exists, plus one per service.
func (m *Model) serviceRowCount() int {
	return len(m.serviceOptions) + m.wholeRowOffset()
}

// wholeRowOffset is 1 when the whole-stack row is the first target, 0 when the
// screen requires a named service.
func (m *Model) wholeRowOffset() int {
	if m.serviceScope == scopeWholeStack {
		return 1
	}
	return 0
}

// updateServiceKey drives the scope table. When the screen offers the whole
// stack, that row is the first target and space on it clears every individual
// choice. Enter feeds Request.Services, esc returns to the menu, and q/ctrl+c
// quit without running anything. The cursor window follows the selection, so
// every row stays reachable on a large stack.
func (m *Model) updateServiceKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	total := m.serviceRowCount()
	switch msg.String() {
	case "up", "k":
		m.serviceCursor = (m.serviceCursor - 1 + total) % total
		m.followServiceCursor()
		return m, nil
	case "down", "j":
		m.serviceCursor = (m.serviceCursor + 1) % total
		m.followServiceCursor()
		return m, nil
	case "pgup":
		m.serviceCursor = max(m.serviceCursor-m.pageRows(), 0)
		m.followServiceCursor()
		return m, nil
	case "pgdown":
		m.serviceCursor = min(m.serviceCursor+m.pageRows(), total-1)
		m.followServiceCursor()
		return m, nil
	case "home", "g":
		m.serviceCursor = 0
		m.followServiceCursor()
		return m, nil
	case "end", "G":
		m.serviceCursor = total - 1
		m.followServiceCursor()
		return m, nil
	case " ":
		if offset := m.wholeRowOffset(); offset == 1 && m.serviceCursor == 0 {
			m.serviceWhole = true
			for i := range m.serviceChecked {
				m.serviceChecked[i] = false
			}
			return m, nil
		}
		index := m.serviceCursor - m.wholeRowOffset()
		if index < 0 || index >= len(m.serviceOptions) || !m.serviceOptions[index].Configured {
			return m, nil
		}
		// A cap keeps the selection readable: the earliest choices stay, and
		// the screen says why the extra one was refused.
		if !m.serviceChecked[index] && m.serviceCap > 0 && countChecked(m.serviceChecked) >= m.serviceCap {
			m.notice = m.text(msgServiceCap, m.serviceCap)
			return m, nil
		}
		m.notice = ""
		m.serviceChecked[index] = !m.serviceChecked[index]
		if m.serviceScope == scopeRequired {
			m.serviceWhole = false
			return m, nil
		}
		m.serviceWhole = !anyChecked(m.serviceChecked)
		return m, nil
	case "enter":
		feature := m.serviceFeature
		if feature == nil {
			return m, nil
		}
		var services []string
		if !m.serviceWhole {
			for i, svc := range m.serviceOptions {
				if i < len(m.serviceChecked) && m.serviceChecked[i] {
					services = append(services, svc.Name)
				}
			}
		}
		if len(services) == 0 && m.serviceScope == scopeRequired {
			// Nothing selected: the screen says what is missing and stays open.
			// A required-scope screen never runs against every service, because
			// that is exactly the whole-stack case it removed.
			m.notice = m.text(msgServiceRequired)
			return m, nil
		}
		m.resetServiceSelection()
		m.req.Feature = feature.Descriptor().Name
		m.req.Target = m.target
		m.req.Services = services
		return m, m.startRunPath(feature)
	case "esc":
		m.resetServiceSelection()
		m.phase = phaseReady
		m.notice = m.text(msgServiceCanceled)
		return m, nil
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func countChecked(checked []bool) int {
	n := 0
	for _, ok := range checked {
		if ok {
			n++
		}
	}
	return n
}

// scopeMode is how a supporting feature's service screen behaves. Most
// features act on the whole stack by default, so their screen offers that row;
// a feature whose work is meaningless without a named service requires a
// selection instead.
type scopeMode int

const (
	// scopeWholeStack offers the whole-stack row (the default).
	scopeWholeStack scopeMode = iota
	// scopeRequired demands at least one service and hides the whole-stack row.
	scopeRequired
)

// pageRows is how far PgUp/PgDn move on the scope table: one visible window.
func (m *Model) pageRows() int {
	if rows := m.serviceViewport().Visible(); rows > 0 {
		return rows
	}
	return 1
}

func anyChecked(checked []bool) bool {
	for _, ok := range checked {
		if ok {
			return true
		}
	}
	return false
}

// begin starts a feature. Features that can describe their planned work go
// through a read-only plan first; everything else runs directly, preserving the
// ticket 01 behavior.
func (m *Model) begin(f core.Feature) tea.Cmd {
	if f == nil {
		return m.startRun(f, nil)
	}
	m.active = f
	if m.req.Feature != f.Descriptor().Name {
		m.req = core.Request{Feature: f.Descriptor().Name, Target: m.target}
	}
	// A new flow has no approved plan yet; the plan message sets it again.
	m.req.PlanFingerprint = ""
	m.resetRunState()
	m.setupLive(f)
	if plansBeforeRun(f) {
		m.phase = phasePlanning
		m.setPlan(core.PlannedPlanStages(f, m.catalog))
		m.stages = nil
		return tea.Batch(m.planCmd(f, m.events), waitStageCmd(m.events), m.spinnerCmd())
	}
	m.setPlan(core.PlannedStages(f, m.catalog))
	m.stages = nil
	return m.launchRun(f, nil, nil)
}

// beginRequest runs a feature with inputs collected by the TUI form.
func (m *Model) beginRequest(f core.Feature, req core.Request) tea.Cmd {
	req.Feature = f.Descriptor().Name
	req.Target = m.target
	// Inputs were collected without a plan, so there is nothing to bind yet.
	req.PlanFingerprint = ""
	m.req = req
	m.resetRunState()
	m.setupLive(f)
	return m.launchRun(f, nil, nil)
}

// startRun runs a feature without another plan pass. The plan (when shown) is
// already the confirmation; ordinary updates need no second approval.
func (m *Model) startRun(f core.Feature, options map[string]string) tea.Cmd {
	m.ensureRequest(f)
	// The confirmed plan is bound to its previewed inputs. It is copied into
	// the request before resetRunState clears the screen state.
	m.req.PlanFingerprint = m.planFingerprint
	// The confirmed plan's observed stages and its remaining sequence are what
	// the running screen continues from; both are copied before the reset.
	planned, done := m.planStages, m.stages
	m.resetRunState()
	m.setPlan(planned)
	m.stages = done
	m.setupLive(f)
	return m.launchRun(f, nil, options)
}

func (m *Model) runApproved(f core.Feature, approvals []core.ApprovalKind) tea.Cmd {
	m.ensureRequest(f)
	m.req.PlanFingerprint = m.planFingerprint
	planned, done := m.planStages, m.stages
	m.resetRunState()
	m.setPlan(planned)
	m.stages = done
	m.setupLive(f)
	return m.launchRun(f, approvals, nil)
}

// beginWithOptions runs a wizard step listing or apply action with the
// feature's declared approval. The steps run only returns the questions (the
// engine skips approval for that read-only call); an approval-gated apply is
// routed by applyWizard through the generic plan + confirmation screen, which
// is what actually supplies the approval. This is generic UI collection; the
// engine still decides whether the approval is enough, and script_trust
// remains a separate later decision.
func (m *Model) beginWithOptions(f core.Feature, options map[string]string) tea.Cmd {
	m.ensureRequest(f)
	m.resetRunState()
	m.setupLive(f)
	var approvals []core.ApprovalKind
	if f != nil {
		if kind := f.Descriptor().Approval; kind != core.ApprovalNone {
			approvals = []core.ApprovalKind{kind}
		}
	}
	return m.launchRun(f, approvals, options)
}

// ensureRequest resets collected inputs when the selected feature changes, so
// one feature's service/argument choices never leak into another operation.
func (m *Model) ensureRequest(f core.Feature) {
	if f == nil {
		return
	}
	if m.req.Feature != f.Descriptor().Name {
		m.req = core.Request{Feature: f.Descriptor().Name, Target: m.target}
	}
	m.req.Target = m.target
}

// resetRunState clears the previous screen and starts a fresh stage channel.
// Collected feature inputs in m.req are preserved unless the feature changes.
func (m *Model) resetRunState() {
	m.result = nil
	m.resultDismissed = false
	// The scroll position is kept until the result lands: a language switch
	// re-renders the screen in place, while every other result resets it on
	// arrival. The detail view always closes, because its rows no longer exist.
	m.detailOpen = false
	m.detailScroll = visual.Viewport{}
	m.currentStage = nil
	m.stages = nil
	m.planStages = nil
	m.pending = nil
	m.pendingApproval = ""
	m.pendingApprovals = nil
	m.approvedHooks = nil
	m.planText = ""
	m.planFingerprint = ""
	m.notice = ""
	m.helpOpen = false
	m.confirmScroll = 0
	// Cancel first: the run's own goroutine may still be writing to the live or
	// progress stream, and closing a stream before its writer stops would race
	// the close.
	if m.runCancel != nil {
		m.runCancel()
		m.runCancel = nil
		m.runCtx = nil
	}
	m.closeLive()
	m.closeProgress()
	m.form = nil
	m.lastLive = nil
	m.events = make(chan core.Stage, 64)
}

func (m *Model) launchRun(f core.Feature, approvals []core.ApprovalKind, options map[string]string) tea.Cmd {
	m.active = f
	m.phase = phaseLoading
	if len(m.planStages) == 0 {
		m.setPlan(core.PlannedStages(f, m.catalog))
	}
	m.runCtx, m.runCancel = context.WithCancel(m.ctx)
	if f != nil && f.Descriptor().StreamsProgress {
		m.setupProgress()
	}
	cmds := []tea.Cmd{m.runCmd(f, approvals, options, m.events, m.runCtx), waitStageCmd(m.events)}
	if m.live != nil {
		cmds = append(cmds, waitLiveCmd(m.liveCh))
	}
	if m.progressCh != nil {
		cmds = append(cmds, waitProgressCmd(m.progressCh))
	}
	if spin := m.spinnerCmd(); spin != nil {
		cmds = append(cmds, spin)
	}
	return tea.Batch(cmds...)
}

func (m *Model) declineApproval() {
	action := ""
	if m.active != nil {
		action = m.active.Descriptor().Name
	}
	res := core.Result{
		SchemaVersion: core.SchemaVersion,
		Action:        action,
		Outcome:       core.OutcomeCanceled,
		Target:        core.Target{ProjectDir: m.target.Path, Environment: m.target.Environment},
		Stages:        []core.Stage{},
		Diagnostics: []core.Diagnostic{{
			Category:    core.CategoryCanceled,
			Severity:    core.SeverityWarning,
			Message:     m.text(msgApprovalDeclined),
			NextActions: []string{m.text(msgApprovalDeclinedAction)},
		}},
	}
	res.Target.Normalize()
	m.result = &res
	m.pendingApproval = ""
	m.pendingApprovals = nil
	m.approvedHooks = nil
	m.planText = ""
	m.planFingerprint = ""
	m.req.PlanFingerprint = ""
	m.confirmScroll = 0
	m.phase = phaseReady
}

// holdCompletion decides whether a finished run keeps the progress screen. A
// successful stack or data operation holds its result until the reader presses
// Enter; everything else — a failure, a cancellation, a read-only run, a
// settings save — shows its screen immediately, because those either need the
// cause now or have no process output worth keeping.
func (m *Model) holdCompletion(res core.Result) bool {
	if res.Outcome != core.OutcomeSuccess || m.active == nil {
		return false
	}
	d := m.active.Descriptor()
	if d.ReadOnly || !d.RecordsHistory {
		return false
	}
	// Only the sections that change the running stack or its data hold their
	// result. A settings save (an alias, a hook, a secret reference, the first
	// Compose file) has no process output to keep, and its report is the whole
	// point of the run.
	switch d.Section {
	case core.SectionOperate, core.SectionData:
	default:
		return false
	}
	// A live stream's own screen is the content; its result is a short summary
	// and does not replace a process log.
	if m.live != nil {
		return false
	}
	m.heldResult = &res
	m.progressDone = true
	m.phase = phaseLoading
	return true
}

// releaseHeldResult opens the report the reader asked for with Enter.
func (m *Model) releaseHeldResult() (tea.Model, tea.Cmd) {
	res := m.heldResult
	if res == nil {
		return m, nil
	}
	m.heldResult = nil
	m.progressDone = false
	m.closeProgress()
	created, removed := m.pendingEnvAlias, m.pendingEnvRemoval
	m.pendingEnvAlias, m.pendingEnvRemoval = "", ""
	m.result = res
	m.phase = phaseReady
	m.notice = ""
	m.resultDismissed = false
	m.resetScrollState()
	if created != "" {
		return m, m.activateCreatedEnvironment(created)
	}
	if removed != "" {
		return m, m.clearRemovedEnvironment(removed)
	}
	return m, nil
}

func (m *Model) runCmd(f core.Feature, approvals []core.ApprovalKind, options map[string]string, events chan core.Stage, ctx context.Context) tea.Cmd {
	engine := m.engine
	req := m.req
	req.Feature = f.Descriptor().Name
	req.Target = m.target
	req.Approvals = approvals
	req.ApprovedHooks = append([]core.HookEntry{}, m.approvedHooks...)
	// The confirmed plan fingerprint was copied into m.req before the screen
	// state was reset.
	req.PlanFingerprint = m.req.PlanFingerprint
	req.Interactive = true
	req.JSON = false
	if options != nil {
		if req.Options == nil {
			req.Options = map[string]string{}
		}
		for key, value := range options {
			req.Options[key] = value
		}
	}
	m.approvedHooks = nil
	return func() tea.Msg {
		if engine == nil {
			close(events)
			return resultMsg{res: core.Result{
				SchemaVersion: core.SchemaVersion,
				Action:        req.Feature,
				Outcome:       core.OutcomeFailure,
				Diagnostics: []core.Diagnostic{{
					Category:    core.CategoryInternal,
					Severity:    core.SeverityError,
					Message:     m.text(msgNoEngine),
					NextActions: []string{m.text(msgNoEngineAction)},
				}},
			}}
		}
		sink := core.SinkFunc(func(st core.Stage) {
			select {
			case events <- st:
			default:
			}
		})
		res := engine.Run(ctx, req, sink)
		close(events)
		return resultMsg{res: res}
	}
}

func (m *Model) planCmd(f core.Feature, events chan core.Stage) tea.Cmd {
	engine := m.engine
	ctx := m.ctx
	req := m.req
	req.Feature = f.Descriptor().Name
	req.Target = m.target
	req.Interactive = true
	if req.Options == nil {
		req.Options = map[string]string{}
	}
	return func() tea.Msg {
		if engine == nil {
			close(events)
			return planMsg{report: core.PlanReport{
				Feature: req.Feature,
				Outcome: core.OutcomeFailure,
				Target:  core.Target{ProjectDir: req.Target.Path, Environment: req.Target.Environment},
				Stages:  []core.Stage{},
				Diagnostics: []core.Diagnostic{{
					Category:    core.CategoryInternal,
					Severity:    core.SeverityError,
					Message:     m.text(msgNoEngine),
					NextActions: []string{m.text(msgNoEngineAction)},
				}},
			}}
		}
		sink := core.SinkFunc(func(st core.Stage) {
			select {
			case events <- st:
			default:
			}
		})
		report := engine.Plan(ctx, req, sink)
		close(events)
		return planMsg{report: report}
	}
}

func waitStageCmd(events chan core.Stage) tea.Cmd {
	return func() tea.Msg {
		st, ok := <-events
		if !ok {
			return nil
		}
		return stageMsg{stage: st}
	}
}

// View composes the three fixed bands: the header, the phase body and the
// keycap footer. Every line fits the terminal width exactly, so a resize
// reflows immediately and never leaves the frame ragged.
func (m *Model) View() string {
	m.words = visual.ResolveWords(m.catalog)
	body := m.renderBody()
	if m.overlayOpen() {
		// The panel covers the body; what shows through is the screen the
		// user was on, dimmed. It still states the stack identity and the
		// keys, so the panel never hides where the change would land.
		body = m.backgroundModel().renderBody()
	}
	lines := m.composeFrame(body)
	// No trailing newline: the frame already occupies exactly the terminal
	// height, and Bubble Tea drops the top line of a view taller than the
	// window. One extra newline would scroll the header off screen.
	return strings.Join(lines, "\n")
}

// menuWindow bounds how many feature rows the screen shows so a growing
// feature registry cannot push the content off screen. The selection window
// follows the cursor and the omitted rows are stated explicitly.
const menuWindow = 7

// menuView is the single-column feature menu: the same sectioned list as the
// sidebar, with the machine name kept because the layout has the width for it.
// The cursor marker is the two-cell "> " form the existing key tests assert.
// budget bounds the rows so a long registry cannot push the notice or the
// result off the body; zero means no coding yet.
func (m *Model) menuView(budget int) string {
	lines, _ := m.menuLines(budget)
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// menuLines is menuView plus the drawn row of every entry, from one window
// calculation.
func (m *Model) menuLines(budget int) ([]string, []visual.NavHit) {
	if budget <= 0 {
		budget = menuWindow
	}
	return visual.MenuLinesWithHits(m.theme, m.words, m.bodyWidth(), m.navView(), budget, !m.compact())
}

// compactByHeight reports a terminal too short for the decorated layout. The
// compact mode is chosen by width or height, but only the height case needs the
// navigation summary: a narrow terminal still has rows for the menu list.
func (m *Model) compactByHeight() bool {
	return m.height > 0 && m.height < visual.CompactMinRows
}

// navLine is the one-row navigation of the single-column layouts. The wide
// layout has the persistent sidebar instead. A compact-by-height screen keeps
// the row too: spec stories 11/12/14 require the current position to stay
// visible, and a screen that hid the only navigation would let ↑/↓ move an
// invisible cursor. Before the first WindowSizeMsg it renders nothing; a guess
// would only be replaced one frame later.
func (m *Model) navLine() string {
	if m.width <= 0 || m.layoutMode() == visual.ModeWide {
		return ""
	}
	if m.layoutMode() == visual.ModeCompact && !m.compactByHeight() {
		// Compact by width: the menu list is drawn, and it names the position.
		return ""
	}
	if !m.navMenuVisible() {
		return ""
	}
	return visual.NavRow(m.theme, m.words, m.bodyWidth(), m.navView(), m.navExpanded)
}

// serviceSelectCellWidth is the exact width of the selection column. It is
// four cells because the cursor glyph and the checkbox together are four
// (`▸[x]`), which keeps every row's name starting in the same cell.
const serviceSelectCellWidth = 4

// serviceScopeColumns is the approved column contract for the scope table: the
// status table's columns with the selection column first, in the amended order
// 서비스 · 상태 · 인스턴스 · health · 이미지 · 포트.
func (m *Model) serviceScopeColumns() []core.Column {
	return []core.Column{
		{Header: m.text(msgServiceColumnSelect), Fixed: serviceSelectCellWidth},
		{Header: m.text(msgServiceColumnService), Weight: 30, Min: 12, Max: 24},
		{Header: m.text(msgServiceColumnState), Fixed: 11},
		{Header: m.text(msgServiceColumnInstances), Fixed: 8, Align: core.AlignRight},
		{Header: m.text(msgServiceColumnHealth), Fixed: 8, DropPriority: 3},
		{Header: m.text(msgServiceColumnImage), Weight: 45, Min: 16, Max: 34, DropPriority: 2},
		{Header: m.text(msgServiceColumnPort), Fixed: 13, DropPriority: 1},
	}
}

// serviceTable is the scope table for the current catalog. compact folds a
// health problem into the state cell, because the health column is not drawn
// there; the icon and the Korean label both survive the fold.
func (m *Model) serviceTable(compact bool) core.Table {
	table := core.Table{Columns: m.serviceScopeColumns(), EmptyText: m.text(msgServiceNoServices)}
	for i, svc := range m.serviceOptions {
		checked := "[ ]"
		if i < len(m.serviceChecked) && m.serviceChecked[i] {
			checked = "[x]"
		}
		// The cursor is the gutter glyph next to the checkbox: the approved
		// non-color position marker, and it keeps the checkbox itself aligned.
		marker := " "
		if m.serviceCursor == i+1 {
			marker = m.theme.Glyphs.Sel
		}
		state := present.StateLabelValue(svc.State, m.catalog)
		stateBadge := present.StateBadgeValue(svc.State)
		stateEmphasis := present.StateEmphasisValue(svc.State)
		if compact {
			if folded, ok := serviceFoldedHealth(svc.Health, m.catalog); ok {
				state, stateBadge, stateEmphasis = folded, present.HealthBadgeValue(svc.Health), core.EmphasisNone
			}
		}
		table.Rows = append(table.Rows, core.Row{
			Selectable: svc.Configured,
			Cells: []core.Cell{
				{Text: marker + checked},
				{Text: svc.Name, Detail: svc.Name},
				{Text: state, Badge: stateBadge, Emphasis: stateEmphasis},
				{Text: fmt.Sprintf("%d", svc.Instances)},
				{Text: present.HealthLabelValue(svc.Health, m.catalog), Badge: present.HealthBadgeValue(svc.Health)},
				{Text: m.serviceImageLabel(svc), Detail: svc.Image},
				{Text: m.servicePortLabel(svc), Detail: svc.Ports},
			},
		})
	}
	return table
}

// serviceScreen splits the scope screen on the same terms as the result table:
// the heading, target, whole-stack row and table header never scroll, the
// service rows do, and the guidance below stays put. The whole-stack row is
// pinned above the table rather than being one of its rows: it has no state,
// image or port, and keeping it visible means a narrowed scope can always be
// widened again without scrolling back to the first row.
func (m *Model) serviceScreen() screenLines {
	return m.serviceScreenLayout().screen
}

// serviceScreenLayout is the scope screen plus the row of the whole-stack
// selector inside Fixed. The renderer and the mouse targets read this one
// layout, so the row a click resolves and the row the marker marks agree.
type serviceScreenLayout struct {
	screen   screenLines
	wholeRow int
}

func (m *Model) serviceScreenLayout() serviceScreenLayout {
	th := m.theme
	width := m.bodyWidth()
	compact := m.compact()

	fixed := []string{th.Bold(visual.TokenAccent, m.text(msgServiceSelectTitle))}
	dir := m.target.Path
	if dir == "" {
		dir = m.text(msgConfirmTargetNow)
	}
	fixed = append(fixed, m.text(msgConfirmTargetLabel)+": "+dir)
	if m.target.Environment != "" {
		fixed = append(fixed, m.text(msgConfirmEnvironment)+": "+m.target.Environment)
	}
	if !compact {
		fixed = append(fixed, "", m.hintText(m.serviceIntro()))
	}
	if m.notice != "" {
		// A refusal ("select a service", "the cap is four") is the reason Enter
		// did nothing. It belongs above the table, where it is always drawn,
		// rather than in the tail a compact screen drops.
		fixed = append(fixed, "", m.noticeText(m.notice))
	}
	fixed = append(fixed, "")
	wholeRow := len(fixed)
	if m.serviceScope == scopeWholeStack {
		fixed = append(fixed, m.wholeStackRow())
	}

	table := m.serviceTable(compact)
	tail := m.serviceTail(compact)
	if width <= 0 {
		// No size yet: render the cells complete instead of guessing widths.
		// The next WindowSizeMsg reflows the same table.
		rows := visual.RenderDocument(th, m.words, core.Document{
			Blocks: []core.Block{{Kind: core.BlockTable, Table: &table}},
		}, 0)
		return serviceScreenLayout{screen: screenLines{Fixed: fixed, Band: rows, Tail: tail}, wholeRow: wholeRow}
	}
	cursor := m.serviceCursor
	if m.serviceScope == scopeWholeStack {
		// The whole-stack row is pinned above the table, so the cursor is a
		// table row only when it points at a service.
		cursor = m.serviceCursor
	} else {
		// Without the whole row the cursor indexes the table directly, and the
		// table's cursor is one-based.
		cursor++
	}
	layout := visual.LayoutTableOptions(th, m.words, table, width, visual.TableOptions{
		Compact:        compact,
		CompactColumns: 3,
		CursorRow:      cursor,
	})
	if layout.Header != "" {
		fixed = append(fixed, layout.Header)
	}
	return serviceScreenLayout{screen: screenLines{Fixed: fixed, Band: layout.Rows, Tail: tail}, wholeRow: wholeRow}
}

// serviceIntro is the one-line explanation above the table. A screen that
// requires a named service must not claim that "전체 선택 시 스택 전체" applies.
func (m *Model) serviceIntro() string {
	if m.serviceScope == scopeRequired {
		return m.text(msgServiceIntroLogs)
	}
	return m.text(msgServiceSelectIntro)
}

// serviceTail is the guidance below the table. Compact keeps only the
// unconfigured marker, because it states a fact about a visible row.
func (m *Model) serviceTail(compact bool) []string {
	var tail []string
	if flag := m.unconfiguredFlag(); flag != "" {
		tail = append(tail, flag)
	}
	return tail
}

// wholeStackRow is the always-visible whole-stack choice. It uses the hook
// glyph rather than a checkbox: it is not a service row with state, and its
// marker sits in the same cell as the table's cursor so the label lines up.
func (m *Model) wholeStackRow() string {
	marker := " "
	if m.serviceCursor == 0 {
		marker = m.theme.Glyphs.Sel
	}
	checked := "[ ]"
	if m.serviceWhole {
		checked = "[x]"
	}
	return marker + checked + " " + m.text(msgServiceWhole)
}

// unconfiguredFlag names the services that are visible but cannot be selected,
// so the muted row is not the only channel saying why.
func (m *Model) unconfiguredFlag() string {
	var names []string
	for _, svc := range m.serviceOptions {
		if !svc.Configured {
			names = append(names, svc.Name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	return m.hintText(m.text(msgServiceNotConfigured) + ": " + strings.Join(names, ", "))
}

// serviceView is the flat rendering of the scope screen. The frame draws the
// banded form so the header stays fixed; this exists for callers that want the
// whole screen as text.
func (m *Model) serviceView() string {
	return strings.Join(m.serviceScreen().lines(), "\n")
}

// serviceScrolls reports whether the service rows have rows outside the window.
func (m *Model) serviceScrolls() bool {
	return m.serviceGeometry().scrolls
}

// serviceViewport is the scrolling window over the service rows, taken from the
// same layout pass that draws them.
func (m *Model) serviceViewport() visual.Viewport {
	return m.serviceGeometry().viewport
}

// followServiceCursor scrolls the minimum distance that keeps the cursor row
// visible, so a large stack can be walked without losing the selection. The
// whole-stack row is pinned above the table, so choosing it returns the window
// to the first service row instead of leaving the band at the bottom.
func (m *Model) followServiceCursor() {
	v := m.serviceViewport()
	if m.serviceCursor <= 0 {
		v.Home()
		m.body.Top = v.Top
		return
	}
	v.Follow(m.serviceCursor - m.wholeRowOffset())
	m.body.Top = v.Top
}

// serviceFoldedHealth is the compact state-cell wording for a health problem.
// A healthy or absent healthcheck is not a problem, so the container state
// stays: `실행 중` says more than `정상` when the column is already gone. The
// word itself comes from the shared mapping, never a second copy.
func serviceFoldedHealth(health string, cat *i18n.Catalog) (string, bool) {
	switch stack.Health(health) {
	case stack.HealthUnhealthy, stack.HealthStarting:
		return present.HealthLabelValue(health, cat), true
	default:
		return "", false
	}
}

// serviceImageLabel never leaves a cell empty: a catalog that cannot report the
// image shows the approved dash, which is a fact ("unknown here"), not a blank.
func (m *Model) serviceImageLabel(svc core.ServiceStatus) string {
	if svc.Image == "" {
		return m.text(msgServiceNoPort)
	}
	return svc.Image
}

func (m *Model) servicePortLabel(svc core.ServiceStatus) string {
	if svc.Ports == "" {
		return m.text(msgServiceNoPort)
	}
	return svc.Ports
}

// serviceScopeText is the exact scope shown on the plan/confirm screen. It
// never silently turns a prior explicit selection back into the whole stack.
func (m *Model) serviceScopeText(services []string) string {
	if len(services) == 0 {
		return m.text(msgConfirmScope)
	}
	return strings.Join(services, ", ")
}

// contentWidth is the body width for presenter calls. It is kept for the
// existing call sites; bodyWidth is the shell-aware equivalent.
func (m *Model) contentWidth() int {
	return m.bodyWidth()
}

func (m *Model) environmentSummary(env core.Environment) string {
	parts := []string{}
	if len(env.Files) == 0 {
		parts = append(parts, m.text(msgEnvDefaultFiles))
	} else {
		parts = append(parts, m.text(msgEnvCount, m.text(msgEnvComposeFiles), len(env.Files)))
	}
	if len(env.EnvFiles) > 0 {
		parts = append(parts, m.text(msgEnvCount, m.text(msgEnvEnvFiles), len(env.EnvFiles)))
	}
	if len(env.Profiles) > 0 {
		parts = append(parts, m.text(msgEnvProfiles)+" "+strings.Join(env.Profiles, ", "))
	}
	return strings.Join(parts, " · ")
}
