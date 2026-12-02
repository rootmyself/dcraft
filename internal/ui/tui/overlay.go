package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/ui/tui/visual"
)

// overlayOpen reports whether a panel is covering the body. There are exactly
// two overlays and one approval surface: the confirmation panel (used by every
// approval and by the wizard's apply) and the help panel.
func (m *Model) overlayOpen() bool {
	return m.helpOpen || m.confirmOpen() || m.discardOpen
}

// confirmOpen reports whether the confirmation panel owns the keyboard.
func (m *Model) confirmOpen() bool {
	return m.phase == phaseConfirm && (m.pending != nil || m.pendingApproval != core.ApprovalNone)
}

// backgroundModel is what the body shows under a panel: the screen the user was
// on, without the panel's own subject taking it over. The confirmation phase is
// the only state that is not a screen of its own, so the background is the last
// result plus the menu — the same body the user saw before choosing the feature.
func (m *Model) backgroundModel() *Model {
	if !m.overlayOpen() {
		return m
	}
	c := *m
	c.helpOpen = false
	c.discardOpen = false
	if m.confirmOpen() {
		// The confirmation phase has no screen of its own: the body under
		// the panel is the last result plus the menu.
		c.phase = phaseReady
		c.pending = nil
		c.pendingApprovals = nil
		c.notice = ""
	}
	return &c
}

// overlaySpec is the panel drawn over the dimmed body.
func (m *Model) overlaySpec() (visual.ModalSpec, bool) {
	if m.helpOpen {
		return m.helpSpec(), true
	}
	if m.confirmOpen() {
		return m.confirmSpec(), true
	}
	if m.discardOpen {
		return m.discardSpec(), true
	}
	return visual.ModalSpec{}, false
}

// confirmFeature is the operation the panel describes: the ordinary
// confirmation target, or the active feature of an approval request.
func (m *Model) confirmFeature() core.Feature {
	if m.pending != nil {
		return m.pending
	}
	return m.active
}

// confirmSpec is the confirmation panel content: the nine approved fields in
// their fixed order, the independent approvals, the plan preview, and the risk
// statement that is pinned outside the scrolling band. The field list never
// shrinks, so a narrow terminal scrolls instead of dropping a field.
func (m *Model) confirmSpec() visual.ModalSpec {
	spec := visual.ModalSpec{
		Title:       m.text(msgConfirmTitle),
		Badge:       m.text(msgConfirmRiskLabel),
		RiskLabel:   m.text(msgConfirmRiskLabel),
		Risk:        []string{m.text(msgConfirmRisk)},
		Buttons:     []string{m.text(msgModalApprove), m.text(msgModalCancel)},
		ButtonFocus: m.confirmButton,
		ScrollTop:   m.confirmScroll,
	}
	if len(m.pendingApprovals) > 0 {
		spec.Title = m.text(msgApprovalConfirmTitle)
	}
	feature := m.confirmFeature()
	action := ""
	effect := ""
	if feature != nil {
		d := feature.Descriptor()
		action = d.Title.String(m.catalog) + " (" + d.Name + ")"
		effect = d.Summary.String(m.catalog)
	}
	target := m.target.Path
	if target == "" {
		target = m.text(msgConfirmTargetNow)
	}
	project := m.target.ProjectName
	if project == "" {
		project = m.text(msgConfirmProjectAuto)
	}
	// The approved order. A value the model does not know is stated with the
	// neutral "-": deleting the field would make one screen incomparable with
	// the next.
	spec.Rows = []visual.ModalRow{
		{Label: m.text(msgConfirmActionLabel) + ":", Value: action},
		{Label: m.text(msgConfirmTargetLabel) + ":", Value: target},
		{Label: m.text(msgConfirmEnvironment) + ":", Value: orDash(m.target.Environment)},
		{Label: m.text(msgConfirmFileLabel) + ":", Value: orDash(strings.Join(m.target.Files, ", "))},
		{Label: m.text(msgConfirmProfile) + ":", Value: orDash(strings.Join(m.target.Profiles, ", "))},
		{Label: m.text(msgConfirmProject) + ":", Value: project},
		{Label: m.text(msgConfirmScopeLabel) + ":", Value: m.serviceScopeText(m.req.Services)},
		{Label: m.text(msgConfirmEffectLabel) + ":", Value: effect, Wrap: true},
	}
	// The plan and the stage timeline are pre-formatted blocks; the panel
	// separates the block from the fields and keeps their own blank lines.
	if text := strings.TrimSpace(m.planText); text != "" {
		spec.Extra = append(spec.Extra, strings.Split(text, "\n")...)
	}
	if block := m.timelineBlock(m.stages, m.planStages); block != "" {
		if len(spec.Extra) > 0 {
			spec.Extra = append(spec.Extra, "")
		}
		spec.Extra = append(spec.Extra, strings.Split(block, "\n")...)
	}
	if len(m.pendingApprovals) > 0 {
		spec.Section = m.text(msgApprovalsSection)
		for _, kind := range m.pendingApprovals {
			spec.Items = append(spec.Items, "[x] "+m.catalog.Text(kind.MsgID())+" ("+string(kind)+")")
		}
	}
	return spec
}

