package compose

import "github.com/rootmyself/dcraft/internal/i18n"

// Korean user-facing messages owned by the Compose environment checks.
const (
	msgDockerMissing            = i18n.MsgID("domain.compose.diagnostic.docker_missing")
	msgDockerMissingActionOne   = i18n.MsgID("domain.compose.next_action.docker_missing_action_one")
	msgDockerMissingActionTwo   = i18n.MsgID("domain.compose.next_action.docker_missing_action_two")
	msgDockerMissingActionThree = i18n.MsgID("domain.compose.next_action.docker_missing_action_three")
	msgDockerNotExecutable      = i18n.MsgID("domain.compose.diagnostic.docker_not_executable")
	msgStreamUnsupported        = i18n.MsgID("domain.compose.diagnostic.stream_unsupported")
	msgStreamUnsupportedAction  = i18n.MsgID("domain.compose.next_action.stream_unsupported_action")

	msgImageRefRequired         = i18n.MsgID("domain.compose.diagnostic.image_ref_required")
	msgImageRefRequiredAction   = i18n.MsgID("domain.compose.next_action.image_ref_required_action")
	msgImageInspectFailed       = i18n.MsgID("domain.compose.diagnostic.image_inspect_failed")
	msgImageInspectFailedAction = i18n.MsgID("domain.compose.next_action.image_inspect_failed_action")
	msgImageNoID                = i18n.MsgID("domain.compose.diagnostic.image_no_i_d")

	msgEndpointUnknown          = i18n.MsgID("domain.compose.diagnostic.endpoint_unknown")
	msgEndpointUnknownActionOne = i18n.MsgID("domain.compose.next_action.endpoint_unknown_action_one")
	msgEndpointUnknownActionTwo = i18n.MsgID("domain.compose.next_action.endpoint_unknown_action_two")

	msgRemoteEngine          = i18n.MsgID("domain.compose.diagnostic.remote_engine")
	msgRemoteEngineActionOne = i18n.MsgID("domain.compose.next_action.remote_engine_action_one")
	msgRemoteEngineActionTwo = i18n.MsgID("domain.compose.next_action.remote_engine_action_two")

	msgComposeMissing            = i18n.MsgID("domain.compose.diagnostic.compose_missing")
	msgComposeMissingActionOne   = i18n.MsgID("domain.compose.next_action.compose_missing_action_one")
	msgComposeMissingActionTwo   = i18n.MsgID("domain.compose.next_action.compose_missing_action_two")
	msgComposeMissingActionThree = i18n.MsgID("domain.compose.next_action.compose_missing_action_three")
	msgComposeMissingActionFour  = i18n.MsgID("domain.compose.next_action.compose_missing_action_four")

	msgComposeUnsupported            = i18n.MsgID("domain.compose.diagnostic.compose_unsupported")
	msgComposeTooOld                 = i18n.MsgID("domain.compose.diagnostic.compose_too_old")
	msgComposeUnsupportedActionOne   = i18n.MsgID("domain.compose.next_action.compose_unsupported_action_one")
	msgComposeUnsupportedActionTwo   = i18n.MsgID("domain.compose.next_action.compose_unsupported_action_two")
	msgComposeUnsupportedActionThree = i18n.MsgID("domain.compose.next_action.compose_unsupported_action_three")

	msgEngineUnreachable            = i18n.MsgID("domain.compose.diagnostic.engine_unreachable")
	msgEngineUnreachableActionOne   = i18n.MsgID("domain.compose.next_action.engine_unreachable_action_one")
	msgEngineUnreachableActionTwo   = i18n.MsgID("domain.compose.next_action.engine_unreachable_action_two")
	msgEngineUnreachableActionThree = i18n.MsgID("domain.compose.next_action.engine_unreachable_action_three")

	msgEnginePermission            = i18n.MsgID("domain.compose.diagnostic.engine_permission")
	msgEnginePermissionActionOne   = i18n.MsgID("domain.compose.next_action.engine_permission_action_one")
	msgEnginePermissionActionTwo   = i18n.MsgID("domain.compose.next_action.engine_permission_action_two")
	msgEnginePermissionActionThree = i18n.MsgID("domain.compose.next_action.engine_permission_action_three")

	msgNoConfiguration                 = i18n.MsgID("domain.compose.diagnostic.no_configuration")
	msgNoConfigurationActionOne        = i18n.MsgID("domain.compose.next_action.no_configuration_action_one")
	msgNoConfigurationActionTwo        = i18n.MsgID("domain.compose.next_action.no_configuration_action_two")
	msgNoConfigurationActionThree      = i18n.MsgID("domain.compose.next_action.no_configuration_action_three")
	msgInvalidConfiguration            = i18n.MsgID("domain.compose.diagnostic.invalid_configuration")
	msgInvalidConfigurationActionOne   = i18n.MsgID("domain.compose.next_action.invalid_configuration_action_one")
	msgInvalidConfigurationActionTwo   = i18n.MsgID("domain.compose.next_action.invalid_configuration_action_two")
	msgInvalidConfigurationActionThree = i18n.MsgID("domain.compose.next_action.invalid_configuration_action_three")
	msgInspectOutput                   = i18n.MsgID("domain.compose.diagnostic.inspect_output")
	msgInspectOutputAction             = i18n.MsgID("domain.compose.next_action.inspect_output_action")
	msgInspectPSFailed                 = i18n.MsgID("domain.compose.diagnostic.inspect_p_s_failed")
	msgInspectPSFailedActionOne        = i18n.MsgID("domain.compose.next_action.inspect_p_s_failed_action_one")
	msgInspectPSFailedActionTwo        = i18n.MsgID("domain.compose.next_action.inspect_p_s_failed_action_two")

	msgDerivedNameUnknown          = i18n.MsgID("domain.compose.diagnostic.derived_name_unknown")
	msgDerivedNameUnknownActionOne = i18n.MsgID("domain.compose.next_action.derived_name_unknown_action_one")
	msgDerivedNameUnknownActionTwo = i18n.MsgID("domain.compose.next_action.derived_name_unknown_action_two")
	msgConsumerListFailed          = i18n.MsgID("domain.compose.diagnostic.consumer_list_failed")
	msgConsumerListFailedAction    = i18n.MsgID("domain.compose.next_action.consumer_list_failed_action")
	msgProjectListFailed           = i18n.MsgID("domain.compose.diagnostic.project_list_failed")
	msgProjectListFailedActionOne  = i18n.MsgID("domain.compose.next_action.project_list_failed_action_one")
	msgProjectListFailedActionTwo  = i18n.MsgID("domain.compose.next_action.project_list_failed_action_two")

	msgDataVolumeInspectFailed = i18n.MsgID("domain.compose.diagnostic.data_volume_inspect_failed")
	msgDataVolumeInspectAction = i18n.MsgID("domain.compose.next_action.data_volume_inspect_action")
)

const (
	msgSecretCleanupFailed = i18n.MsgID("domain.compose.diagnostic.secret_cleanup_failed")
)
