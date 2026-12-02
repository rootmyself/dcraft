package compose

import "github.com/rootmyself/dcraft/internal/i18n"

// Korean user-facing messages for build-time secret delivery. Machine values
// (category, service, id) stay English.
const (
	msgBuildKitDisabled    = i18n.MsgID("domain.compose.diagnostic.build_kit_disabled")
	msgBuildKitUnavailable = i18n.MsgID("domain.compose.diagnostic.build_kit_unavailable")
	msgBuildKitActionOne   = i18n.MsgID("domain.compose.next_action.build_kit_action_one")
	msgBuildKitActionTwo   = i18n.MsgID("domain.compose.next_action.build_kit_action_two")
	msgBuildFinishFailed   = i18n.MsgID("domain.compose.diagnostic.build_finish_failed")
	msgUpNoBuildSecrets    = i18n.MsgID("domain.compose.diagnostic.up_no_build_secrets")
)
