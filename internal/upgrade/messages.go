package upgrade

import "github.com/rootmyself/dcraft/internal/i18n"

// Message IDs owned by the self-upgrade behavior. The text lives in the catalog;
// a feature that runs directly in a test without a catalog falls back to Korean.
const (
	msgStageResolve  = i18n.MsgID("feature.upgrade.stage.resolve")
	msgStageDownload = i18n.MsgID("feature.upgrade.stage.download")
	msgStageVerify   = i18n.MsgID("feature.upgrade.stage.verify")
	msgStageReplace  = i18n.MsgID("feature.upgrade.stage.replace")
	msgStageRecheck  = i18n.MsgID("feature.upgrade.stage.recheck")

	msgInvalidTo         = i18n.MsgID("feature.upgrade.diagnostic.invalid_to")
	msgInvalidToNext     = i18n.MsgID("feature.upgrade.next_action.invalid_to")
	msgReleaseUnavail    = i18n.MsgID("feature.upgrade.diagnostic.release_unavailable")
	msgReleaseNextNet    = i18n.MsgID("feature.upgrade.next_action.release_network")
	msgReleaseNextRetry  = i18n.MsgID("feature.upgrade.next_action.release_retry")
	msgNoChangeNext      = i18n.MsgID("feature.upgrade.next_action.no_change")
	msgDownloadFailed    = i18n.MsgID("feature.upgrade.diagnostic.download_failed")
	msgDownloadNext      = i18n.MsgID("feature.upgrade.next_action.download_retry")
	msgIntegrityMissing  = i18n.MsgID("feature.upgrade.diagnostic.integrity_unavailable")
	msgIntegrityNext     = i18n.MsgID("feature.upgrade.next_action.integrity_check")
	msgIntegrityMismatch = i18n.MsgID("feature.upgrade.diagnostic.integrity_mismatch")
	msgIntegrityRetry    = i18n.MsgID("feature.upgrade.next_action.integrity_retry")
	msgPermission        = i18n.MsgID("feature.upgrade.diagnostic.permission")
	msgPermissionNextOne = i18n.MsgID("feature.upgrade.next_action.permission_check")
	msgPermissionNextTwo = i18n.MsgID("feature.upgrade.next_action.permission_no_sudo")
	msgPermissionNextNo  = i18n.MsgID("feature.upgrade.next_action.permission_no_change")
	msgVerifyPending     = i18n.MsgID("feature.upgrade.diagnostic.verify_pending")
	msgVerifyPendingNext = i18n.MsgID("feature.upgrade.next_action.verify_pending_no_change")
	msgVerifyRetry       = i18n.MsgID("feature.upgrade.next_action.verify_retry")
	msgVerifyInstalled   = i18n.MsgID("feature.upgrade.diagnostic.verify_installed")
	msgVerifyManual      = i18n.MsgID("feature.upgrade.next_action.verify_manual")
	msgFailed            = i18n.MsgID("feature.upgrade.diagnostic.failed")
	msgFailedNextCheck   = i18n.MsgID("feature.upgrade.next_action.failed_check")
	msgFailedNextRetry   = i18n.MsgID("feature.upgrade.next_action.failed_retry")

	// Plan message IDs are owned by this package. The registration unit and its
	// presenter reuse them so the plan text and the CLI/TUI report never drift.
	MsgPlanHeader      = i18n.MsgID("feature.upgrade.plan.header")
	MsgPlanHeaderCheck = i18n.MsgID("feature.upgrade.plan.header_check")
	MsgPlanSource      = i18n.MsgID("feature.upgrade.plan.source_line")
	MsgPlanCurrent     = i18n.MsgID("feature.upgrade.plan.current_line")
	MsgPlanTarget      = i18n.MsgID("feature.upgrade.plan.target_line")
	MsgPlanDestination = i18n.MsgID("feature.upgrade.plan.destination_line")
	MsgPlanPermission  = i18n.MsgID("feature.upgrade.plan.permission_line")
	MsgPlanChange      = i18n.MsgID("feature.upgrade.plan.change_line")
	MsgPlanNoChange    = i18n.MsgID("feature.upgrade.plan.no_change_line")
	MsgPlanCheckChange = i18n.MsgID("feature.upgrade.plan.check_change_line")
	MsgPlanCheckSame   = i18n.MsgID("feature.upgrade.plan.check_same_line")
	MsgPlanCheckNote   = i18n.MsgID("feature.upgrade.plan.check_note")
	MsgPlanCheckEffect = i18n.MsgID("feature.upgrade.plan.check_effect")
	MsgPlanEffect      = i18n.MsgID("feature.upgrade.plan.effect")
)

// text resolves one upgrade message in the run's catalog. A nil catalog falls
// back to Korean, which keeps a directly constructed feature readable in tests.
func text(c *i18n.Catalog, id i18n.MsgID, args ...any) string {
	return i18n.Resolve(c, id, args...)
}
