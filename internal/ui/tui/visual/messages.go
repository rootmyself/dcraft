package visual

import "github.com/rootmyself/dcraft/internal/i18n"

// Words is the resolved vocabulary of one frame. The catalog is read once per
// frame when this value is built, so the render functions never touch it.
type Words struct {
	NavClose      string
	NavExpand     string
	NavCollapse   string
	NavMenuLabel  string
	NavFeatureCnt string
	NavSectionCnt string
	DangerBadge   string

	EmptyTable string

	BadgeNotCreated string
	BadgeRunning    string
	BadgeStopped    string
	BadgeUnhealthy  string
	BadgeStarting   string
	BadgeRisk       string

	CalloutWarn   string
	CalloutDanger string
	CalloutNote   string
	CalloutInfo   string

	RiskContinuation string

	HintBoth  string
	HintAbove string
	HintBelow string

	KeyRun         string
	KeyCancel      string
	KeyItem        string
	KeyButton      string
	KeyHelp        string
	KeySubmit      string
	KeyNextField   string
	KeyPrev        string
	KeyCloseScreen string
	KeyStop        string
	KeyDetach      string
	KeySafeCancel  string
	KeyQuitBlocked string
	KeyMove        string
	KeyQuit        string
	KeyFind        string
	KeyMenu        string
	KeyRefresh     string
}

// ResolveWords reads the whole visual vocabulary once. A nil catalog resolves
// every key to its ID, which is visible in a test instead of silently drawing
// another language.
func ResolveWords(c *i18n.Catalog) Words {
	return Words{
		NavClose:      c.Text(msgNavClose),
		NavExpand:     c.Text(msgNavExpand),
		NavCollapse:   c.Text(msgNavCollapse),
		NavMenuLabel:  c.Text(msgNavMenuLabel),
		NavFeatureCnt: c.Template(msgNavFeatureCnt),
		NavSectionCnt: c.Template(msgNavSectionCnt),
		DangerBadge:   c.Text(msgDangerBadge),

		EmptyTable: c.Text(msgEmptyTable),

		BadgeNotCreated: c.Text(msgBadgeNotCreated),
		BadgeRunning:    c.Text(msgBadgeRunning),
		BadgeStopped:    c.Text(msgBadgeStopped),
		BadgeUnhealthy:  c.Text(msgBadgeUnhealthy),
		BadgeStarting:   c.Text(msgBadgeStarting),
		BadgeRisk:       c.Text(msgBadgeRisk),

		CalloutWarn:   c.Text(msgCalloutWarn),
		CalloutDanger: c.Text(msgCalloutDanger),
		CalloutNote:   c.Text(msgCalloutNote),
		CalloutInfo:   c.Text(msgCalloutInfo),

		RiskContinuation: c.Text(msgRiskContinuation),

		HintBoth:  c.Template(msgHintBoth),
		HintAbove: c.Template(msgHintAbove),
		HintBelow: c.Template(msgHintBelow),

		KeyRun:         c.Text(msgKeyRun),
		KeyCancel:      c.Text(msgKeyCancel),
		KeyItem:        c.Text(msgKeyItem),
		KeyButton:      c.Text(msgKeyButton),
		KeyHelp:        c.Text(msgKeyHelp),
		KeySubmit:      c.Text(msgKeySubmit),
		KeyNextField:   c.Text(msgKeyNextField),
		KeyPrev:        c.Text(msgKeyPrev),
		KeyCloseScreen: c.Text(msgKeyCloseScreen),
		KeyStop:        c.Text(msgKeyStop),
		KeyDetach:      c.Text(msgKeyDetach),
		KeySafeCancel:  c.Text(msgKeySafeCancel),
		KeyQuitBlocked: c.Text(msgKeyQuitBlocked),
		KeyMove:        c.Text(msgKeyMove),
		KeyQuit:        c.Text(msgKeyQuit),
		KeyFind:        c.Text(msgKeyFind),
		KeyMenu:        c.Text(msgKeyMenu),
		KeyRefresh:     c.Text(msgKeyRefresh),
	}
}

