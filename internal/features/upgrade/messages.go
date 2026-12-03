package upgrade

import "github.com/rootmyself/dcraft/internal/i18n"

// Descriptor text and the CLI/TUI presentation are owned by the catalog. The
// behavior package owns the stages, diagnostics and plan lines.
var (
	msgTitle       = i18n.Msg("feature.upgrade.title")
	msgSummary     = i18n.Msg("feature.upgrade.summary")
	msgMenuLabel   = i18n.Msg("feature.upgrade.menu.run.label")
	msgMenuSummary = i18n.Msg("feature.upgrade.menu.run.summary")
	msgFlagCheck   = i18n.Msg("feature.upgrade.flag.check.usage")
	msgFlagTo      = i18n.Msg("feature.upgrade.flag.to.usage")
)

const (
	msgPresentChanged   = i18n.MsgID("feature.upgrade.present.changed_header")
	msgPresentLatest    = i18n.MsgID("feature.upgrade.present.up_to_date_header")
	msgPresentCheckNew  = i18n.MsgID("feature.upgrade.present.check_change_header")
	msgPresentCheckSame = i18n.MsgID("feature.upgrade.present.check_same_header")
	msgPresentChecksum  = i18n.MsgID("feature.upgrade.present.checksum_line")
	msgPresentVersion   = i18n.MsgID("feature.upgrade.present.version_line")
	msgPresentNext      = i18n.MsgID("feature.upgrade.present.next_line")

	msgPlanCurrent     = i18n.MsgID("feature.upgrade.plan.current_line")
	msgPlanTarget      = i18n.MsgID("feature.upgrade.plan.target_line")
	msgPlanDestination = i18n.MsgID("feature.upgrade.plan.destination_line")
	msgPlanCheckNote   = i18n.MsgID("feature.upgrade.plan.check_note")
	msgPlanHeader      = i18n.MsgID("feature.upgrade.plan.header")

	msgNotWired     = i18n.MsgID("feature.upgrade.diagnostic.not_wired")
	msgNotWiredNext = i18n.MsgID("feature.upgrade.next_action.not_wired")
)
