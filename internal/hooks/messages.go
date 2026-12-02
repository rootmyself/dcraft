package hooks

import "github.com/rootmyself/dcraft/internal/i18n"

// Korean user-facing messages for host-script registration and execution.
const (
	msgConfigUnreadable    = i18n.MsgID("domain.hooks.diagnostic.config_unreadable")
	msgConfigMalformed     = i18n.MsgID("domain.hooks.diagnostic.config_malformed")
	msgConfigRoot          = i18n.MsgID("domain.hooks.diagnostic.config_root")
	msgConfigHooksList     = i18n.MsgID("domain.hooks.diagnostic.config_hooks_list")
	msgConfigEncode        = i18n.MsgID("domain.hooks.diagnostic.config_encode")
	msgConfigWrite         = i18n.MsgID("domain.hooks.diagnostic.config_write")
	msgConfigActionOne     = i18n.MsgID("domain.hooks.next_action.config_check")
	msgConfigActionTwo     = i18n.MsgID("domain.hooks.next_action.config_list")
	msgConfigLocked        = i18n.MsgID("domain.hooks.diagnostic.config_locked")
	msgConfigLockFailed    = i18n.MsgID("domain.hooks.diagnostic.config_lock_failed")
	msgConfigLockActionOne = i18n.MsgID("domain.hooks.next_action.lock_permissions")
	msgConfigLockActionTwo = i18n.MsgID("domain.hooks.next_action.lock_running")

	msgRegistrationMapping      = i18n.MsgID("domain.hooks.diagnostic.registration_mapping")
	msgRegistrationFieldKey     = i18n.MsgID("domain.hooks.diagnostic.registration_field_key")
	msgUnknownField             = i18n.MsgID("domain.hooks.diagnostic.unknown_field")
	msgDuplicateField           = i18n.MsgID("domain.hooks.diagnostic.duplicate_field")
	msgFieldString              = i18n.MsgID("domain.hooks.diagnostic.field_string")
	msgDuplicateRegistration    = i18n.MsgID("domain.hooks.diagnostic.duplicate_registration")
	msgUnknownStage             = i18n.MsgID("domain.hooks.diagnostic.unknown_stage")
	msgPathEmpty                = i18n.MsgID("domain.hooks.diagnostic.path_empty")
	msgPathControl              = i18n.MsgID("domain.hooks.diagnostic.path_control")
	msgPathInvalid              = i18n.MsgID("domain.hooks.diagnostic.path_invalid")
	msgPathEscape               = i18n.MsgID("domain.hooks.diagnostic.path_escape")
	msgScriptMissing            = i18n.MsgID("domain.hooks.diagnostic.script_missing")
	msgScriptUnreadable         = i18n.MsgID("domain.hooks.diagnostic.script_unreadable")
	msgScriptDirectory          = i18n.MsgID("domain.hooks.diagnostic.script_directory")
	msgScriptNotRegular         = i18n.MsgID("domain.hooks.diagnostic.script_not_regular")
	msgScriptNotExecutable      = i18n.MsgID("domain.hooks.diagnostic.script_not_executable")
	msgScriptNotExecutableShort = i18n.MsgID("domain.hooks.state.not_executable")
	msgRemoveNotFound           = i18n.MsgID("domain.hooks.diagnostic.remove_not_found")

	msgStateUnavailable = i18n.MsgID("domain.hooks.diagnostic.state_unavailable")
	msgTrustUnreadable  = i18n.MsgID("domain.hooks.diagnostic.trust_unreadable")
	msgTrustCorrupt     = i18n.MsgID("domain.hooks.diagnostic.trust_corrupt")
	msgTrustNewer       = i18n.MsgID("domain.hooks.diagnostic.trust_newer")
	msgTrustWrite       = i18n.MsgID("domain.hooks.diagnostic.trust_write")
	msgStateActionOne   = i18n.MsgID("domain.hooks.next_action.state_permissions")
	msgStateActionTwo   = i18n.MsgID("domain.hooks.next_action.trust_repair")
	msgRedacted         = "[REDACTED]"

	// The same wait advice used by the busy lock, next to the config lock so a
	// reader sees both lock paths together.
	msgLockWait = i18n.MsgID("domain.hooks.next_action.lock_wait")

	// Script execution failures. They are diagnostics, not screen text.
	msgContentChanged        = i18n.MsgID("domain.hooks.diagnostic.content_changed")
	msgContentChangedNextOne = i18n.MsgID("domain.hooks.next_action.content_changed_approve")
	msgContentChangedNextTwo = i18n.MsgID("domain.hooks.next_action.content_changed_not_run")
	msgNotExecutableNextOne  = i18n.MsgID("domain.hooks.next_action.not_executable_chmod")
	msgNotExecutableNextTwo  = i18n.MsgID("domain.hooks.next_action.not_executable_no_interpreter")
	msgStartFailed           = i18n.MsgID("domain.hooks.diagnostic.start_failed")
	msgStartCheck            = i18n.MsgID("domain.hooks.next_action.start_check")
	msgStartNoInterpreter    = i18n.MsgID("domain.hooks.next_action.start_no_interpreter")
)
