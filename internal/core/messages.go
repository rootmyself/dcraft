package core

import "github.com/rootmyself/dcraft/internal/i18n"

// Message IDs owned by the shared operation seam. The catalog holds the text;
// the engine resolves a key when it produces a diagnostic, a stage title or an
// approval sentence, so the finished result carries the language it ran in.
const (
	msgStageResolveTarget   = i18n.MsgID("core.stage.resolve_target")
	msgStagePreflight       = i18n.MsgID("core.stage.preflight")
	msgStageExecute         = i18n.MsgID("core.stage.execute")
	msgStageVerify          = i18n.MsgID("core.stage.verify")
	msgStageHistory         = i18n.MsgID("core.stage.history")
	msgStagePlan            = i18n.MsgID("core.stage.plan")
	msgStageHooksPre        = i18n.MsgID("core.stage.hooks_pre")
	msgStageRevalidateInput = i18n.MsgID("core.stage.revalidate_input")
	msgStageHooksPost       = i18n.MsgID("core.stage.hooks_post")
	msgStageInputs          = i18n.MsgID("core.stage.inputs")
	msgStageServiceCatalog  = i18n.MsgID("core.stage.service_catalog")

	msgWorkingDirUnknown = i18n.MsgID("core.diagnostic.working_dir_unknown")
	msgWorkingDirAction  = i18n.MsgID("core.diagnostic.working_dir_next")

	msgApprovalToolUpgrade = i18n.MsgID("approval.tool_upgrade.label")

	msgApprovalRequiredActionOne = i18n.MsgID("core.approval.required.help_action_one")
	msgApprovalRequiredActionTwo = i18n.MsgID("core.approval.required.help_action_two")

	msgApprovalInstallActionOne   = i18n.MsgID("core.approval.install.help_effect")
	msgApprovalInstallActionTwo   = i18n.MsgID("core.approval.install.help_automation")
	msgApprovalInstallActionThree = i18n.MsgID("core.approval.install.help_interactive")

	msgApprovalFileOverwriteActionOne   = i18n.MsgID("core.approval.file_overwrite.help_action_one")
	msgApprovalFileOverwriteActionTwo   = i18n.MsgID("core.approval.file_overwrite.help_action_two")
	msgApprovalFileOverwriteActionThree = i18n.MsgID("core.approval.file_overwrite.help_action_three")

	msgApprovalUpgradeActionOne   = i18n.MsgID("core.approval.tool_upgrade.help_action_one")
	msgApprovalUpgradeActionTwo   = i18n.MsgID("core.approval.tool_upgrade.help_action_two")
	msgApprovalUpgradeActionThree = i18n.MsgID("core.approval.tool_upgrade.help_action_three")

	msgPreflightFailed       = i18n.MsgID("core.diagnostic.preflight_failed")
	msgPreflightFailedAction = i18n.MsgID("core.diagnostic.preflight_failed_next")

	msgVerificationFailed          = i18n.MsgID("core.diagnostic.verification_failed")
	msgVerificationFailedActionOne = i18n.MsgID("core.diagnostic.verification_failed_next_one")
	msgVerificationFailedActionTwo = i18n.MsgID("core.diagnostic.verification_failed_next_two")

	msgHistoryFailed       = i18n.MsgID("core.diagnostic.history_failed")
	msgHistoryFailedAction = i18n.MsgID("core.diagnostic.history_failed_next")

	msgIdentityUnreadable          = i18n.MsgID("core.diagnostic.identity_unreadable")
	msgIdentityUnreadableActionOne = i18n.MsgID("core.diagnostic.identity_unreadable_next_one")
	msgIdentityUnreadableActionTwo = i18n.MsgID("core.diagnostic.identity_unreadable_next_two")

	msgCanceled          = i18n.MsgID("core.diagnostic.canceled")
	msgCanceledActionOne = i18n.MsgID("core.diagnostic.canceled_next_one")
	msgCanceledActionTwo = i18n.MsgID("core.diagnostic.canceled_next_two")

	msgInternalError       = i18n.MsgID("core.diagnostic.internal_error")
	msgInternalErrorAction = i18n.MsgID("core.diagnostic.internal_error_next")

	msgPlanUnsupported       = i18n.MsgID("core.diagnostic.plan_unsupported")
	msgPlanUnsupportedAction = i18n.MsgID("core.diagnostic.plan_unsupported_next")

	msgPlanStale          = i18n.MsgID("core.diagnostic.plan_stale")
	msgPlanStaleDetail    = i18n.MsgID("core.diagnostic.plan_stale_detail")
	msgPlanStaleActionOne = i18n.MsgID("core.diagnostic.plan_stale_next_one")
	msgPlanStaleActionTwo = i18n.MsgID("core.diagnostic.plan_stale_next_two")

	msgInputsUnsupported       = i18n.MsgID("core.diagnostic.inputs_unsupported")
	msgInputsUnsupportedAction = i18n.MsgID("core.diagnostic.inputs_unsupported_next")

	msgServicesUnsupported             = i18n.MsgID("core.diagnostic.services_unsupported")
	msgServicesUnsupportedAction       = i18n.MsgID("core.diagnostic.services_unsupported_next")
	msgServiceCatalogUnavailable       = i18n.MsgID("core.diagnostic.service_catalog_unavailable")
	msgServiceCatalogUnavailableAction = i18n.MsgID("core.diagnostic.service_catalog_unavailable_next")

	msgUnknownFeature     = i18n.MsgID("core.diagnostic.unknown_feature")
	msgUnknownFeatureNext = i18n.MsgID("core.diagnostic.unknown_feature_next")

	msgHooksNotConfigured              = i18n.MsgID("core.diagnostic.hooks_not_configured")
	msgHooksNotConfiguredNext          = i18n.MsgID("core.diagnostic.hooks_not_configured_next")
	msgHookContentChanged              = i18n.MsgID("core.diagnostic.hook_content_changed")
	msgHookContentChangedNextCheck     = i18n.MsgID("core.diagnostic.hook_content_changed_next_check")
	msgHookContentChangedNextNoRun     = i18n.MsgID("core.diagnostic.hook_content_changed_next_no_run")
	msgHookPostChanged                 = i18n.MsgID("core.diagnostic.hook_post_changed")
	msgHookPostChangedNextRegister     = i18n.MsgID("core.diagnostic.hook_post_changed_next_register")
	msgHookPostChangedNextNoStart      = i18n.MsgID("core.diagnostic.hook_post_changed_next_no_start")
	msgHookPostCanceled                = i18n.MsgID("core.diagnostic.hook_post_canceled")
	msgHookPostCanceledNextStatus      = i18n.MsgID("core.diagnostic.hook_post_canceled_next_status")
	msgHookPostCanceledNextRerun       = i18n.MsgID("core.diagnostic.hook_post_canceled_next_rerun")
	msgHookExecFailed                  = i18n.MsgID("core.diagnostic.hook_exec_failed")
	msgHookExecFailedNextCheck         = i18n.MsgID("core.diagnostic.hook_exec_failed_next_check")
	msgHookExecFailedNextNoInterpreter = i18n.MsgID("core.diagnostic.hook_exec_failed_next_no_interpreter")
	msgHookFailed                      = i18n.MsgID("core.diagnostic.hook_failed")
	msgHookFailedNextFix               = i18n.MsgID("core.diagnostic.hook_failed_next_fix")
	msgHookFailedNextBlocked           = i18n.MsgID("core.diagnostic.hook_failed_next_blocked")
	msgHookFailedNextNoRevert          = i18n.MsgID("core.diagnostic.hook_failed_next_no_revert")
	msgHookOutput                      = i18n.MsgID("core.diagnostic.hook_output")
	msgHookTrust                       = i18n.MsgID("core.diagnostic.hook_trust")
	msgHookTrustNextCheck              = i18n.MsgID("core.diagnostic.hook_trust_next_check")
	msgHookTrustNextInteractive        = i18n.MsgID("core.diagnostic.hook_trust_next_interactive")
	msgHookTrustNextSandbox            = i18n.MsgID("core.diagnostic.hook_trust_next_sandbox")

	msgHookStateNew          = i18n.MsgID("core.approval.script_trust.state.new")
	msgHookStateChanged      = i18n.MsgID("core.approval.script_trust.state.changed")
	msgHookStateApproved     = i18n.MsgID("core.approval.script_trust.state.approved")
	msgHookStateChangedAgain = i18n.MsgID("core.approval.script_trust.state.changed_again")
	msgHookStateNewAgain     = i18n.MsgID("core.approval.script_trust.state.new_again")
	msgHookPlanTitle         = i18n.MsgID("core.approval.script_trust.plan.title")
	msgHookPlanEntry         = i18n.MsgID("core.approval.script_trust.plan.help_entry")
	msgHookPlanRunner        = i18n.MsgID("core.approval.script_trust.plan.help_runner")
	msgHookPlanNoRevert      = i18n.MsgID("core.approval.script_trust.plan.help_no_revert")
	msgHookPlanApproval      = i18n.MsgID("core.approval.script_trust.plan.approval")
	msgHookStagePre          = i18n.MsgID("core.approval.script_trust.stage.pre")
	msgHookStagePost         = i18n.MsgID("core.approval.script_trust.stage.post")
)

