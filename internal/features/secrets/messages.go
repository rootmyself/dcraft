package secrets

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Korean user-facing text owned by the secrets feature. Command names, flags,
// phase/delivery/source machine values and JSON keys stay English.
// Descriptor and wizard text is owned by the catalog; the Korean values are
// byte-identical to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.secrets.title")
	msgSummary = i18n.Msg("feature.secrets.summary")
	msgUsage   = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft secrets [--add | --remove | --list] [--json]\n  dcraft secrets --add -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> --phase runtime --delivery environment|file --source env|file --ref <"},
			{Arg: core.UsageArgSecretRef},
			{Literal: "> [--target <"},
			{Arg: core.UsageArgName},
			{Literal: ">]\n  dcraft secrets --add -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> --phase build --source env|file --ref <"},
			{Arg: core.UsageArgSecretRef},
			{Literal: "> [--target <"},
			{Arg: core.UsageArgBuildkitID},
			{Literal: ">]\n  dcraft secrets --add -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> --phase runtime|build --source aws --ref <"},
			{Arg: core.UsageArgSecret},
			{Literal: "> --target <"},
			{Arg: core.UsageArgName},
			{Literal: "> [--field <"},
			{Arg: core.UsageArgFieldPath},
			{Literal: ">] [--region <"},
			{Arg: core.UsageArgRegion},
			{Literal: ">] [--aws-profile <"},
			{Arg: core.UsageArgProfile},
			{Literal: ">]\n  dcraft secrets --remove -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> --delivery environment|file --target <"},
			{Arg: core.UsageArgName},
			{Literal: ">\n  dcraft secrets\n\n"},
		},
		Note: i18n.Msg("feature.secrets.usage.note"),
	}

	msgFlagAdd        = i18n.Msg("feature.secrets.flag.add.usage")
	msgFlagRemove     = i18n.Msg("feature.secrets.flag.remove.usage")
	msgFlagList       = i18n.Msg("feature.secrets.flag.list.usage")
	msgFlagPhase      = i18n.Msg("feature.secrets.flag.phase.usage")
	msgFlagDelivery   = i18n.Msg("feature.secrets.flag.delivery.usage")
	msgFlagSource     = i18n.Msg("feature.secrets.flag.source.usage")
	msgFlagRef        = i18n.Msg("feature.secrets.flag.ref.usage")
	msgFlagTarget     = i18n.Msg("feature.secrets.flag.target.usage")
	msgFlagField      = i18n.Msg("feature.secrets.flag.field.usage")
	msgFlagRegion     = i18n.Msg("feature.secrets.flag.region.usage")
	msgFlagAWSProfile = i18n.Msg("feature.secrets.flag.aws_profile.usage")

	msgWizardTitle          = i18n.Msg("feature.secrets.wizard.title")
	msgWizardServiceTitle   = i18n.Msg("feature.secrets.wizard.service.title")
	msgWizardServicePrompt  = i18n.Msg("feature.secrets.wizard.service.prompt")
	msgWizardPhaseTitle     = i18n.Msg("feature.secrets.wizard.phase.title")
	msgWizardPhasePrompt    = i18n.Msg("feature.secrets.wizard.phase.prompt")
	msgWizardPhaseRuntime   = i18n.Msg("feature.secrets.wizard.phase.runtime")
	msgWizardPhaseBuild     = i18n.Msg("feature.secrets.wizard.phase.build")
	msgWizardDeliveryTitle  = i18n.Msg("feature.secrets.wizard.delivery.title")
	msgWizardDeliveryPrompt = i18n.Msg("feature.secrets.wizard.delivery.prompt")
	msgWizardDeliveryEnv    = i18n.Msg("feature.secrets.wizard.delivery.environment")
	msgWizardDeliveryFile   = i18n.Msg("feature.secrets.wizard.delivery.file")
	msgWizardSourceTitle    = i18n.Msg("feature.secrets.wizard.source.title")
	msgWizardSourcePrompt   = i18n.Msg("feature.secrets.wizard.source.prompt")
	msgWizardSourceEnv      = i18n.Msg("feature.secrets.wizard.source.env")
	msgWizardSourceFile     = i18n.Msg("feature.secrets.wizard.source.file")
	msgWizardSourceAWS      = i18n.Msg("feature.secrets.wizard.source.aws")
	msgWizardRefTitle       = i18n.Msg("feature.secrets.wizard.ref.title")
	msgWizardRefPrompt      = i18n.Msg("feature.secrets.wizard.ref.prompt")
	msgWizardRefHint        = i18n.Msg("feature.secrets.wizard.ref.hint")
	msgWizardTargetTitle    = i18n.Msg("feature.secrets.wizard.target.title")
	msgWizardTargetPrompt   = i18n.Msg("feature.secrets.wizard.target.prompt")
	msgWizardTargetHint     = i18n.Msg("feature.secrets.wizard.target.hint")
	msgWizardFieldTitle     = i18n.Msg("feature.secrets.wizard.field.title")
	msgWizardFieldPrompt    = i18n.Msg("feature.secrets.wizard.field.prompt")
	msgWizardFieldHint      = i18n.Msg("feature.secrets.wizard.field.hint")
	msgWizardRegionTitle    = i18n.Msg("feature.secrets.wizard.region.title")
	msgWizardRegionPrompt   = i18n.Msg("feature.secrets.wizard.region.prompt")
	msgWizardRegionHint     = i18n.Msg("feature.secrets.wizard.region.hint")
	msgWizardProfileTitle   = i18n.Msg("feature.secrets.wizard.profile.title")
	msgWizardProfilePrompt  = i18n.Msg("feature.secrets.wizard.profile.prompt")
	msgWizardProfileHint    = i18n.Msg("feature.secrets.wizard.profile.hint")
)

