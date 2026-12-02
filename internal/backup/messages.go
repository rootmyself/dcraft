package backup

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text owned by the backup feature and its shared contract.
// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.backup.title")
	msgSummary = i18n.Msg("feature.backup.summary")
	msgUsage   = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft backup --volume <"},
			{Arg: core.UsageArgVolume},
			{Literal: "> --bind <"},
			{Arg: core.UsageArgHostFolder},
			{Literal: "> --image <"},
			{Arg: core.UsageArgService},
			{Literal: "> --output <"},
			{Arg: core.UsageArgFolder},
			{Literal: "> [--path <"},
			{Arg: core.UsageArgStackFolder},
			{Literal: ">]\n\n"},
		},
		Note: i18n.Msg("feature.backup.usage.note"),
	}

	msgWizardTitle        = i18n.Msg("feature.backup.wizard.title")
	msgWizardSourceTitle  = i18n.Msg("feature.backup.wizard.sources.title")
	msgWizardSourcePrompt = i18n.Msg("feature.backup.wizard.sources.prompt")
	msgWizardOutputTitle  = i18n.Msg("feature.backup.wizard.output.title")
	msgWizardOutputPrompt = i18n.Msg("feature.backup.wizard.output.prompt")
	msgWizardOutputHint   = i18n.Msg("feature.backup.wizard.output.hint")
)