// text resolves one core key through the catalog the engine was given. A nil
// catalog is a wiring defect, not a reason to fall back to another language;
// Text then shows the key itself, which is visible in a test.
func msgText(c *i18n.Catalog, id i18n.MsgID, args ...any) string {
	return i18n.Msg(id, args...).String(c)
}

// approvalRequiredMessage is the one diagnostic the engine composes from a
// catalog entry plus the approval's own label, so the sentence and the label
// follow the reader's language together.
func approvalRequiredMessage(c *i18n.Catalog, kind ApprovalKind) string {
	if kind == ApprovalInstall {
		return msgText(c, msgApprovalRequiredInstall)
	}
	return msgText(c, msgApprovalRequired, c.Text(kind.MsgID()))
}

func approvalRequiredActions(c *i18n.Catalog, kind ApprovalKind) []string {
	switch kind {
	case ApprovalInstall:
		return []string{
			msgText(c, msgApprovalInstallActionOne),
			msgText(c, msgApprovalInstallActionTwo),
			msgText(c, msgApprovalInstallActionThree),
		}
	case ApprovalFileOverwrite:
		return []string{
			msgText(c, msgApprovalFileOverwriteActionOne),
			msgText(c, msgApprovalFileOverwriteActionTwo),
			msgText(c, msgApprovalFileOverwriteActionThree),
		}
	case ApprovalToolUpgrade:
		return []string{
			msgText(c, msgApprovalUpgradeActionOne),
			msgText(c, msgApprovalUpgradeActionTwo),
			msgText(c, msgApprovalUpgradeActionThree),
		}
	}
	return []string{
		msgText(c, msgApprovalRequiredActionOne),
		msgText(c, msgApprovalRequiredActionTwo),
	}
}
