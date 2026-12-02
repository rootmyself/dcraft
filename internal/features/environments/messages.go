package environments

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text for the environments command. Command names and
// machine values stay English.
// Descriptor and wizard text is owned by the catalog; the Korean values are
// byte-identical to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.environments.title")
	msgSummary = i18n.Msg("feature.environments.summary")
	// The TUI menu offers two entries over this one feature, under one
	// heading. They are menu labels only: each screen keeps its own title.
	msgMenuGroup         = i18n.Msg("feature.environments.menu.group.label")
	msgMenuGroupSummary  = i18n.Msg("feature.environments.menu.group.summary")
	msgMenuCreate        = i18n.Msg("feature.environments.menu.run.label")
	msgMenuCreateSummary = i18n.Msg("feature.environments.menu.run.summary")
	msgMenuSwitch        = i18n.Msg("feature.environments.menu.switch_environment.label")
	msgMenuSwitchSummary = i18n.Msg("feature.environments.menu.switch_environment.summary")
	msgUsage             = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft environments --add --name <"},
			{Arg: core.UsageArgAlias},
			{Literal: "> [--file <"},
			{Arg: core.UsageArgComposeFile},
			{Literal: "> ...] [--env-file <"},
			{Arg: core.UsageArgFile},
			{Literal: "> ...] [--profile <"},
			{Arg: core.UsageArgProfile},
			{Literal: "> ...]\n  dcraft environments --list\n  dcraft environments --remove --name <"},
			{Arg: core.UsageArgAlias},
			{Literal: ">\n\n"},
		},
		Note: i18n.Msg("feature.environments.usage.note"),
	}

	msgFlagAdd    = i18n.Msg("feature.environments.flag.add.usage")
	msgFlagList   = i18n.Msg("feature.environments.flag.list.usage")
	msgFlagRemove = i18n.Msg("feature.environments.flag.remove.usage")
	msgFlagName   = i18n.Msg("feature.environments.flag.name.usage")

	msgWizardTitle          = i18n.Msg("feature.environments.wizard.title")
	msgWizardNameTitle      = i18n.Msg("feature.environments.wizard.name.title")
	msgWizardNamePrompt     = i18n.Msg("feature.environments.wizard.name.prompt")
	msgWizardNameHint       = i18n.Msg("feature.environments.wizard.name.hint")
	msgWizardFilesTitle     = i18n.Msg("feature.environments.wizard.files.title")
	msgWizardFilesPrompt    = i18n.Msg("feature.environments.wizard.files.prompt")
	msgWizardFilesHint      = i18n.Msg("feature.environments.wizard.files.hint")
	msgWizardEnvFilesTitle  = i18n.Msg("feature.environments.wizard.env_files.title")
	msgWizardEnvFilesPrompt = i18n.Msg("feature.environments.wizard.env_files.prompt")
	msgWizardEnvFilesHint   = i18n.Msg("feature.environments.wizard.env_files.hint")
	msgWizardProfilesTitle  = i18n.Msg("feature.environments.wizard.profiles.title")
	msgWizardProfilesPrompt = i18n.Msg("feature.environments.wizard.profiles.prompt")
	msgWizardProfilesHint   = i18n.Msg("feature.environments.wizard.profiles.hint")
)

const (
	msgActionRequired = i18n.MsgID("feature.environments.diagnostic.action_required")
	msgActionConflict = i18n.MsgID("feature.environments.diagnostic.action_conflict")
	msgMissingName    = i18n.MsgID("feature.environments.diagnostic.missing_name")
	msgStageSave      = i18n.MsgID("feature.environments.stage_save")
	msgStageRemove    = i18n.MsgID("feature.environments.stage_remove")
	msgStageList      = i18n.MsgID("feature.environments.stage_list")

	msgInputActionOne = i18n.MsgID("feature.environments.next_action.input_action_one")
	msgInputActionTwo = i18n.MsgID("feature.environments.next_action.input_action_two")

	msgWizardPreviewTitle   = i18n.MsgID("feature.environments.diagnostic.wizard_preview_title")
	msgWizardConfigPrefix   = i18n.MsgID("feature.environments.diagnostic.wizard_config_prefix")
	msgWizardPreviewConfirm = i18n.MsgID("feature.environments.diagnostic.wizard_preview_confirm")
	msgDisclosure           = i18n.MsgID("feature.environments.diagnostic.disclosure")

	msgPresentTitle     = i18n.MsgID("feature.environments.diagnostic.present_title")
	msgPresentConfig    = i18n.MsgID("feature.environments.diagnostic.present_config")
	msgPresentAdded     = i18n.MsgID("feature.environments.diagnostic.present_added")
	msgPresentRemoved   = i18n.MsgID("feature.environments.diagnostic.present_removed")
	msgPresentListTitle = i18n.MsgID("feature.environments.diagnostic.present_list_title")
	msgPresentEmpty     = i18n.MsgID("feature.environments.diagnostic.present_empty")
	msgPresentFiles     = i18n.MsgID("feature.environments.diagnostic.present_files")
	msgPresentEnvFiles  = i18n.MsgID("feature.environments.diagnostic.present_env_files")
	msgPresentProfiles  = i18n.MsgID("feature.environments.diagnostic.present_profiles")
	msgPresentNone      = i18n.MsgID("feature.environments.diagnostic.present_none")
	msgPresentAddHint   = i18n.MsgID("feature.environments.diagnostic.present_add_hint")
	msgPresentTUIHint   = i18n.MsgID("feature.environments.diagnostic.present_t_u_i_hint")
	msgPresentLimits    = i18n.MsgID("feature.environments.diagnostic.present_limits")
)
