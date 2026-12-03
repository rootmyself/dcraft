package hooks

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text for the hooks command. Command names and machine
// values stay English.
// Descriptor and wizard text is owned by the catalog; the Korean values are
// byte-identical to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.hooks.title")
	msgSummary = i18n.Msg("feature.hooks.summary")
	// Menu labels. The group heading owns the generated-script features that
	// declare it as Parent; this feature's own entry is the "custom" child that
	// registers a script the project already has.
	msgMenuGroup         = i18n.Msg("feature.hooks.menu.group.label")
	msgMenuGroupSummary  = i18n.Msg("feature.hooks.menu.group.summary")
	msgMenuCustom        = i18n.Msg("feature.hooks.menu.run.label")
	msgMenuCustomSummary = i18n.Msg("feature.hooks.menu.run.summary")
	msgUsage             = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft hooks [--list|--add|--remove] [--stage pre|post] [--script "},
			{Arg: core.UsageArgPath},
			{Literal: "]\n\n"},
		},
		Note: i18n.Msg("feature.hooks.usage.note"),
	}

	msgFlagList   = i18n.Msg("feature.hooks.flag.list.usage")
	msgFlagAdd    = i18n.Msg("feature.hooks.flag.add.usage")
	msgFlagRemove = i18n.Msg("feature.hooks.flag.remove.usage")
	msgFlagStage  = i18n.Msg("feature.hooks.flag.stage.usage")
	msgFlagScript = i18n.Msg("feature.hooks.flag.script.usage")

	msgWizardTitle        = i18n.Msg("feature.hooks.wizard.title")
	msgWizardActionTitle  = i18n.Msg("feature.hooks.wizard.action.title")
	msgWizardActionPrompt = i18n.Msg("feature.hooks.wizard.action.prompt")
	msgWizardAddLabel     = i18n.Msg("feature.hooks.wizard.action.add")
	msgWizardRemoveLabel  = i18n.Msg("feature.hooks.wizard.action.remove")
	msgWizardStageTitle   = i18n.Msg("feature.hooks.wizard.stage.title")
	msgWizardStagePrompt  = i18n.Msg("feature.hooks.wizard.stage.prompt")
	msgWizardPreLabel     = i18n.Msg("feature.hooks.wizard.stage.pre")
	msgWizardPostLabel    = i18n.Msg("feature.hooks.wizard.stage.post")
	msgWizardScriptTitle  = i18n.Msg("feature.hooks.wizard.script.title")
	msgWizardScriptPrompt = i18n.Msg("feature.hooks.wizard.script.prompt")
	msgWizardScriptHint   = i18n.Msg("feature.hooks.wizard.script.hint")
)

const (
	msgStageRegister = i18n.MsgID("feature.hooks.stage_register")
	msgStageRemove   = i18n.MsgID("feature.hooks.stage_remove")
	msgStageList     = i18n.MsgID("feature.hooks.stage_list")

	msgActionConflict  = i18n.MsgID("feature.hooks.diagnostic.action_conflict")
	msgMissingInput    = i18n.MsgID("feature.hooks.diagnostic.missing_input")
	msgUnknownStage    = i18n.MsgID("feature.hooks.diagnostic.unknown_stage")
	msgNoService       = i18n.MsgID("feature.hooks.diagnostic.no_service")
	msgNoServiceAction = i18n.MsgID("feature.hooks.next_action.no_service_action")
	msgInputActionOne  = i18n.MsgID("feature.hooks.next_action.input_action_one")
	msgInputActionTwo  = i18n.MsgID("feature.hooks.next_action.input_action_two")

	msgAdded        = i18n.MsgID("feature.hooks.diagnostic.added")
	msgRemoved      = i18n.MsgID("feature.hooks.diagnostic.removed")
	msgNoHooks      = i18n.MsgID("feature.hooks.diagnostic.no_hooks")
	msgTrustPending = i18n.MsgID("feature.hooks.diagnostic.trust_pending")
	msgDisclosure   = i18n.MsgID("feature.hooks.diagnostic.disclosure")

	msgWizardPreviewTitle = i18n.MsgID("feature.hooks.diagnostic.wizard_preview_title")

	msgWizardWorkdirPrefix = i18n.MsgID("feature.hooks.diagnostic.wizard_workdir_prefix")
	msgWizardWorkdir       = i18n.MsgID("feature.hooks.diagnostic.wizard_workdir")
	msgWizardMissing       = i18n.MsgID("feature.hooks.diagnostic.wizard_missing")
	msgWizardDirectory     = i18n.MsgID("feature.hooks.diagnostic.wizard_directory")
	msgWizardNotExecutable = i18n.MsgID("feature.hooks.diagnostic.wizard_not_executable")
	msgWizardNotRegistered = i18n.MsgID("feature.hooks.diagnostic.wizard_not_registered")
	msgPartialScripts      = i18n.MsgID("feature.hooks.diagnostic.partial_scripts")

	msgStagePreLabel  = i18n.MsgID("feature.hooks.stage_pre_label")
	msgStagePostLabel = i18n.MsgID("feature.hooks.stage_post_label")

	msgPresentConfig      = i18n.MsgID("feature.hooks.diagnostic.present_config")
	msgPresentAction      = i18n.MsgID("feature.hooks.next_action.present_action")
	msgPresentActionList  = i18n.MsgID("feature.hooks.diagnostic.present_action_list")
	msgPresentList        = i18n.MsgID("feature.hooks.diagnostic.present_list")
	msgPresentEffective   = i18n.MsgID("feature.hooks.diagnostic.present_effective")
	msgPresentContent     = i18n.MsgID("feature.hooks.diagnostic.present_content")
	msgPresentTrust       = i18n.MsgID("feature.hooks.diagnostic.present_trust")
	msgPresentProblem     = i18n.MsgID("feature.hooks.diagnostic.present_problem")
	msgTrustTrusted       = i18n.MsgID("feature.hooks.diagnostic.trust_trusted")
	msgTrustChanged       = i18n.MsgID("feature.hooks.diagnostic.trust_changed")
	msgTrustNeeded        = i18n.MsgID("feature.hooks.diagnostic.trust_needed")
	msgTrustUnavailable   = i18n.MsgID("feature.hooks.diagnostic.trust_unavailable")
	msgWizardActionLine   = i18n.MsgID("feature.hooks.diagnostic.wizard_action_line")
	msgWizardStageLine    = i18n.MsgID("feature.hooks.diagnostic.wizard_stage_line")
	msgWizardScriptLine   = i18n.MsgID("feature.hooks.diagnostic.wizard_script_line")
	msgWizardResolvedLine = i18n.MsgID("feature.hooks.diagnostic.wizard_resolved_line")
	msgWizardSHA256Line   = i18n.MsgID("feature.hooks.diagnostic.wizard_sha256_line")
)