const (
	msgNoBackend       = i18n.MsgID("domain.backup.diagnostic.no_backend")
	msgNoBackendAction = i18n.MsgID("domain.backup.next_action.no_backend_action")

	msgStageOutput        = i18n.MsgID("domain.backup.stage.output")
	msgStageCoordinate    = i18n.MsgID("domain.backup.stage.coordinate")
	msgStageResolve       = i18n.MsgID("domain.backup.stage.resolve")
	msgStageDiscover      = i18n.MsgID("domain.backup.stage.discover")
	msgStageRecheck       = i18n.MsgID("domain.backup.stage.recheck")
	msgStageCheckPaths    = i18n.MsgID("domain.backup.stage.check_paths")
	msgStageConsumers     = i18n.MsgID("domain.backup.stage.consumers")
	msgStageStop          = i18n.MsgID("domain.backup.stage.stop")
	msgStageArchive       = i18n.MsgID("domain.backup.stage.archive")
	msgStageArchiveBind   = i18n.MsgID("domain.backup.stage.archive_bind")
	msgStageArchiveImage  = i18n.MsgID("domain.backup.stage.archive_image")
	msgStageVerifyArchive = i18n.MsgID("domain.backup.stage.verify_archive")
	msgStagePublish       = i18n.MsgID("domain.backup.stage.publish")
	msgStageRestoreState  = i18n.MsgID("domain.backup.stage.restore_state")
	msgStageComplete      = i18n.MsgID("domain.backup.stage.complete")
	msgStageSpace         = i18n.MsgID("domain.backup.stage.space")

	msgOutputRequired       = i18n.MsgID("domain.backup.diagnostic.output_required")
	msgOutputRequiredAction = i18n.MsgID("domain.backup.next_action.output_required_action")
	msgOutputUsageAction    = i18n.MsgID("domain.backup.next_action.output_usage_action")

	msgOutputInvalid       = i18n.MsgID("domain.backup.diagnostic.output_invalid")
	msgOutputInvalidAction = i18n.MsgID("domain.backup.next_action.output_invalid_action")

	msgSourceRequired       = i18n.MsgID("domain.backup.diagnostic.source_required")
	msgSourceRequiredAction = i18n.MsgID("domain.backup.next_action.source_required_action")
	msgSourceListAction     = i18n.MsgID("domain.backup.next_action.source_list_action")

	msgVolumeUnknown       = i18n.MsgID("domain.backup.diagnostic.volume_unknown")
	msgVolumeUnknownAction = i18n.MsgID("domain.backup.next_action.volume_unknown_action")

	msgVolumeUnsupported       = i18n.MsgID("domain.backup.diagnostic.volume_unsupported")
	msgVolumeUnsupportedAction = i18n.MsgID("domain.backup.next_action.volume_unsupported_action")

	msgBindUnknown               = i18n.MsgID("domain.backup.diagnostic.bind_unknown")
	msgBindUnknownAction         = i18n.MsgID("domain.backup.next_action.bind_unknown_action")
	msgBindAmbiguous             = i18n.MsgID("domain.backup.diagnostic.bind_ambiguous")
	msgBindAmbiguousAction       = i18n.MsgID("domain.backup.next_action.bind_ambiguous_action")
	msgBindInsteadOfVolumeAction = i18n.MsgID("domain.backup.next_action.bind_instead_of_volume_action")

	msgBindInvalid            = i18n.MsgID("domain.backup.diagnostic.bind_invalid")
	msgBindArchiveFailed      = i18n.MsgID("domain.backup.diagnostic.bind_archive_failed")
	msgBindInvalidAction      = i18n.MsgID("domain.backup.next_action.bind_invalid_action")
	msgBindInvalidPermissions = i18n.MsgID("domain.backup.diagnostic.bind_invalid_permissions")
	msgBindOutputInside       = i18n.MsgID("domain.backup.diagnostic.bind_output_inside")
	msgBindOutputInsideAction = i18n.MsgID("domain.backup.next_action.bind_output_inside_action")
	msgBindOutputInsideNoStop = i18n.MsgID("domain.backup.diagnostic.bind_output_inside_no_stop")
	msgBindRootUnsafe         = i18n.MsgID("domain.backup.diagnostic.bind_root_unsafe")
	msgBindRootUnsafeAction   = i18n.MsgID("domain.backup.next_action.bind_root_unsafe_action")

	msgImageUnknown           = i18n.MsgID("domain.backup.diagnostic.image_unknown")
	msgImageUnknownAction     = i18n.MsgID("domain.backup.next_action.image_unknown_action")
	msgImageBuildOnly         = i18n.MsgID("domain.backup.diagnostic.image_build_only")
	msgImageBuildOnlyAction   = i18n.MsgID("domain.backup.next_action.image_build_only_action")
	msgImageInspectFailed     = i18n.MsgID("domain.backup.diagnostic.image_inspect_failed")
	msgImageInspectFailedAct  = i18n.MsgID("domain.backup.next_action.image_inspect_failed_act")
	msgImageSaveFailed        = i18n.MsgID("domain.backup.diagnostic.image_save_failed")
	msgImageSaveFailedAction  = i18n.MsgID("domain.backup.next_action.image_save_failed_action")
	msgImageSpaceInsufficient = i18n.MsgID("domain.backup.diagnostic.image_space_insufficient")
	msgImageSpaceAction       = i18n.MsgID("domain.backup.next_action.image_space_action")
	msgImageSpaceDetail       = i18n.MsgID("domain.backup.diagnostic.image_space_detail")
	msgImageNoStopNotice      = i18n.MsgID("domain.backup.diagnostic.image_no_stop_notice")
	msgImageNoBuildNotice     = i18n.MsgID("domain.backup.diagnostic.image_no_build_notice")
	msgImagePlanLine          = i18n.MsgID("domain.backup.diagnostic.image_plan_line")
	msgImagePlanRef           = i18n.MsgID("domain.backup.diagnostic.image_plan_ref")
	msgImagePlanSize          = i18n.MsgID("domain.backup.diagnostic.image_plan_size")

	msgSelectionChanged       = i18n.MsgID("domain.backup.diagnostic.selection_changed")
	msgSelectionChangedBefore = i18n.MsgID("domain.backup.diagnostic.selection_changed_before")
	msgSelectionChangedAfter  = i18n.MsgID("domain.backup.diagnostic.selection_changed_after")
	msgSelectionChangedAction = i18n.MsgID("domain.backup.next_action.selection_changed_action")

	msgConsumerUnsafe       = i18n.MsgID("domain.backup.diagnostic.consumer_unsafe")
	msgConsumerUnsafeAction = i18n.MsgID("domain.backup.next_action.consumer_unsafe_action")
	msgConsumerUnsafeNoStop = i18n.MsgID("domain.backup.diagnostic.consumer_unsafe_no_stop")
	msgConsumerUnsafeRetry  = i18n.MsgID("domain.backup.diagnostic.consumer_unsafe_retry")

	msgPausedUnsafe       = i18n.MsgID("domain.backup.diagnostic.paused_unsafe")
	msgPausedUnsafeAction = i18n.MsgID("domain.backup.next_action.paused_unsafe_action")
	msgPausedUnsafeNoStop = i18n.MsgID("domain.backup.diagnostic.paused_unsafe_no_stop")

	msgIdentityFailed       = i18n.MsgID("domain.backup.diagnostic.identity_failed")
	msgIdentityFailedAction = i18n.MsgID("domain.backup.next_action.identity_failed_action")

	msgStopFailed       = i18n.MsgID("domain.backup.diagnostic.stop_failed")
	msgStopFailedAction = i18n.MsgID("domain.backup.next_action.stop_failed_action")
	msgStopFailedNoData = i18n.MsgID("domain.backup.diagnostic.stop_failed_no_data")

	msgArchiveFailed       = i18n.MsgID("domain.backup.diagnostic.archive_failed")
	msgArchiveFailedAction = i18n.MsgID("domain.backup.next_action.archive_failed_action")
	msgArchiveDiskFull     = i18n.MsgID("domain.backup.diagnostic.archive_disk_full")
	msgArchiveDiskFullNext = i18n.MsgID("domain.backup.diagnostic.archive_disk_full_next")
	msgArchiveReadFailed   = i18n.MsgID("domain.backup.diagnostic.archive_read_failed")
	msgArchiveReadRead     = i18n.MsgID("domain.backup.diagnostic.archive_read_read")

	msgIntegrityFailed       = i18n.MsgID("domain.backup.diagnostic.integrity_failed")
	msgIntegrityFailedAction = i18n.MsgID("domain.backup.next_action.integrity_failed_action")

	msgCompleteFailed       = i18n.MsgID("domain.backup.diagnostic.complete_failed")
	msgCompleteFailedAction = i18n.MsgID("domain.backup.next_action.complete_failed_action")
	msgPublishFailed        = i18n.MsgID("domain.backup.diagnostic.publish_failed")
	msgPublishFailedAction  = i18n.MsgID("domain.backup.next_action.publish_failed_action")

	msgRestoreFailed       = i18n.MsgID("domain.backup.diagnostic.restore_failed")
	msgRestoreFailedAction = i18n.MsgID("domain.backup.next_action.restore_failed_action")
	msgRestoreFailedData   = i18n.MsgID("domain.backup.diagnostic.restore_failed_data")

	msgPublishedRemain  = i18n.MsgID("domain.backup.diagnostic.published_remain")
	msgPublishedInvalid = i18n.MsgID("domain.backup.diagnostic.published_invalid")
	msgPartialCleaned   = i18n.MsgID("domain.backup.diagnostic.partial_cleaned")
	msgPartialKept      = i18n.MsgID("domain.backup.diagnostic.partial_kept")
	msgPartialLocation  = i18n.MsgID("domain.backup.diagnostic.partial_location")

	msgSensitiveNotice       = i18n.MsgID("domain.backup.diagnostic.sensitive_notice")
	msgOwnershipNote         = i18n.MsgID("domain.backup.diagnostic.ownership_note")
	msgBindOwnershipNote     = i18n.MsgID("domain.backup.diagnostic.bind_ownership_note")
	msgImageOwnershipNote    = i18n.MsgID("domain.backup.diagnostic.image_ownership_note")
	msgHelperImageNotice     = i18n.MsgID("domain.backup.diagnostic.helper_image_notice")
	msgBindHostArchiveNotice = i18n.MsgID("domain.backup.diagnostic.bind_host_archive_notice")
	msgNoAutoDeleteNote      = i18n.MsgID("domain.backup.diagnostic.no_auto_delete_note")
	msgExcludedNotice        = i18n.MsgID("domain.backup.diagnostic.excluded_notice")
	msgStoppedOnlyOurs       = i18n.MsgID("domain.backup.diagnostic.stopped_only_ours")

	msgDoneHeader = i18n.MsgID("domain.backup.diagnostic.done_header")
	msgSizeLabel  = i18n.MsgID("domain.backup.diagnostic.size_label")

	// The interactive document's own labels. The CLI keeps the sentence form in
	// present.go; these are the label/value pairs of the structured screen.
	msgProjectLabel   = i18n.MsgID("domain.backup.diagnostic.project_label")
	msgOutputLabel    = i18n.MsgID("domain.backup.diagnostic.output_label")
	msgSourcesLabel   = i18n.MsgID("domain.backup.diagnostic.sources_label")
	msgServicesLabel  = i18n.MsgID("domain.backup.diagnostic.services_label")
	msgStoppedLabel   = i18n.MsgID("domain.backup.diagnostic.stopped_label")
	msgRestartedLabel = i18n.MsgID("domain.backup.diagnostic.restarted_label")
	msgColumnSource   = i18n.MsgID("domain.backup.diagnostic.column_source")
	msgColumnState    = i18n.MsgID("domain.backup.diagnostic.column_state")
	msgColumnPath     = i18n.MsgID("domain.backup.diagnostic.column_path")
	msgColumnSize     = i18n.MsgID("domain.backup.diagnostic.column_size")
	msgColumnEntries  = i18n.MsgID("domain.backup.diagnostic.column_entries")
	// msgColumnImagePayload stands in for the file count on an image row: an
	// image artifact has no directory tree.
	msgColumnImagePayload = i18n.MsgID("domain.backup.diagnostic.column_image_payload")
	msgComplete           = i18n.MsgID("domain.backup.diagnostic.complete")
	msgIncomplete         = i18n.MsgID("domain.backup.diagnostic.incomplete")
	msgNoPayload          = i18n.MsgID("domain.backup.diagnostic.no_payload")

	// The three statements the interactive screen keeps. They change a later
	// decision; the rest of the CLI notice list describes this run.
	msgTUIDataRisk        = i18n.MsgID("domain.backup.diagnostic.t_u_i_data_risk")
	msgTUIHostFolderLimit = i18n.MsgID("domain.backup.diagnostic.t_u_i_host_folder_limit")
	msgTUIKeepOld         = i18n.MsgID("domain.backup.diagnostic.t_u_i_keep_old")
	msgFilesLabel         = i18n.MsgID("domain.backup.diagnostic.files_label")

	msgPlanHeader   = i18n.MsgID("domain.backup.diagnostic.plan_header")
	msgPlanProject  = i18n.MsgID("domain.backup.diagnostic.plan_project")
	msgPlanOutput   = i18n.MsgID("domain.backup.diagnostic.plan_output")
	msgPlanFormat   = i18n.MsgID("domain.backup.diagnostic.plan_format")
	msgPlanSources  = i18n.MsgID("domain.backup.diagnostic.plan_sources")
	msgPlanServices = i18n.MsgID("domain.backup.diagnostic.plan_services")
	msgPlanRunning  = i18n.MsgID("domain.backup.diagnostic.plan_running")
	msgPlanStopped  = i18n.MsgID("domain.backup.diagnostic.plan_stopped")
	// One step line per selection shape: the text must never promise a stop
	// that this run does not perform.
	msgPlanStepImageOnly = i18n.MsgID("domain.backup.diagnostic.plan_step_image_only")
	msgPlanStepNoStop    = i18n.MsgID("domain.backup.diagnostic.plan_step_no_stop")
	msgPlanStopStep      = i18n.MsgID("domain.backup.diagnostic.plan_stop_step")
	msgPlanHelper        = i18n.MsgID("domain.backup.diagnostic.plan_helper")
	msgPlanHostTar       = i18n.MsgID("domain.backup.diagnostic.plan_host_tar")
	msgPlanSensitive     = i18n.MsgID("domain.backup.diagnostic.plan_sensitive")
	msgPlanNoAutoDelete  = i18n.MsgID("domain.backup.diagnostic.plan_no_auto_delete")
	msgPlanNoneRunning   = i18n.MsgID("domain.backup.diagnostic.plan_none_running")
	msgPlanCreateDir     = i18n.MsgID("domain.backup.diagnostic.plan_create_dir")
	msgPlanOutputExists  = i18n.MsgID("domain.backup.diagnostic.plan_output_exists")
	msgPlanLock          = i18n.MsgID("domain.backup.diagnostic.plan_lock")
	msgPlanConsumerOther = i18n.MsgID("domain.backup.diagnostic.plan_consumer_other")
	msgPlanSharedNone    = i18n.MsgID("domain.backup.diagnostic.plan_shared_none")
	msgPlanSharedSome    = i18n.MsgID("domain.backup.diagnostic.plan_shared_some")
	msgPlanBindOwnership = i18n.MsgID("domain.backup.diagnostic.plan_bind_ownership")
)

// Exported user-facing text for the registration unit.
var (
	MsgTitle           = msgTitle
	MsgSummary         = msgSummary
	MsgUsage           = msgUsage
	MsgNoBackend       = msgNoBackend
	MsgNoBackendAction = msgNoBackendAction
)

const (
	msgWizardOutputDefault  = i18n.MsgID("domain.backup.diagnostic.wizard_output_default")
	msgWizardRecheck        = i18n.MsgID("domain.backup.diagnostic.wizard_recheck")
	msgWizardImagePrefix    = i18n.MsgID("domain.backup.diagnostic.wizard_image_prefix")
	msgWizardImageNoStop    = i18n.MsgID("domain.backup.diagnostic.wizard_image_no_stop")
	msgWizardImageBuildOnly = i18n.MsgID("domain.backup.diagnostic.wizard_image_build_only")
)