// Message IDs owned by the visual layer. Frame labels, badge fallbacks, keycaps
// and scroll hints live here; the TUI's own keycap labels are its keys.
const (
	msgNavClose      = i18n.MsgID("ui.visual.nav.close")
	msgNavExpand     = i18n.MsgID("ui.visual.nav.expand")
	msgNavCollapse   = i18n.MsgID("ui.visual.nav.collapse")
	msgNavMenuLabel  = i18n.MsgID("ui.visual.nav.menu_label")
	msgNavFeatureCnt = i18n.MsgID("ui.visual.nav.feature_count")
	msgNavSectionCnt = i18n.MsgID("ui.visual.nav.section_count")

	msgDangerBadge = i18n.MsgID("ui.visual.nav.danger_badge")

	msgEmptyTable = i18n.MsgID("ui.visual.document.help_empty")

	msgBadgeNotCreated = i18n.MsgID("ui.visual.badge.not_created")
	msgBadgeRunning    = i18n.MsgID("ui.visual.badge.running")
	msgBadgeStopped    = i18n.MsgID("ui.visual.badge.stopped")
	msgBadgeUnhealthy  = i18n.MsgID("ui.visual.badge.unhealthy")
	msgBadgeStarting   = i18n.MsgID("ui.visual.badge.starting")
	msgBadgeRisk       = i18n.MsgID("ui.visual.badge.risk")

	msgCalloutWarn   = i18n.MsgID("ui.visual.callout.warn")
	msgCalloutDanger = i18n.MsgID("ui.visual.callout.danger")
	msgCalloutNote   = i18n.MsgID("ui.visual.callout.note")
	msgCalloutInfo   = i18n.MsgID("ui.visual.callout.info")

	msgRiskContinuation = i18n.MsgID("ui.visual.risk_continuation")

	// msgButtonFocus marks the button Enter will press. The marker is the
	// non-color channel: a colorless terminal still shows which answer is
	// selected. It carries no prose, so it is not a catalog key.
	msgButtonFocus = "▸ "

	msgHintBoth  = i18n.MsgID("ui.visual.hint_both")
	msgHintAbove = i18n.MsgID("ui.visual.hint_above")
	msgHintBelow = i18n.MsgID("ui.visual.hint_below")

	msgKeyRun         = i18n.MsgID("ui.visual.key.run")
	msgKeyCancel      = i18n.MsgID("ui.visual.key.cancel")
	msgKeyItem        = i18n.MsgID("ui.visual.key.item")
	msgKeyButton      = i18n.MsgID("ui.visual.key.button")
	msgKeyHelp        = i18n.MsgID("ui.visual.key.help")
	msgKeySubmit      = i18n.MsgID("ui.visual.key.submit")
	msgKeyNextField   = i18n.MsgID("ui.visual.key.next_field")
	msgKeyPrev        = i18n.MsgID("ui.visual.key.prev")
	msgKeyCloseScreen = i18n.MsgID("ui.visual.key.close_screen")
	msgKeyStop        = i18n.MsgID("ui.visual.key.stop")
	msgKeyDetach      = i18n.MsgID("ui.visual.key.detach")
	msgKeySafeCancel  = i18n.MsgID("ui.visual.key.safe_cancel")
	msgKeyQuitBlocked = i18n.MsgID("ui.visual.key.quit_blocked")
	msgKeyMove        = i18n.MsgID("ui.visual.key.move")
	msgKeyQuit        = i18n.MsgID("ui.visual.key.quit")
	msgKeyFind        = i18n.MsgID("ui.visual.key.find")
	msgKeyMenu        = i18n.MsgID("ui.visual.key.menu")
	msgKeyRefresh     = i18n.MsgID("ui.visual.key.refresh")
)
