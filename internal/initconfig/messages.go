package initconfig

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text owned by the first-run configuration feature.
// Title, Summary and Usage are the Korean registration text consumed by the
// thin feature package.
func Title() i18n.Text   { return msgTitle }
func Summary() i18n.Text { return msgSummary }
func Usage() core.Usage  { return msgUsage }

// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.init.title")
	msgSummary = i18n.Msg("feature.init.summary")
	msgUsage   = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft init --from dockerfile|image ["},
			{Arg: core.UsageArgOption},
			{Literal: "]\n\n"},
		},
		Note: i18n.Msg("feature.init.usage.note"),
	}
)

// Wizard text is owned by the catalog too. The machine option values stay as
// they are; only the labels move.
var (
	msgWizardTitle         = i18n.Msg("feature.init.wizard.title")
	msgWizardModeTitle     = i18n.Msg("feature.init.wizard.mode.title")
	msgWizardModePrompt    = i18n.Msg("feature.init.wizard.mode.prompt")
	msgWizardModeDocker    = i18n.Msg("feature.init.wizard.mode.dockerfile")
	msgWizardModeImage     = i18n.Msg("feature.init.wizard.mode.image")
	msgWizardServiceTitle  = i18n.Msg("feature.init.wizard.service.title")
	msgWizardServicePrompt = i18n.Msg("feature.init.wizard.service.prompt")
	msgWizardServiceHint   = i18n.Msg("feature.init.wizard.service.hint")
	msgWizardContextTitle  = i18n.Msg("feature.init.wizard.context.title")
	msgWizardContextPrompt = i18n.Msg("feature.init.wizard.context.prompt")
	msgWizardContextHint   = i18n.Msg("feature.init.wizard.context.hint")
	msgWizardDockerTitle   = i18n.Msg("feature.init.wizard.dockerfile.title")
	msgWizardDockerPrompt  = i18n.Msg("feature.init.wizard.dockerfile.prompt")
	msgWizardDockerHint    = i18n.Msg("feature.init.wizard.dockerfile.hint")
	msgWizardImageTitle    = i18n.Msg("feature.init.wizard.image.title")
	msgWizardImagePrompt   = i18n.Msg("feature.init.wizard.image.prompt")
	msgWizardImageHint     = i18n.Msg("feature.init.wizard.image.hint")
	msgWizardOutputTitle   = i18n.Msg("feature.init.wizard.output.title")
	msgWizardOutputPrompt  = i18n.Msg("feature.init.wizard.output.prompt")
	msgWizardOutputHint    = i18n.Msg("feature.init.wizard.output.hint")
	msgWizardPortTitle     = i18n.Msg("feature.init.wizard.port.title")
	msgWizardPortPrompt    = i18n.Msg("feature.init.wizard.port.prompt")
	msgWizardPortHint      = i18n.Msg("feature.init.wizard.port.hint")
	msgWizardVolumeTitle   = i18n.Msg("feature.init.wizard.volume.title")
	msgWizardVolumePrompt  = i18n.Msg("feature.init.wizard.volume.prompt")
	msgWizardVolumeHint    = i18n.Msg("feature.init.wizard.volume.hint")
	msgWizardEnvTitle      = i18n.Msg("feature.init.wizard.env.title")
	msgWizardEnvPrompt     = i18n.Msg("feature.init.wizard.env.prompt")
	msgWizardEnvHint       = i18n.Msg("feature.init.wizard.env.hint")
	msgWizardCommandTitle  = i18n.Msg("feature.init.wizard.command.title")
	msgWizardCommandPrompt = i18n.Msg("feature.init.wizard.command.prompt")
	msgWizardCommandHint   = i18n.Msg("feature.init.wizard.command.hint")
	msgWizardRestartTitle  = i18n.Msg("feature.init.wizard.restart.title")
	msgWizardRestartPrompt = i18n.Msg("feature.init.wizard.restart.prompt")
	msgWizardRestartNone   = i18n.Msg("feature.init.wizard.restart.none")
)

