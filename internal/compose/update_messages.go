package compose

import "github.com/rootmyself/dcraft/internal/i18n"

// Korean user-facing messages owned by the update adapter calls.
const (
	msgUpdateModelFailed   = i18n.MsgID("domain.compose.diagnostic.update_model_failed")
	msgUpdateModelAction   = i18n.MsgID("domain.compose.next_action.update_model_action")
	msgUpdateInspectFailed = i18n.MsgID("domain.compose.diagnostic.update_inspect_failed")
	msgUpdateInspectAction = i18n.MsgID("domain.compose.next_action.update_inspect_action")
	msgUpdateTagFailed     = i18n.MsgID("domain.compose.diagnostic.update_tag_failed")
	msgUpdateTagAction     = i18n.MsgID("domain.compose.next_action.update_tag_action")
)
