package gitgen

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing registration text owned by the Git generator. Command
// names, flag names and machine values stay English.
// Descriptor and wizard text is owned by the catalog; the Korean values are
// byte-identical to the literals they replaced.
var (
	msgTitle       = i18n.Msg("feature.gitgen.title")
	msgSummary     = i18n.Msg("feature.gitgen.summary")
	msgMenuLabel   = i18n.Msg("feature.gitgen.menu.run.label")
	msgMenuSummary = i18n.Msg("feature.gitgen.menu.run.summary")
	msgUsage       = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft generate-git-hook --repo <"},
			{Arg: core.UsageArgRepo},
			{Literal: "> --ref <"},
			{Arg: core.UsageArgRef},
			{Literal: "> --dest <"},
			{Arg: core.UsageArgDest},
			{Literal: "> --output <"},
			{Arg: core.UsageArgScriptPath},
			{Literal: "> [--stage pre|post] --approve file_overwrite\n\n"},
		},
		Note: i18n.Msg("feature.gitgen.usage.note"),
	}

	msgFlagRepo  = i18n.Msg("feature.gitgen.flag.repo.usage")
	msgFlagRef   = i18n.Msg("feature.gitgen.flag.ref.usage")
	msgFlagDest  = i18n.Msg("feature.gitgen.flag.dest.usage")
	msgFlagOut   = i18n.Msg("feature.gitgen.flag.output.usage")
	msgFlagStage = i18n.Msg("feature.gitgen.flag.stage.usage")

	msgWizardTitle       = i18n.Msg("feature.gitgen.wizard.title")
	msgWizardRepoTitle   = i18n.Msg("feature.gitgen.wizard.repo.title")
	msgWizardRepoPrompt  = i18n.Msg("feature.gitgen.wizard.repo.prompt")
	msgWizardRepoHint    = i18n.Msg("feature.gitgen.wizard.repo.hint")
	msgWizardRefTitle    = i18n.Msg("feature.gitgen.wizard.ref.title")
	msgWizardRefPrompt   = i18n.Msg("feature.gitgen.wizard.ref.prompt")
	msgWizardRefHint     = i18n.Msg("feature.gitgen.wizard.ref.hint")
	msgWizardDestTitle   = i18n.Msg("feature.gitgen.wizard.dest.title")
	msgWizardDestPrompt  = i18n.Msg("feature.gitgen.wizard.dest.prompt")
	msgWizardDestHint    = i18n.Msg("feature.gitgen.wizard.dest.hint")
	msgWizardOutTitle    = i18n.Msg("feature.gitgen.wizard.output.title")
	msgWizardOutPrompt   = i18n.Msg("feature.gitgen.wizard.output.prompt")
	msgWizardOutHint     = i18n.Msg("feature.gitgen.wizard.output.hint")
	msgWizardStageTitle  = i18n.Msg("feature.gitgen.wizard.stage.title")
	msgWizardStagePrompt = i18n.Msg("feature.gitgen.wizard.stage.prompt")
	msgWizardPreLabel    = i18n.Msg("feature.gitgen.wizard.stage.pre")
	msgWizardPostLabel   = i18n.Msg("feature.gitgen.wizard.stage.post")
)

const (
	msgStageValidate = i18n.MsgID("feature.gitgen.stage_validate")
	msgStageWrite    = i18n.MsgID("feature.gitgen.stage_write")

	msgInputActionOne = i18n.MsgID("feature.gitgen.next_action.input_action_one")
	msgInputActionTwo = i18n.MsgID("feature.gitgen.next_action.input_action_two")
	msgWriteActionOne = i18n.MsgID("feature.gitgen.next_action.write_action_one")
	msgWriteActionTwo = i18n.MsgID("feature.gitgen.next_action.write_action_two")

	msgPlanHeader      = i18n.MsgID("feature.gitgen.diagnostic.plan_header")
	msgPlanNoNetwork   = i18n.MsgID("feature.gitgen.diagnostic.plan_no_network")
	msgPlanNoRegister  = i18n.MsgID("feature.gitgen.diagnostic.plan_no_register")
	msgPlanInputs      = i18n.MsgID("feature.gitgen.diagnostic.plan_inputs")
	msgPlanExecution   = i18n.MsgID("feature.gitgen.diagnostic.plan_execution")
	msgPlanEffects     = i18n.MsgID("feature.gitgen.diagnostic.plan_effects")
	msgPlanPrereq      = i18n.MsgID("feature.gitgen.diagnostic.plan_prereq")
	msgPlanFailure     = i18n.MsgID("feature.gitgen.diagnostic.plan_failure")
	msgPlanEdit        = i18n.MsgID("feature.gitgen.diagnostic.plan_edit")
	msgPlanApproval    = i18n.MsgID("feature.gitgen.diagnostic.plan_approval")
	msgPlanNext        = i18n.MsgID("feature.gitgen.next_action.plan_next")
	msgPlanNewFile     = i18n.MsgID("feature.gitgen.diagnostic.plan_new_file")
	msgPlanReplaceFile = i18n.MsgID("feature.gitgen.diagnostic.plan_replace_file")
	msgPlanKindAuto    = i18n.MsgID("feature.gitgen.diagnostic.plan_kind_auto")
	msgPlanKindBranch  = i18n.MsgID("feature.gitgen.diagnostic.plan_kind_branch")
	msgPlanKindTag     = i18n.MsgID("feature.gitgen.diagnostic.plan_kind_tag")
	msgPlanKindCommit  = i18n.MsgID("feature.gitgen.diagnostic.plan_kind_commit")
	msgPlanEffectsBody = i18n.MsgID("feature.gitgen.diagnostic.plan_effects_body")
	msgPlanPrereqBody  = i18n.MsgID("feature.gitgen.diagnostic.plan_prereq_body")
	msgPlanFailureBody = i18n.MsgID("feature.gitgen.diagnostic.plan_failure_body")
	msgPlanEditBody    = i18n.MsgID("feature.gitgen.diagnostic.plan_edit_body")

	msgDoneHeader     = i18n.MsgID("feature.gitgen.diagnostic.done_header")
	msgDoneScript     = i18n.MsgID("feature.gitgen.diagnostic.done_script")
	msgDoneDest       = i18n.MsgID("feature.gitgen.diagnostic.done_dest")
	msgDoneRef        = i18n.MsgID("feature.gitgen.diagnostic.done_ref")
	msgDoneSave       = i18n.MsgID("feature.gitgen.diagnostic.done_save")
	msgDoneSHA        = i18n.MsgID("feature.gitgen.diagnostic.done_s_h_a")
	msgDoneNotRun     = i18n.MsgID("feature.gitgen.diagnostic.done_not_run")
	msgDoneTrust      = i18n.MsgID("feature.gitgen.diagnostic.done_trust")
	msgDoneGeneration = i18n.MsgID("feature.gitgen.diagnostic.done_generation")
	msgSaveFailed     = i18n.MsgID("feature.gitgen.diagnostic.save_failed")
	msgInputInvalid   = i18n.MsgID("feature.gitgen.diagnostic.input_invalid")
	msgNoPayload      = i18n.MsgID("feature.gitgen.diagnostic.no_payload")
)