const (
	msgStageCollect  = i18n.MsgID("feature.init.stage_collect")
	msgStagePreview  = i18n.MsgID("feature.init.stage_preview")
	msgStageValidate = i18n.MsgID("feature.init.stage_validate")
	msgStageWrite    = i18n.MsgID("feature.init.stage_write")

	msgModeMissing    = i18n.MsgID("feature.init.diagnostic.mode_missing")
	msgModeInvalid    = i18n.MsgID("feature.init.diagnostic.mode_invalid")
	msgServiceMissing = i18n.MsgID("feature.init.diagnostic.service_missing")
	msgServiceInvalid = i18n.MsgID("feature.init.diagnostic.service_invalid")
	msgImageMissing   = i18n.MsgID("feature.init.diagnostic.image_missing")
	msgImageInvalid   = i18n.MsgID("feature.init.diagnostic.image_invalid")
	msgImageModeOnly  = i18n.MsgID("feature.init.diagnostic.image_mode_only")
	msgDockerfileMode = i18n.MsgID("feature.init.diagnostic.dockerfile_mode")
	msgPortInvalid    = i18n.MsgID("feature.init.diagnostic.port_invalid")
	msgVolumeInvalid  = i18n.MsgID("feature.init.diagnostic.volume_invalid")
	msgEnvInvalid     = i18n.MsgID("feature.init.diagnostic.env_invalid")
	msgRestartInvalid = i18n.MsgID("feature.init.diagnostic.restart_invalid")
	msgOutputInvalid  = i18n.MsgID("feature.init.diagnostic.output_invalid")
	msgOutputSymlink  = i18n.MsgID("feature.init.diagnostic.output_symlink")
	msgOutputDir      = i18n.MsgID("feature.init.diagnostic.output_dir")
	msgOutputParent   = i18n.MsgID("feature.init.diagnostic.output_parent")
	msgOutputSpecial  = i18n.MsgID("feature.init.diagnostic.output_special")

	msgContextMissing   = i18n.MsgID("feature.init.diagnostic.context_missing")
	msgContextNotDir    = i18n.MsgID("feature.init.diagnostic.context_not_dir")
	msgDockerfileMiss   = i18n.MsgID("feature.init.diagnostic.dockerfile_miss")
	msgDockerfileNotReg = i18n.MsgID("feature.init.diagnostic.dockerfile_not_reg")

	msgExistingConfig    = i18n.MsgID("feature.init.diagnostic.existing_config")
	msgExistingAction    = i18n.MsgID("feature.init.next_action.existing_action")
	msgExistingOverwrite = i18n.MsgID("feature.init.diagnostic.existing_overwrite")
	msgExistingUntouched = i18n.MsgID("feature.init.diagnostic.existing_untouched")

	msgComposeRejected    = i18n.MsgID("feature.init.diagnostic.compose_rejected")
	msgComposeRejectedAct = i18n.MsgID("feature.init.next_action.compose_rejected_act")
	msgComposeNoFile      = i18n.MsgID("feature.init.diagnostic.compose_no_file")
	msgComposeUnchanged   = i18n.MsgID("feature.init.diagnostic.compose_unchanged")
	msgComposeMissing     = i18n.MsgID("feature.init.diagnostic.compose_missing")
	msgComposeMissingAct  = i18n.MsgID("feature.init.next_action.compose_missing_act")
	msgComposeOutput      = i18n.MsgID("feature.init.diagnostic.compose_output")
	msgComposeServiceMiss = i18n.MsgID("feature.init.diagnostic.compose_service_miss")
	msgComposeNameMiss    = i18n.MsgID("feature.init.diagnostic.compose_name_miss")

	msgSaveFailed                 = i18n.MsgID("feature.init.diagnostic.save_failed")
	msgSaveFailedAct              = i18n.MsgID("feature.init.next_action.save_failed_act")
	msgDestinationChanged         = i18n.MsgID("feature.init.diagnostic.destination_changed")
	msgDestinationChangedActOne   = i18n.MsgID("feature.init.diagnostic.destination_changed_act_one")
	msgDestinationChangedActTwo   = i18n.MsgID("feature.init.diagnostic.destination_changed_act_two")
	msgDestinationChangedActThree = i18n.MsgID("feature.init.diagnostic.destination_changed_act_three")

	msgToolMissing = i18n.MsgID("feature.init.diagnostic.tool_missing")
	msgToolAction  = i18n.MsgID("feature.init.next_action.tool_action")

	msgNextCommand = i18n.MsgID("feature.init.diagnostic.next_command")
	msgNoRun       = i18n.MsgID("feature.init.diagnostic.no_run")
	msgRunInDir    = i18n.MsgID("feature.init.diagnostic.run_in_dir")

	msgNoticeEnvPlain    = i18n.MsgID("feature.init.diagnostic.notice_env_plain")
	msgNoticeExpose      = i18n.MsgID("feature.init.diagnostic.notice_expose")
	msgNoticeEditable    = i18n.MsgID("feature.init.diagnostic.notice_editable")
	msgNoticeOutside     = i18n.MsgID("feature.init.diagnostic.notice_outside")
	msgNoticeOverwrite   = i18n.MsgID("feature.init.diagnostic.notice_overwrite")
	msgNoticeProjectName = i18n.MsgID("feature.init.diagnostic.notice_project_name")
	msgNoticeComposeName = i18n.MsgID("feature.init.diagnostic.notice_compose_name")

	msgPreviewTitle      = i18n.MsgID("feature.init.diagnostic.preview_title")
	msgPreviewMode       = i18n.MsgID("feature.init.diagnostic.preview_mode")
	msgPreviewService    = i18n.MsgID("feature.init.diagnostic.preview_service")
	msgPreviewPath       = i18n.MsgID("feature.init.diagnostic.preview_path")
	msgPreviewName       = i18n.MsgID("feature.init.diagnostic.preview_name")
	msgPreviewContent    = i18n.MsgID("feature.init.diagnostic.preview_content")
	msgPreviewEnd        = i18n.MsgID("feature.init.diagnostic.preview_end")
	msgPreviewCheck      = i18n.MsgID("feature.init.diagnostic.preview_check")
	msgPreviewCreates    = i18n.MsgID("feature.init.diagnostic.preview_creates")
	msgPreviewResources  = i18n.MsgID("feature.init.diagnostic.preview_resources")
	msgPreviewNext       = i18n.MsgID("feature.init.diagnostic.preview_next")
	msgPreviewRef        = i18n.MsgID("feature.init.diagnostic.preview_ref")
	msgPreviewApproval   = i18n.MsgID("feature.init.diagnostic.preview_approval")
	msgApprovalOverwrite = i18n.MsgID("feature.init.diagnostic.approval_overwrite")
	msgPreviewNoSave     = i18n.MsgID("feature.init.diagnostic.preview_no_save")
	msgPreviewInDir      = i18n.MsgID("feature.init.diagnostic.preview_in_dir")

	msgWizardExistingNotice = i18n.MsgID("feature.init.diagnostic.wizard_existing_notice")
	msgWizardRunningNotice  = i18n.MsgID("feature.init.diagnostic.wizard_running_notice")
	msgWizardRestartNo      = i18n.MsgID("feature.init.diagnostic.wizard_restart_no")
	msgWizardRestartAlways  = i18n.MsgID("feature.init.diagnostic.wizard_restart_always")
	msgWizardRestartUnless  = i18n.MsgID("feature.init.diagnostic.wizard_restart_unless")
	msgWizardRestartFailure = i18n.MsgID("feature.init.diagnostic.wizard_restart_failure")

	msgNoticeOtherExisting = i18n.MsgID("feature.init.diagnostic.notice_other_existing")
	msgNoticeOverride      = i18n.MsgID("feature.init.diagnostic.notice_override")

	msgSaved        = i18n.MsgID("feature.init.diagnostic.saved")
	msgSavedPath    = i18n.MsgID("feature.init.diagnostic.saved_path")
	msgSavedService = i18n.MsgID("feature.init.diagnostic.saved_service")
	msgSavedCheck   = i18n.MsgID("feature.init.diagnostic.saved_check")
	msgSavedChanged = i18n.MsgID("feature.init.diagnostic.saved_changed")
	msgSavedNew     = i18n.MsgID("feature.init.diagnostic.saved_new")
	msgSavedReplace = i18n.MsgID("feature.init.diagnostic.saved_replace")
	msgSavedNoOther = i18n.MsgID("feature.init.diagnostic.saved_no_other")

	msgCanceled    = i18n.MsgID("feature.init.diagnostic.canceled")
	msgCanceledAct = i18n.MsgID("feature.init.next_action.canceled_act")
)
