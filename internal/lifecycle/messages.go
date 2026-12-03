package lifecycle

import "github.com/rootmyself/dcraft/internal/i18n"

// Korean user-facing text owned by the lifecycle features.
const (
	msgStageResolveProject = i18n.MsgID("domain.lifecycle.stage.resolve_project")
	msgStageAllocateName   = i18n.MsgID("domain.lifecycle.stage.allocate_name")
	msgStageCoordinate     = i18n.MsgID("domain.lifecycle.stage.coordinate")
	msgStageObserve        = i18n.MsgID("domain.lifecycle.stage.observe")

	// One stage title per action, plus the fallback for an unknown action.
	msgStageUp      = i18n.MsgID("domain.lifecycle.stage.up")
	msgStageStop    = i18n.MsgID("domain.lifecycle.stage.stop")
	msgStageDown    = i18n.MsgID("domain.lifecycle.stage.down")
	msgStageRestart = i18n.MsgID("domain.lifecycle.stage.restart")
	msgStageUnknown = i18n.MsgID("domain.lifecycle.stage.unknown")

	// The action's own name, used inside guidance sentences.
	msgActionUp      = i18n.MsgID("domain.lifecycle.action.start")
	msgActionStop    = i18n.MsgID("domain.lifecycle.action.stop")
	msgActionDown    = i18n.MsgID("domain.lifecycle.action.remove")
	msgActionRestart = i18n.MsgID("domain.lifecycle.action.restart")

	msgUnknownAction         = i18n.MsgID("domain.lifecycle.diagnostic.unsupported_action")
	msgUnknownActionNext     = i18n.MsgID("domain.lifecycle.diagnostic.unsupported_action_next")
	msgNoLifecycle           = i18n.MsgID("domain.lifecycle.diagnostic.not_wired")
	msgNoLifecycleNext       = i18n.MsgID("domain.lifecycle.diagnostic.not_wired_next")
	msgDownIsProjectWide     = i18n.MsgID("domain.lifecycle.diagnostic.down_is_project_wide")
	msgDownIsProjectWideNext = i18n.MsgID("domain.lifecycle.diagnostic.down_is_project_wide_next")

	msgEmptyService          = i18n.MsgID("domain.lifecycle.diagnostic.empty_service")
	msgEmptyServiceNext      = i18n.MsgID("domain.lifecycle.diagnostic.empty_service_next")
	msgUnknownService        = i18n.MsgID("domain.lifecycle.diagnostic.unknown_service")
	msgAvailableServices     = i18n.MsgID("domain.lifecycle.diagnostic.available_services")
	msgUnknownServiceNextOne = i18n.MsgID("domain.lifecycle.diagnostic.unknown_service_next_status")
	msgUnknownServiceNextTwo = i18n.MsgID("domain.lifecycle.diagnostic.unknown_service_next_specify")

	msgNameConflict          = i18n.MsgID("domain.lifecycle.diagnostic.name_conflict")
	msgNameConflictNextOne   = i18n.MsgID("domain.lifecycle.diagnostic.name_conflict_next_name")
	msgNameConflictNextTwo   = i18n.MsgID("domain.lifecycle.diagnostic.name_conflict_next_cleanup")
	msgNameConflictNextThree = i18n.MsgID("domain.lifecycle.diagnostic.name_conflict_next_no_rename")

	msgStackBusy        = i18n.MsgID("domain.lifecycle.diagnostic.stack_busy")
	msgStackBusyNextOne = i18n.MsgID("domain.lifecycle.diagnostic.stack_busy_next_wait")
	msgStackBusyNextTwo = i18n.MsgID("domain.lifecycle.diagnostic.stack_busy_next_no_concurrent")

	msgStateFailed        = i18n.MsgID("domain.lifecycle.diagnostic.state_failed")
	msgStateFailedNextOne = i18n.MsgID("domain.lifecycle.diagnostic.state_failed_next_permissions")
	msgStateFailedNextTwo = i18n.MsgID("domain.lifecycle.diagnostic.state_failed_next_status")

	msgLifecycleFailed = i18n.MsgID("domain.lifecycle.diagnostic.lifecycle_failed")
	msgStateLed        = i18n.MsgID("domain.lifecycle.diagnostic.state_prefix")
	msgStateUnreadable = i18n.MsgID("domain.lifecycle.diagnostic.state_unreadable")
	msgStateEmpty      = i18n.MsgID("domain.lifecycle.state.empty")

	msgObserveFailed = i18n.MsgID("domain.lifecycle.diagnostic.observe_failed")
	msgRenameNotice  = i18n.MsgID("domain.lifecycle.diagnostic.rename_notice")

	msgOwnerEnvironmentSuffix = i18n.MsgID("domain.lifecycle.detail.owner_environment")
	msgOwnerExternalSuffix    = i18n.MsgID("domain.lifecycle.detail.owner_external")
	msgOwnerFolders           = i18n.MsgID("domain.lifecycle.detail.owner_folders")
	msgBusyHolder             = i18n.MsgID("domain.lifecycle.detail.busy_holder")

	msgRecoverUpOne      = i18n.MsgID("domain.lifecycle.next_action.recover_up_status")
	msgRecoverUpTwo      = i18n.MsgID("domain.lifecycle.next_action.recover_up_logs")
	msgRecoverUpThree    = i18n.MsgID("domain.lifecycle.next_action.recover_up_fix")
	msgRecoverStopOne    = i18n.MsgID("domain.lifecycle.next_action.recover_stop_status")
	msgRecoverStopTwo    = i18n.MsgID("domain.lifecycle.next_action.recover_stop_again")
	msgRecoverDownOne    = i18n.MsgID("domain.lifecycle.next_action.recover_down_status")
	msgRecoverDownTwo    = i18n.MsgID("domain.lifecycle.next_action.recover_down_again")
	msgRecoverDownThree  = i18n.MsgID("domain.lifecycle.next_action.recover_down_volumes")
	msgRecoverRestartOne = i18n.MsgID("domain.lifecycle.next_action.recover_restart_status")
	msgRecoverRestartTwo = i18n.MsgID("domain.lifecycle.next_action.recover_restart_logs")
	msgRecoverGeneric    = i18n.MsgID("domain.lifecycle.next_action.recover_generic")

	// Counts in the compact state summary.
	msgStateServiceCount    = i18n.MsgID("domain.lifecycle.state.service_count")
	msgStateRunningCount    = i18n.MsgID("domain.lifecycle.state.running_count")
	msgStateStoppedCount    = i18n.MsgID("domain.lifecycle.state.stopped_count")
	msgStateNotCreatedCount = i18n.MsgID("domain.lifecycle.state.not_created_count")
	msgStateHealthyCount    = i18n.MsgID("domain.lifecycle.state.healthy_count")
	msgStateUnverifiedCount = i18n.MsgID("domain.lifecycle.state.unverified_count")
	msgStateUnhealthyCount  = i18n.MsgID("domain.lifecycle.state.unhealthy_count")

	// Successful result text.
	msgDoneUp      = i18n.MsgID("domain.lifecycle.done.up")
	msgDoneStop    = i18n.MsgID("domain.lifecycle.done.stop")
	msgDoneDown    = i18n.MsgID("domain.lifecycle.done.down")
	msgDoneRestart = i18n.MsgID("domain.lifecycle.done.restart")

	msgEffectUp      = i18n.MsgID("domain.lifecycle.help_effect_up")
	msgEffectStop    = i18n.MsgID("domain.lifecycle.help_effect_stop")
	msgEffectDown    = i18n.MsgID("domain.lifecycle.help_effect_down")
	msgEffectRestart = i18n.MsgID("domain.lifecycle.help_effect_restart")

	msgProjectLabel   = i18n.MsgID("domain.lifecycle.project.label")
	msgFolderLabel    = i18n.MsgID("domain.lifecycle.folder.label")
	msgScopeLabel     = i18n.MsgID("domain.lifecycle.scope.label")
	msgScopeStack     = i18n.MsgID("domain.lifecycle.scope.stack")
	msgScopeServices  = i18n.MsgID("domain.lifecycle.scope.services")
	msgEffectLabel    = i18n.MsgID("domain.lifecycle.effect.label")
	msgStateLabel     = i18n.MsgID("domain.lifecycle.state.label")
	msgNoticesLabel   = i18n.MsgID("domain.lifecycle.notices.label")
	msgNextLabel      = i18n.MsgID("domain.lifecycle.next_actions.label")
	msgStateMissing   = i18n.MsgID("domain.lifecycle.state.missing")
	msgNoPayload      = i18n.MsgID("domain.lifecycle.diagnostic.no_payload")
	msgNameAuto       = i18n.MsgID("domain.lifecycle.name_source.auto")
	msgNameExplicit   = i18n.MsgID("domain.lifecycle.name_source.explicit")
	msgNameConfigured = i18n.MsgID("domain.lifecycle.name_source.configured")
	msgNameExisting   = i18n.MsgID("domain.lifecycle.name_source.existing")
	msgNameUnknown    = i18n.MsgID("domain.lifecycle.name_source.unknown")

	msgNextStatus         = i18n.MsgID("domain.lifecycle.next_action.status")
	msgNextStop           = i18n.MsgID("domain.lifecycle.next_action.stop")
	msgNextDown           = i18n.MsgID("domain.lifecycle.next_action.down")
	msgNextUp             = i18n.MsgID("domain.lifecycle.next_action.up")
	msgNextRestartToApply = i18n.MsgID("domain.lifecycle.next_action.restart_to_apply")
	msgNextVolumesKept    = i18n.MsgID("domain.lifecycle.next_action.volumes_kept")
	msgNextObserveFailed  = i18n.MsgID("domain.lifecycle.next_action.observe_failed")

	// The same four actions in the interactive screen's own terms. A reader who
	// works only in the TUI has no reason to type the command, so the document
	// names the menu entry instead. "메뉴" is the footer key that returns here.
	msgDocNextStatus         = i18n.MsgID("domain.lifecycle.next_action.doc_status")
	msgDocNextStop           = i18n.MsgID("domain.lifecycle.next_action.doc_stop")
	msgDocNextDown           = i18n.MsgID("domain.lifecycle.next_action.doc_down")
	msgDocNextUp             = i18n.MsgID("domain.lifecycle.next_action.doc_up")
	msgDocNextRestartToApply = i18n.MsgID("domain.lifecycle.next_action.doc_restart_to_apply")
	msgDocNextObserveFailed  = i18n.MsgID("domain.lifecycle.next_action.doc_observe_failed")
)

// TUI document wording. The CLI Present output keeps its own sentences; these
// are only used by the structured document the TUI renders. State and health
// labels come from internal/stack/present so the status screen and this one
// cannot drift apart.
const (
	msgTitle           = i18n.MsgID("domain.lifecycle.title")
	msgColumnService   = i18n.MsgID("domain.lifecycle.column.service")
	msgColumnState     = i18n.MsgID("domain.lifecycle.column.state")
	msgColumnInstances = i18n.MsgID("domain.lifecycle.column.instances")
	msgColumnHealth    = i18n.MsgID("domain.lifecycle.column.health")
	msgColumnImage     = i18n.MsgID("domain.lifecycle.column.image")
	msgColumnPort      = i18n.MsgID("domain.lifecycle.column.port")
	msgNoPort          = "-"
	msgAllInterfaces   = i18n.MsgID("domain.lifecycle.port.all_interfaces")
	msgDynamicPort     = i18n.MsgID("domain.lifecycle.port.dynamic")
	msgConfiguredPort  = i18n.MsgID("domain.lifecycle.port.configured")

	// The notices badge counts reports the operation attached to its result.
	msgBadgeNotices = i18n.MsgID("domain.lifecycle.badge.notices")
)