const (
	msgNoCompose        = i18n.MsgID("feature.secrets.diagnostic.no_compose")
	msgNoComposeAction  = i18n.MsgID("feature.secrets.next_action.no_compose_action")
	msgNoServices       = i18n.MsgID("feature.secrets.diagnostic.no_services")
	msgNoServicesAction = i18n.MsgID("feature.secrets.next_action.no_services_action")

	msgActionConflict        = i18n.MsgID("feature.secrets.diagnostic.action_conflict")
	msgOneService            = i18n.MsgID("feature.secrets.diagnostic.one_service")
	msgMissingInput          = i18n.MsgID("feature.secrets.diagnostic.missing_input")
	msgRemoveNeeds           = i18n.MsgID("feature.secrets.diagnostic.remove_needs")
	msgRemoveMissing         = i18n.MsgID("feature.secrets.diagnostic.remove_missing")
	msgAdded                 = i18n.MsgID("feature.secrets.diagnostic.added")
	msgRemoved               = i18n.MsgID("feature.secrets.diagnostic.removed")
	msgRemovedFileNotice     = i18n.MsgID("feature.secrets.diagnostic.removed_file_notice")
	msgRemovedBuildNotice    = i18n.MsgID("feature.secrets.diagnostic.removed_build_notice")
	msgOverrideFailed        = i18n.MsgID("feature.secrets.diagnostic.override_failed")
	msgBuildModelUnavailable = i18n.MsgID("feature.secrets.diagnostic.build_model_unavailable")
	msgBuildServiceMissing   = i18n.MsgID("feature.secrets.diagnostic.build_service_missing")
	msgBuildServiceUnknown   = i18n.MsgID("feature.secrets.diagnostic.build_service_unknown")
	msgBuildServiceAction    = i18n.MsgID("feature.secrets.next_action.build_service_action")
	msgUnknownServiceAction  = i18n.MsgID("feature.secrets.next_action.unknown_service_action")
	msgOverrideAction        = i18n.MsgID("feature.secrets.next_action.override_action")

	msgInputActionOne = i18n.MsgID("feature.secrets.next_action.input_action_one")
	msgInputActionTwo = i18n.MsgID("feature.secrets.next_action.input_action_two")

	msgPreviewTitle           = i18n.MsgID("feature.secrets.diagnostic.preview_title")
	msgPreviewService         = i18n.MsgID("feature.secrets.diagnostic.preview_service")
	msgPreviewPhase           = i18n.MsgID("feature.secrets.diagnostic.preview_phase")
	msgPreviewDelivery        = i18n.MsgID("feature.secrets.diagnostic.preview_delivery")
	msgPreviewSource          = i18n.MsgID("feature.secrets.diagnostic.preview_source")
	msgPreviewField           = i18n.MsgID("feature.secrets.diagnostic.preview_field")
	msgPreviewRegion          = i18n.MsgID("feature.secrets.diagnostic.preview_region")
	msgPreviewProfile         = i18n.MsgID("feature.secrets.diagnostic.preview_profile")
	msgPreviewEffect          = i18n.MsgID("feature.secrets.diagnostic.preview_effect")
	msgPreviewNote            = i18n.MsgID("feature.secrets.diagnostic.preview_note")
	msgPreviewEnvVisible      = i18n.MsgID("feature.secrets.diagnostic.preview_env_visible")
	msgPreviewFileApp         = i18n.MsgID("feature.secrets.diagnostic.preview_file_app")
	msgPreviewBuildFixed      = i18n.MsgID("feature.secrets.diagnostic.preview_build_fixed")
	msgPreviewBuildDockerfile = i18n.MsgID("feature.secrets.diagnostic.preview_build_dockerfile")
	msgPreviewBuildCache      = i18n.MsgID("feature.secrets.diagnostic.preview_build_cache")
	msgPreviewAWS             = i18n.MsgID("feature.secrets.diagnostic.preview_a_w_s")

	msgPhaseRuntime       = i18n.MsgID("feature.secrets.diagnostic.phase_runtime")
	msgPhaseBuild         = i18n.MsgID("feature.secrets.diagnostic.phase_build")
	msgDeliveryEnvLabel   = i18n.MsgID("feature.secrets.diagnostic.delivery_env_label")
	msgDeliveryFileLabel  = i18n.MsgID("feature.secrets.diagnostic.delivery_file_label")
	msgDeliveryBuildLabel = i18n.MsgID("feature.secrets.diagnostic.delivery_build_label")
	msgSourceEnv          = i18n.MsgID("feature.secrets.diagnostic.source_env")
	msgSourceFile         = i18n.MsgID("feature.secrets.diagnostic.source_file")
	msgSourceAWS          = i18n.MsgID("feature.secrets.diagnostic.source_a_w_s")

	msgEffectEnv     = i18n.MsgID("feature.secrets.diagnostic.effect_env")
	msgEffectFile    = i18n.MsgID("feature.secrets.diagnostic.effect_file")
	msgEffectBuild   = i18n.MsgID("feature.secrets.diagnostic.effect_build")
	msgEffectUnknown = i18n.MsgID("feature.secrets.diagnostic.effect_unknown")

	msgEnvVisible      = i18n.MsgID("feature.secrets.diagnostic.env_visible")
	msgFileApp         = i18n.MsgID("feature.secrets.diagnostic.file_app")
	msgBuildFixed      = i18n.MsgID("feature.secrets.diagnostic.build_fixed")
	msgBuildDockerfile = i18n.MsgID("feature.secrets.diagnostic.build_dockerfile")
	msgBuildCache      = i18n.MsgID("feature.secrets.diagnostic.build_cache")
	msgBuildNoFallback = i18n.MsgID("feature.secrets.diagnostic.build_no_fallback")

	msgAWSCredentialDisclosure = i18n.MsgID("feature.secrets.diagnostic.a_w_s_credential_disclosure")
	msgAWSFetchPolicy          = i18n.MsgID("feature.secrets.diagnostic.a_w_s_fetch_policy")

	msgListTitle         = i18n.MsgID("feature.secrets.diagnostic.list_title")
	msgListEmpty         = i18n.MsgID("feature.secrets.diagnostic.list_empty")
	msgListConfig        = i18n.MsgID("feature.secrets.diagnostic.list_config")
	msgListOverride      = i18n.MsgID("feature.secrets.diagnostic.list_override")
	msgListBuildOverride = i18n.MsgID("feature.secrets.diagnostic.list_build_override")
	msgListSource        = i18n.MsgID("feature.secrets.diagnostic.list_source")
	msgListEffect        = i18n.MsgID("feature.secrets.diagnostic.list_effect")
	msgListNotice        = i18n.MsgID("feature.secrets.diagnostic.list_notice")
	msgListAddHint       = i18n.MsgID("feature.secrets.diagnostic.list_add_hint")
	msgMigrationGuide    = i18n.MsgID("feature.secrets.diagnostic.migration_guide")
)

const (
	msgStageValidate   = i18n.MsgID("feature.secrets.stage_validate")
	msgStageSave       = i18n.MsgID("feature.secrets.stage_save")
	msgStageRemove     = i18n.MsgID("feature.secrets.stage_remove")
	msgStageList       = i18n.MsgID("feature.secrets.stage_list")
	msgStageRegenerate = i18n.MsgID("feature.secrets.stage_regenerate")
	msgStageWizard     = i18n.MsgID("feature.secrets.stage_wizard")
)
