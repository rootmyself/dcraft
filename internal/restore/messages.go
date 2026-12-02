package restore

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text owned by the restore feature and the shared safe
// replacement contract. Machine values (stage names, data_state, JSON keys and
// diagnostics categories) stay English.
// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	MsgTitle   = i18n.Msg("feature.restore.title")
	MsgSummary = i18n.Msg("feature.restore.summary")
	MsgUsage   = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft restore --backup <"},
			{Arg: core.UsageArgBackup},
			{Literal: "> [--volume <"},
			{Arg: core.UsageArgVolume},
			{Literal: "> | --bind <"},
			{Arg: core.UsageArgBind},
			{Literal: "> | --replace-image] [--safety-output <"},
			{Arg: core.UsageArgFolder},
			{Literal: ">] [--allow-path-mismatch] [--approve data_restore] [--path <"},
			{Arg: core.UsageArgStackFolder},
			{Literal: ">]\n\n"},
		},
		Note: i18n.Msg("feature.restore.usage.note"),
	}

	msgWizardTitle       = i18n.Msg("feature.restore.wizard.title")
	msgWizardArtifact    = i18n.Msg("feature.restore.wizard.artifact.title")
	msgWizardArtifactWhy = i18n.Msg("feature.restore.wizard.artifact.prompt")
	msgWizardTarget      = i18n.Msg("feature.restore.wizard.target.title")
	msgWizardTargetWhy   = i18n.Msg("feature.restore.wizard.target.prompt")
	msgWizardTargetAuto  = i18n.Msg("feature.restore.wizard.target.auto")
	msgWizardSafety      = i18n.Msg("feature.restore.wizard.safety.title")
	msgWizardSafetyWhy   = i18n.Msg("feature.restore.wizard.safety.prompt")
	msgWizardRecheck     = i18n.Msg("feature.restore.wizard.safety.hint")
)

