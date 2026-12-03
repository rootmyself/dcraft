package s3gen

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing registration text owned by the S3 generator. Command
// names, flag names and machine values stay English.
// Descriptor and wizard text is owned by the catalog; the Korean values are
// byte-identical to the literals they replaced.
var (
	msgTitle       = i18n.Msg("feature.s3gen.title")
	msgSummary     = i18n.Msg("feature.s3gen.summary")
	msgMenuLabel   = i18n.Msg("feature.s3gen.menu.run.label")
	msgMenuSummary = i18n.Msg("feature.s3gen.menu.run.summary")
	msgUsage       = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft generate-s3-hook --source <"},
			{Arg: core.UsageArgS3Source},
			{Literal: "> --mode <"},
			{Arg: core.UsageArgS3Mode},
			{Literal: "> --dest <"},
			{Arg: core.UsageArgDest},
			{Literal: "> --output <"},
			{Arg: core.UsageArgScriptPath},
			{Literal: "> [--aws-profile <"},
			{Arg: core.UsageArgName},
			{Literal: ">] --approve file_overwrite\n\n"},
		},
		Note: i18n.Msg("feature.s3gen.usage.note"),
	}

	msgFlagSource     = i18n.Msg("feature.s3gen.flag.source.usage")
	msgFlagMode       = i18n.Msg("feature.s3gen.flag.mode.usage")
	msgFlagDest       = i18n.Msg("feature.s3gen.flag.dest.usage")
	msgFlagOut        = i18n.Msg("feature.s3gen.flag.output.usage")
	msgFlagAwsProfile = i18n.Msg("feature.s3gen.flag.aws_profile.usage")

	msgWizardTitle        = i18n.Msg("feature.s3gen.wizard.title")
	msgWizardSourceTitle  = i18n.Msg("feature.s3gen.wizard.source.title")
	msgWizardSourcePrompt = i18n.Msg("feature.s3gen.wizard.source.prompt")
	msgWizardSourceHint   = i18n.Msg("feature.s3gen.wizard.source.hint")
	msgWizardModeTitle    = i18n.Msg("feature.s3gen.wizard.mode.title")
	msgWizardModePrompt   = i18n.Msg("feature.s3gen.wizard.mode.prompt")
	msgWizardSyncLabel    = i18n.Msg("feature.s3gen.wizard.mode.sync")
	msgWizardTarLabel     = i18n.Msg("feature.s3gen.wizard.mode.tar")
	msgWizardDestTitle    = i18n.Msg("feature.s3gen.wizard.dest.title")
	msgWizardDestPrompt   = i18n.Msg("feature.s3gen.wizard.dest.prompt")
	msgWizardDestHint     = i18n.Msg("feature.s3gen.wizard.dest.hint")
	msgWizardOutTitle     = i18n.Msg("feature.s3gen.wizard.output.title")
	msgWizardOutPrompt    = i18n.Msg("feature.s3gen.wizard.output.prompt")
	msgWizardOutHint      = i18n.Msg("feature.s3gen.wizard.output.hint")
)

const (
	msgStageValidate = i18n.MsgID("feature.s3gen.stage_validate")
	msgStageWrite    = i18n.MsgID("feature.s3gen.stage_write")

	msgInputActionOne = i18n.MsgID("feature.s3gen.next_action.input_action_one")
	msgInputActionTwo = i18n.MsgID("feature.s3gen.next_action.input_action_two")
	msgWriteActionOne = i18n.MsgID("feature.s3gen.next_action.write_action_one")
	msgWriteActionTwo = i18n.MsgID("feature.s3gen.next_action.write_action_two")

	msgPlanHeader      = i18n.MsgID("feature.s3gen.diagnostic.plan_header")
	msgPlanNoNetwork   = i18n.MsgID("feature.s3gen.diagnostic.plan_no_network")
	msgPlanNoRegister  = i18n.MsgID("feature.s3gen.diagnostic.plan_no_register")
	msgPlanInputs      = i18n.MsgID("feature.s3gen.diagnostic.plan_inputs")
	msgPlanExecution   = i18n.MsgID("feature.s3gen.diagnostic.plan_execution")
	msgPlanEffects     = i18n.MsgID("feature.s3gen.diagnostic.plan_effects")
	msgPlanPrereq      = i18n.MsgID("feature.s3gen.diagnostic.plan_prereq")
	msgPlanFailure     = i18n.MsgID("feature.s3gen.diagnostic.plan_failure")
	msgPlanEdit        = i18n.MsgID("feature.s3gen.diagnostic.plan_edit")
	msgPlanApproval    = i18n.MsgID("feature.s3gen.diagnostic.plan_approval")
	msgPlanNext        = i18n.MsgID("feature.s3gen.next_action.plan_next")
	msgPlanNewFile     = i18n.MsgID("feature.s3gen.diagnostic.plan_new_file")
	msgPlanReplaceFile = i18n.MsgID("feature.s3gen.diagnostic.plan_replace_file")

	msgPlanPrereqBody = i18n.MsgID("feature.s3gen.diagnostic.plan_prereq_body")

	msgPlanFailureBody = i18n.MsgID("feature.s3gen.diagnostic.plan_failure_body")
	msgPlanEditBody    = i18n.MsgID("feature.s3gen.diagnostic.plan_edit_body")

	msgDoneHeader     = i18n.MsgID("feature.s3gen.diagnostic.done_header")
	msgDoneScript     = i18n.MsgID("feature.s3gen.diagnostic.done_script")
	msgDoneDest       = i18n.MsgID("feature.s3gen.diagnostic.done_dest")
	msgDoneSource     = i18n.MsgID("feature.s3gen.diagnostic.done_source")
	msgDoneMode       = i18n.MsgID("feature.s3gen.diagnostic.done_mode")
	msgDoneSave       = i18n.MsgID("feature.s3gen.diagnostic.done_save")
	msgDoneSHA        = i18n.MsgID("feature.s3gen.diagnostic.done_s_h_a")
	msgDoneNotRun     = i18n.MsgID("feature.s3gen.diagnostic.done_not_run")
	msgDoneTrust      = i18n.MsgID("feature.s3gen.diagnostic.done_trust")
	msgDoneGeneration = i18n.MsgID("feature.s3gen.diagnostic.done_generation")
	msgDoneNoDelete   = i18n.MsgID("feature.s3gen.diagnostic.done_no_delete")
	msgDoneTarSafe    = i18n.MsgID("feature.s3gen.diagnostic.done_tar_safe")
	msgDoneAWS        = i18n.MsgID("feature.s3gen.diagnostic.done_a_w_s")
	msgDoneOutside    = i18n.MsgID("feature.s3gen.diagnostic.done_outside")
	msgSaveFailed     = i18n.MsgID("feature.s3gen.diagnostic.save_failed")
	msgNoPayload      = i18n.MsgID("feature.s3gen.diagnostic.no_payload")
	msgInputInvalid   = i18n.MsgID("feature.s3gen.diagnostic.input_invalid")
)
