package rollback

import "github.com/rootmyself/dcraft/internal/i18n"

// Korean user-facing text owned by the rollback feature. Command names, flag
// values and machine categories stay English.
const (
	msgStageLoadRecord = i18n.MsgID("domain.rollback.stage.load_record")
	msgStagePrecheck   = i18n.MsgID("domain.rollback.stage.precheck")
	msgStageApply      = i18n.MsgID("domain.rollback.stage.apply")
	msgStageVerify     = i18n.MsgID("domain.rollback.stage.verify")
	msgStageReport     = i18n.MsgID("domain.rollback.stage.report")

	msgNoController    = i18n.MsgID("domain.rollback.diagnostic.no_controller")
	msgNoControllerAct = i18n.MsgID("domain.rollback.next_action.no_controller_act")
	msgNoState         = i18n.MsgID("domain.rollback.diagnostic.no_state")
	msgNoStateAct      = i18n.MsgID("domain.rollback.next_action.no_state_act")

	msgNoRecord     = i18n.MsgID("domain.rollback.diagnostic.no_record")
	msgNoRecordAct1 = i18n.MsgID("domain.rollback.diagnostic.no_record_act1")
	msgNoRecordAct2 = i18n.MsgID("domain.rollback.diagnostic.no_record_act2")
	msgNoRecordAct3 = i18n.MsgID("domain.rollback.diagnostic.no_record_act3")

	msgRecordInvalid = i18n.MsgID("domain.rollback.diagnostic.record_invalid")
	msgRecordAct1    = i18n.MsgID("domain.rollback.diagnostic.record_act1")
	msgRecordAct2    = i18n.MsgID("domain.rollback.diagnostic.record_act2")

	msgInputMissing = i18n.MsgID("domain.rollback.diagnostic.input_missing")
	msgInputAct1    = i18n.MsgID("domain.rollback.diagnostic.input_act1")
	msgInputAct2    = i18n.MsgID("domain.rollback.diagnostic.input_act2")

	msgImageMissing = i18n.MsgID("domain.rollback.diagnostic.image_missing")
	msgImageAct1    = i18n.MsgID("domain.rollback.diagnostic.image_act1")
	msgImageAct2    = i18n.MsgID("domain.rollback.diagnostic.image_act2")

	msgImageIDMissing  = i18n.MsgID("domain.rollback.diagnostic.image_i_d_missing")
	msgImageTagMissing = i18n.MsgID("domain.rollback.diagnostic.image_tag_missing")
	msgImageTagMoved   = i18n.MsgID("domain.rollback.diagnostic.image_tag_moved")

	msgSecretUnavailable = i18n.MsgID("domain.rollback.diagnostic.secret_unavailable")
	msgSecretAct1        = i18n.MsgID("domain.rollback.diagnostic.secret_act1")
	msgSecretAct2        = i18n.MsgID("domain.rollback.diagnostic.secret_act2")

	msgApplyFailed  = i18n.MsgID("domain.rollback.diagnostic.apply_failed")
	msgApplyAct1    = i18n.MsgID("domain.rollback.diagnostic.apply_act1")
	msgApplyAct2    = i18n.MsgID("domain.rollback.diagnostic.apply_act2")
	msgApplyAct3    = i18n.MsgID("domain.rollback.diagnostic.apply_act3")
	msgStateUnknown = i18n.MsgID("domain.rollback.diagnostic.state_unknown")

	msgVerifyImageMismatch = i18n.MsgID("domain.rollback.diagnostic.verify_image_mismatch")
	msgVerifyImageDetail   = i18n.MsgID("domain.rollback.diagnostic.verify_image_detail")
	msgVerifyAct1          = i18n.MsgID("domain.rollback.diagnostic.verify_act1")
	msgVerifyAct2          = i18n.MsgID("domain.rollback.diagnostic.verify_act2")

	msgReadinessFailed  = i18n.MsgID("domain.rollback.diagnostic.readiness_failed")
	msgReadinessTimeout = i18n.MsgID("domain.rollback.diagnostic.readiness_timeout")
	msgReadinessAct1    = i18n.MsgID("domain.rollback.diagnostic.readiness_act1")
	msgReadinessAct2    = i18n.MsgID("domain.rollback.diagnostic.readiness_act2")
	msgReadinessAct3    = i18n.MsgID("domain.rollback.diagnostic.readiness_act3")
	msgHealthStarting   = i18n.MsgID("domain.rollback.diagnostic.health_starting")
	msgStateNoContainer = i18n.MsgID("domain.rollback.diagnostic.state_no_container")
	msgStateRestarting  = i18n.MsgID("domain.rollback.diagnostic.state_restarting")

	msgStackBusy     = i18n.MsgID("domain.rollback.diagnostic.stack_busy")
	msgStackBusyAct1 = i18n.MsgID("domain.rollback.diagnostic.stack_busy_act1")
	msgStackBusyAct2 = i18n.MsgID("domain.rollback.diagnostic.stack_busy_act2")

	msgStateFailed = i18n.MsgID("domain.rollback.diagnostic.state_failed")
	msgStateAct1   = i18n.MsgID("domain.rollback.diagnostic.state_act1")
	msgStateAct2   = i18n.MsgID("domain.rollback.diagnostic.state_act2")

	msgInvalidTimeout    = i18n.MsgID("domain.rollback.diagnostic.invalid_timeout")
	msgInvalidTimeoutAct = i18n.MsgID("domain.rollback.next_action.invalid_timeout_act")

	msgProjectNameConflict    = i18n.MsgID("domain.rollback.diagnostic.project_name_conflict")
	msgProjectNameConflictAct = i18n.MsgID("domain.rollback.next_action.project_name_conflict_act")

	msgPlanHeader           = i18n.MsgID("domain.rollback.diagnostic.plan_header")
	msgSuccessFolder        = i18n.MsgID("domain.rollback.diagnostic.success_folder")
	msgSuccessFiles         = i18n.MsgID("domain.rollback.diagnostic.success_files")
	msgSuccessEnvFiles      = i18n.MsgID("domain.rollback.diagnostic.success_env_files")
	msgSuccessProfiles      = i18n.MsgID("domain.rollback.diagnostic.success_profiles")
	msgSuccessProject       = i18n.MsgID("domain.rollback.diagnostic.success_project")
	msgSuccessEnv           = i18n.MsgID("domain.rollback.diagnostic.success_env")
	msgSuccessRecorded      = i18n.MsgID("domain.rollback.diagnostic.success_recorded")
	msgSuccessServices      = i18n.MsgID("domain.rollback.diagnostic.success_services")
	msgPlanImages           = i18n.MsgID("domain.rollback.diagnostic.plan_images")
	msgPlanApply            = i18n.MsgID("domain.rollback.diagnostic.plan_apply")
	msgPlanApplyValue       = i18n.MsgID("domain.rollback.diagnostic.plan_apply_value")
	msgPlanApproval         = i18n.MsgID("domain.rollback.diagnostic.plan_approval")
	msgPlanInterrupt        = i18n.MsgID("domain.rollback.diagnostic.plan_interrupt")
	msgPlanNotRestored      = i18n.MsgID("domain.rollback.diagnostic.plan_not_restored")
	msgPlanNotRestoredValue = i18n.MsgID("domain.rollback.diagnostic.plan_not_restored_value")
	msgPlanRecordNote       = i18n.MsgID("domain.rollback.diagnostic.plan_record_note")
	msgPlanRepeatNote       = i18n.MsgID("domain.rollback.diagnostic.plan_repeat_note")
	msgPlanDisclaimer       = i18n.MsgID("domain.rollback.diagnostic.plan_disclaimer")
	msgPlanExtra            = i18n.MsgID("domain.rollback.diagnostic.plan_extra")
	msgPlanOrphans          = i18n.MsgID("domain.rollback.diagnostic.plan_orphans")

	msgSuccessHeader     = i18n.MsgID("domain.rollback.diagnostic.success_header")
	msgSuccessUnverified = i18n.MsgID("domain.rollback.diagnostic.success_unverified")
	msgSuccessWork       = i18n.MsgID("domain.rollback.diagnostic.success_work")
	msgSuccessReadiness  = i18n.MsgID("domain.rollback.diagnostic.success_readiness")
	msgSuccessRecord     = i18n.MsgID("domain.rollback.diagnostic.success_record")
	msgSuccessRecordKept = i18n.MsgID("domain.rollback.diagnostic.success_record_kept")
	msgSuccessNone       = i18n.MsgID("domain.rollback.diagnostic.success_none")
	msgSuccessNext       = i18n.MsgID("domain.rollback.diagnostic.success_next")
	msgSuccessNextStatus = i18n.MsgID("domain.rollback.diagnostic.success_next_status")
	msgSuccessNextUpdate = i18n.MsgID("domain.rollback.diagnostic.success_next_update")
	msgSuccessNextData   = i18n.MsgID("domain.rollback.diagnostic.success_next_data")
	msgSuccessAlready    = i18n.MsgID("domain.rollback.diagnostic.success_already")

	msgColumnService     = i18n.MsgID("domain.rollback.diagnostic.column_service")
	msgColumnImage       = i18n.MsgID("domain.rollback.diagnostic.column_image")
	msgColumnTag         = i18n.MsgID("domain.rollback.diagnostic.column_tag")
	msgColumnStatus      = i18n.MsgID("domain.rollback.diagnostic.column_status")
	msgColumnDetail      = i18n.MsgID("domain.rollback.diagnostic.column_detail")
	msgReadinessRestarts = i18n.MsgID("domain.rollback.diagnostic.readiness_restarts")
	msgReadinessExitCode = i18n.MsgID("domain.rollback.diagnostic.readiness_exit_code")
)