const (
	msgNoBackend       = i18n.MsgID("domain.restore.diagnostic.no_backend")
	msgNoBackendAction = i18n.MsgID("domain.restore.next_action.no_backend_action")

	msgStageValidate     = i18n.MsgID("domain.restore.stage.validate")
	msgStageCoordinate   = i18n.MsgID("domain.restore.stage.coordinate")
	msgStageResolve      = i18n.MsgID("domain.restore.stage.resolve")
	msgStageSelect       = i18n.MsgID("domain.restore.stage.select")
	msgStagePreview      = i18n.MsgID("domain.restore.stage.preview")
	msgStageConsumers    = i18n.MsgID("domain.restore.stage.consumers")
	msgStageSafetyCheck  = i18n.MsgID("domain.restore.stage.safety_check")
	msgStageStop         = i18n.MsgID("domain.restore.stage.stop")
	msgStageSafetyBackup = i18n.MsgID("domain.restore.stage.safety_backup")
	msgStageReplace      = i18n.MsgID("domain.restore.stage.replace")
	msgStageVerify       = i18n.MsgID("domain.restore.stage.verify")
	msgStageRestoreState = i18n.MsgID("domain.restore.stage.restore_state")

	msgBackupRequired       = i18n.MsgID("domain.restore.diagnostic.backup_required")
	msgBackupRequiredAction = i18n.MsgID("domain.restore.next_action.backup_required_action")
	msgBackupUsageAction    = i18n.MsgID("domain.restore.next_action.backup_usage_action")

	msgArtifactInvalid       = i18n.MsgID("domain.restore.diagnostic.artifact_invalid")
	msgArtifactInvalidAction = i18n.MsgID("domain.restore.next_action.artifact_invalid_action")
	msgIntegrityFailed       = i18n.MsgID("domain.restore.diagnostic.integrity_failed")
	msgIntegrityFailedAction = i18n.MsgID("domain.restore.next_action.integrity_failed_action")

	msgTargetUnsupported       = i18n.MsgID("domain.restore.diagnostic.target_unsupported")
	msgTargetUnsupportedAction = i18n.MsgID("domain.restore.next_action.target_unsupported_action")

	msgTargetMismatch       = i18n.MsgID("domain.restore.diagnostic.target_mismatch")
	msgTargetMismatchAction = i18n.MsgID("domain.restore.next_action.target_mismatch_action")

	msgBindUnknown       = i18n.MsgID("domain.restore.diagnostic.bind_unknown")
	msgBindUnknownAction = i18n.MsgID("domain.restore.next_action.bind_unknown_action")

	msgVolumeUnknown       = i18n.MsgID("domain.restore.diagnostic.volume_unknown")
	msgVolumeUnknownAction = i18n.MsgID("domain.restore.next_action.volume_unknown_action")

	msgTargetInvalid       = i18n.MsgID("domain.restore.diagnostic.target_invalid")
	msgTargetInvalidAction = i18n.MsgID("domain.restore.next_action.target_invalid_action")

	msgConsumerUnsafe       = i18n.MsgID("domain.restore.diagnostic.consumer_unsafe")
	msgConsumerUnsafeAction = i18n.MsgID("domain.restore.next_action.consumer_unsafe_action")
	msgPausedUnsafe         = i18n.MsgID("domain.restore.diagnostic.paused_unsafe")
	msgPausedUnsafeAction   = i18n.MsgID("domain.restore.next_action.paused_unsafe_action")

	msgIdentityFailed       = i18n.MsgID("domain.restore.diagnostic.identity_failed")
	msgIdentityFailedAction = i18n.MsgID("domain.restore.next_action.identity_failed_action")

	msgSafetyDirInvalid       = i18n.MsgID("domain.restore.diagnostic.safety_dir_invalid")
	msgSafetyDirInvalidAction = i18n.MsgID("domain.restore.next_action.safety_dir_invalid_action")

	msgSpaceInsufficient       = i18n.MsgID("domain.restore.diagnostic.space_insufficient")
	msgSpaceInsufficientAction = i18n.MsgID("domain.restore.next_action.space_insufficient_action")

	msgStopFailed       = i18n.MsgID("domain.restore.diagnostic.stop_failed")
	msgStopFailedAction = i18n.MsgID("domain.restore.next_action.stop_failed_action")

	msgSafetyFailed       = i18n.MsgID("domain.restore.diagnostic.safety_failed")
	msgSafetyFailedAction = i18n.MsgID("domain.restore.next_action.safety_failed_action")
	msgSafetyPartial      = i18n.MsgID("domain.restore.diagnostic.safety_partial")

	msgReplaceFailed       = i18n.MsgID("domain.restore.diagnostic.replace_failed")
	msgReplaceFailedAction = i18n.MsgID("domain.restore.next_action.replace_failed_action")
	msgVerifyFailed        = i18n.MsgID("domain.restore.diagnostic.verify_failed")
	msgVerifyFailedAction  = i18n.MsgID("domain.restore.next_action.verify_failed_action")

	msgRestoreStateFailed       = i18n.MsgID("domain.restore.diagnostic.restore_state_failed")
	msgRestoreStateFailedAction = i18n.MsgID("domain.restore.next_action.restore_state_failed_action")

	msgDoneHeader          = i18n.MsgID("domain.restore.diagnostic.done_header")
	msgInterrupt           = i18n.MsgID("domain.restore.diagnostic.interrupt")
	msgOverwrite           = i18n.MsgID("domain.restore.diagnostic.overwrite")
	msgSafetyNotice        = i18n.MsgID("domain.restore.diagnostic.safety_notice")
	msgOwnership           = i18n.MsgID("domain.restore.diagnostic.ownership")
	msgBindReplace         = i18n.MsgID("domain.restore.diagnostic.bind_replace")
	msgBindOwnershipNotice = i18n.MsgID("domain.restore.diagnostic.bind_ownership_notice")
	msgNoHooks             = i18n.MsgID("domain.restore.diagnostic.no_hooks")
	msgNoAutoDelete        = i18n.MsgID("domain.restore.diagnostic.no_auto_delete")
	msgOnlyRunning         = i18n.MsgID("domain.restore.diagnostic.only_running")

	msgPreviewHeader       = i18n.MsgID("domain.restore.diagnostic.preview_header")
	msgPreviewProject      = i18n.MsgID("domain.restore.diagnostic.preview_project")
	msgPreviewArtifact     = i18n.MsgID("domain.restore.diagnostic.preview_artifact")
	msgPreviewBackup       = i18n.MsgID("domain.restore.diagnostic.preview_backup")
	msgPreviewTarget       = i18n.MsgID("domain.restore.diagnostic.preview_target")
	msgPreviewBindTarget   = i18n.MsgID("domain.restore.diagnostic.preview_bind_target")
	msgPreviewBindDeclared = i18n.MsgID("domain.restore.diagnostic.preview_bind_declared")
	msgPreviewCurrent      = i18n.MsgID("domain.restore.diagnostic.preview_current")
	msgPreviewCurrentNone  = i18n.MsgID("domain.restore.diagnostic.preview_current_none")
	msgPreviewSafety       = i18n.MsgID("domain.restore.diagnostic.preview_safety")
	msgPreviewServices     = i18n.MsgID("domain.restore.diagnostic.preview_services")
	msgPreviewRunning      = i18n.MsgID("domain.restore.diagnostic.preview_running")
	msgPreviewStopped      = i18n.MsgID("domain.restore.diagnostic.preview_stopped")
	msgPreviewExplicit     = i18n.MsgID("domain.restore.diagnostic.preview_explicit")
	msgPreviewExplicitPath = i18n.MsgID("domain.restore.diagnostic.preview_explicit_path")
	msgPreviewWarnings     = i18n.MsgID("domain.restore.diagnostic.preview_warnings")
	msgPreviewSteps        = i18n.MsgID("domain.restore.diagnostic.preview_steps")
	msgPreviewLock         = i18n.MsgID("domain.restore.diagnostic.preview_lock")
	msgPreviewNone         = i18n.MsgID("domain.restore.diagnostic.preview_none")

	msgWizardArtifactIn  = i18n.MsgID("domain.restore.diagnostic.wizard_artifact_in")
	msgWizardArtifactDef = i18n.MsgID("domain.restore.diagnostic.wizard_artifact_def")
	msgWizardSafetyDef   = i18n.MsgID("domain.restore.diagnostic.wizard_safety_def")

	// The interactive document's own labels. The CLI keeps present.go's sentence
	// form; these are the label/value pairs of the structured screen.
	msgDocProject      = i18n.MsgID("domain.restore.diagnostic.doc_project")
	msgDocBackup       = i18n.MsgID("domain.restore.diagnostic.doc_backup")
	msgDocTarget       = i18n.MsgID("domain.restore.diagnostic.doc_target")
	msgDocDataState    = i18n.MsgID("domain.restore.diagnostic.doc_data_state")
	msgDocSafetyBackup = i18n.MsgID("domain.restore.diagnostic.doc_safety_backup")
	msgDocWarnings     = i18n.MsgID("domain.restore.diagnostic.doc_warnings")
	msgDocNoPayload    = i18n.MsgID("domain.restore.diagnostic.doc_no_payload")
	msgDocWarningCount = i18n.MsgID("domain.restore.diagnostic.doc_warning_count")

	// The statements the interactive screen keeps. They change a later
	// decision; the rest of the CLI notice list describes this run.
	msgTUIReplace         = i18n.MsgID("domain.restore.diagnostic.t_u_i_replace")
	msgTUISafety          = i18n.MsgID("domain.restore.diagnostic.t_u_i_safety")
	msgTUIKeepOld         = i18n.MsgID("domain.restore.diagnostic.t_u_i_keep_old")
	msgTUIOwnershipLimit  = i18n.MsgID("domain.restore.diagnostic.t_u_i_ownership_limit")
	msgTUIHostFolderLimit = i18n.MsgID("domain.restore.diagnostic.t_u_i_host_folder_limit")

	// Exported text for the registration unit.
	MsgNoBackend       = msgNoBackend
	MsgNoBackendAction = msgNoBackendAction

	msgDataStateUntouched  = i18n.MsgID("domain.restore.diagnostic.data_state_untouched")
	msgDataStateUncertain  = i18n.MsgID("domain.restore.diagnostic.data_state_uncertain")
	msgDataStateReplaced   = i18n.MsgID("domain.restore.diagnostic.data_state_replaced")
	msgDataStateLabel      = i18n.MsgID("domain.restore.diagnostic.data_state_label")
	msgStageLabel          = i18n.MsgID("domain.restore.stage.label")
	msgSafetyLocationLabel = i18n.MsgID("domain.restore.diagnostic.safety_location_label")
	msgArtifactLocation    = i18n.MsgID("domain.restore.diagnostic.artifact_location")
	msgRecoveryUntouched   = i18n.MsgID("domain.restore.diagnostic.recovery_untouched")
	msgRecoverySafety      = i18n.MsgID("domain.restore.diagnostic.recovery_safety")
	msgRecoveryUncertain   = i18n.MsgID("domain.restore.diagnostic.recovery_uncertain")
	msgRecoveryNoSafety    = i18n.MsgID("domain.restore.diagnostic.recovery_no_safety")
	msgCanceledWithSafety  = i18n.MsgID("domain.restore.diagnostic.canceled_with_safety")
	msgCanceledUntouched   = i18n.MsgID("domain.restore.diagnostic.canceled_untouched")
	msgCanceledNoSafety    = i18n.MsgID("domain.restore.diagnostic.canceled_no_safety")
	msgCanceledReplaced    = i18n.MsgID("domain.restore.diagnostic.canceled_replaced")
	msgCanceledActionOne   = i18n.MsgID("domain.restore.next_action.canceled_action_one")
	msgCanceledActionTwo   = i18n.MsgID("domain.restore.next_action.canceled_action_two")
)