// orDash states a known-empty value without inventing new wording.
func orDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

// helpSpec lists the keys of the screen the help was opened from. It reads the
// same keycap row the footer draws, so the help can never name a key that the
// footer does not and vice versa.
func (m *Model) helpSpec() visual.ModalSpec {
	spec := visual.ModalSpec{Title: m.text(msgHelpTitle), ScrollTop: m.confirmScroll}
	// Only the screen's own keys are listed. The way out of the overlay is a
	// keycap, and keycaps live in the footer: repeating `[esc] 닫기` inside the
	// panel would be a second footer.
	for _, item := range m.screenKeycaps() {
		if item.Key == "?" {
			continue
		}
		spec.Items = append(spec.Items, item.Text())
	}
	return spec
}

// discardSpec is the sidebar-click confirmation: the feature the click asked
// for, and the fact that leaving discards collected answers. It is the
// single-decision surface the confirmation panel uses, with one accept and one
// cancel.
func (m *Model) discardSpec() visual.ModalSpec {
	spec := visual.ModalSpec{
		Title:       m.text(msgDiscardTitle),
		Badge:       m.text(msgConfirmRiskLabel),
		RiskLabel:   m.text(msgConfirmRiskLabel),
		Risk:        []string{m.text(msgDiscardRisk)},
		Buttons:     []string{m.text(msgModalApprove), m.text(msgModalCancel)},
		ButtonFocus: m.confirmButton,
	}
	action := ""
	if m.pendingNav >= 0 && m.pendingNav < len(m.features) {
		d := m.features[m.pendingNav].Descriptor()
		action = d.Title.String(m.catalog) + " (" + d.Name + ")"
	}
	spec.Rows = []visual.ModalRow{
		{Label: m.text(msgConfirmActionLabel) + ":", Value: action},
	}
	spec.Extra = []string{"", m.text(msgDiscardDetail)}
	return spec
}

// updateDiscardKey drives the sidebar-click confirmation. enter discards the
// collected answers and navigates; esc keeps them and stays.
func (m *Model) updateDiscardKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "n":
		return m.closeDiscard()
	case "left", "shift+tab", "h":
		m.confirmButton = confirmButtonApprove
		return m, nil
	case "right", "tab", "l":
		m.confirmButton = confirmButtonCancel
		return m, nil
	case "enter":
		if m.confirmButton == confirmButtonCancel {
			return m.closeDiscard()
		}
		index := m.pendingNav
		m.discardOpen = false
		m.pendingNav = -1
		m.confirmScroll = 0
		m.confirmButton = confirmButtonCancel
		if index < 0 || index >= len(m.features) {
			return m, nil
		}
		m.discardInput()
		return m, m.start(m.features[index])
	default:
		m.scrollOverlayKey(msg)
	}
	return m, nil
}

// closeDiscard keeps every answer and stays on the current screen.
func (m *Model) closeDiscard() (tea.Model, tea.Cmd) {
	m.discardOpen = false
	m.pendingNav = -1
	m.confirmScroll = 0
	m.confirmButton = confirmButtonCancel
	return m, nil
}

// scrollOverlayKey applies the panel's shared navigation keys. Both panels use
// it, so a key means the same thing on each.
func (m *Model) scrollOverlayKey(msg tea.KeyMsg) {
	switch msg.String() {
	case "up", "k":
		m.scrollOverlay(-1)
	case "down", "j":
		m.scrollOverlay(1)
	case "pgup":
		m.scrollOverlay(-m.overlayPage())
	case "pgdown":
		m.scrollOverlay(m.overlayPage())
	case "home", "g":
		m.confirmScroll = 0
	case "end", "G":
		m.confirmScroll = m.overlayMaxTop()
	}
}

// discardInput drops the current screen's collected answers. It runs only after
// the confirmation was accepted, and it never touches the stack.
func (m *Model) discardInput() {
	switch m.phase {
	case phaseForm:
		m.form = nil
		m.notice = ""
	case phaseWizardStep, phaseWizardPreview:
		m.wizardFeature = nil
		m.wizardSpec = core.WizardSpec{}
		m.wizardAnswers = nil
		m.wizardChecked = map[string]bool{}
		m.wizardItems = nil
		m.wizardInput = ""
		m.wizardEditing = false
		m.wizardPreview = ""
		m.wizardPreviewErr = nil
		m.notice = ""
	}
	m.helpOpen = false
	m.confirmScroll = 0
}

// openHelp shows the keymap of the current screen. It runs nothing.
func (m *Model) openHelp() {
	if !m.helpAvailable() {
		return
	}
	m.helpOpen = true
	m.confirmScroll = 0
}

// helpAvailable reports whether the current screen advertises help. A screen
// whose "?" is text (a filter field or a wizard answer) does not.
func (m *Model) helpAvailable() bool {
	for _, item := range m.screenKeycaps() {
		if item.Key == "?" {
			return true
		}
	}
	return false
}

// updateHelpKey drives the help panel. esc closes it; nothing else runs.
func (m *Model) updateHelpKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc", "?":
		m.helpOpen = false
		m.confirmScroll = 0
		return nil
	case "up", "k":
		m.scrollOverlay(-1)
	case "down", "j":
		m.scrollOverlay(1)
	case "pgup":
		m.scrollOverlay(-m.overlayPage())
	case "pgdown":
		m.scrollOverlay(m.overlayPage())
	case "home", "g":
		m.confirmScroll = 0
	case "end", "G":
		m.confirmScroll = m.overlayMaxTop()
	}
	return nil
}

// updateConfirmKey drives the confirmation panel. enter approves and runs; esc
// declines and runs nothing. Approving stays a single key on purpose: one
// deliberate accept keeps the approval path unambiguous. Arrows and page keys
// scroll the panel body.
func (m *Model) updateConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		// A confirmation is not an operation; quitting is safe and runs
		// nothing.
		return m, tea.Quit
	case "left", "shift+tab", "h":
		m.confirmButton = confirmButtonApprove
		return m, nil
	case "right", "tab", "l":
		m.confirmButton = confirmButtonCancel
		return m, nil
	case "esc", "n":
		return m.closeConfirmation()
	case "enter":
		if m.confirmButton == confirmButtonApprove {
			return m.approveConfirmation()
		}
		return m.closeConfirmation()
	default:
		m.scrollOverlayKey(msg)
	}
	return m, nil
}

// closeConfirmation declines the panel. An approval request states the
// cancellation as its result, because the reader asked for a specific
// decision; an ordinary confirmation simply returns to the screen the user
// came from, where nothing ran.
func (m *Model) closeConfirmation() (tea.Model, tea.Cmd) {
	if m.pendingApproval != core.ApprovalNone {
		m.declineApproval()
		return m, nil
	}
	m.pending = nil
	m.planText = ""
	m.planFingerprint = ""
	m.req.PlanFingerprint = ""
	m.confirmScroll = 0
	m.confirmButton = confirmButtonCancel
	m.phase = phaseReady
	m.notice = ""
	return m, nil
}

// approveConfirmation is the single accept path for both the ordinary
// confirmation and an approval request. The engine still decides whether the
// collected approvals are enough.
func (m *Model) approveConfirmation() (tea.Model, tea.Cmd) {
	if m.pendingApproval != core.ApprovalNone {
		feature := m.active
		approvals := append([]core.ApprovalKind{}, m.pendingApprovals...)
		m.pendingApproval = ""
		m.pendingApprovals = nil
		m.planText = ""
		m.confirmScroll = 0
		if feature == nil {
			m.phase = phaseReady
			return m, nil
		}
		return m, m.runApproved(feature, approvals)
	}
	if m.pending == nil {
		m.phase = phaseReady
		return m, nil
	}
	f := m.pending
	m.pending = nil
	m.confirmScroll = 0
	return m, m.startRun(f, nil)
}

// scrollOverlay moves the open panel's body by delta rows, clamped to the rows
// that exist.
func (m *Model) scrollOverlay(delta int) {
	max := m.overlayMaxTop()
	m.confirmScroll += delta
	if m.confirmScroll < 0 {
		m.confirmScroll = 0
	}
	if m.confirmScroll > max {
		m.confirmScroll = max
	}
}

// overlayPage is one visible page of the open panel.
func (m *Model) overlayPage() int {
	visible, _ := m.overlayMetrics()
	if visible < 1 {
		return 1
	}
	return visible
}

// overlayMaxTop is the largest scroll position the panel's content allows.
func (m *Model) overlayMaxTop() int {
	_, max := m.overlayMetrics()
	return max
}

// overlayMetrics reports the drawn body rows and the last legal scroll
// position of the open panel, from the same geometry the renderer uses.
func (m *Model) overlayMetrics() (visible, maxTop int) {
	spec, ok := m.overlaySpec()
	if !ok {
		return 0, 0
	}
	return visual.ModalMetrics(m.theme, m.words, m.width, m.height, spec)
}
