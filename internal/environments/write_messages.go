package environments

import "github.com/rootmyself/dcraft/internal/i18n"

// Korean user-facing text owned by environment-alias creation and removal.
// Command names and machine values stay English.
const (
	msgWriteNameMissing     = i18n.MsgID("domain.environments.diagnostic.write_name_missing")
	msgWriteAliasInvalid    = i18n.MsgID("domain.environments.diagnostic.write_alias_invalid")
	msgWriteDuplicateAlias  = i18n.MsgID("domain.environments.diagnostic.write_duplicate_alias")
	msgWriteFileMissing     = i18n.MsgID("domain.environments.diagnostic.write_file_missing")
	msgWriteFileUnreadable  = i18n.MsgID("domain.environments.diagnostic.write_file_unreadable")
	msgWriteFileNotRegular  = i18n.MsgID("domain.environments.diagnostic.write_file_not_regular")
	msgWriteListEmpty       = i18n.MsgID("domain.environments.diagnostic.write_list_empty")
	msgWriteListDuplicate   = i18n.MsgID("domain.environments.diagnostic.write_list_duplicate")
	msgWriteProfileSpace    = i18n.MsgID("domain.environments.diagnostic.write_profile_space")
	msgWriteNoInputs        = i18n.MsgID("domain.environments.diagnostic.write_no_inputs")
	msgWriteRemoveUnknown   = i18n.MsgID("domain.environments.diagnostic.write_remove_unknown")
	msgWriteFailed          = i18n.MsgID("domain.environments.diagnostic.write_failed")
	msgConfigEncode         = i18n.MsgID("domain.environments.diagnostic.config_encode")
	msgWriteLockFailed      = i18n.MsgID("domain.environments.diagnostic.write_lock_failed")
	msgWriteLocked          = i18n.MsgID("domain.environments.diagnostic.write_locked")
	msgWriteComposeLabel    = i18n.MsgID("domain.environments.label.compose_file")
	msgWriteEnvFileLabel    = i18n.MsgID("domain.environments.label.env_file")
	msgWriteProfileLabel    = i18n.MsgID("domain.environments.label.profile")
	msgWriteRemoveActionOne = i18n.MsgID("domain.environments.next_action.remove_check")
	msgWriteRemoveActionTwo = i18n.MsgID("domain.environments.next_action.remove_alias_format")
	msgWriteLockActionOne   = i18n.MsgID("domain.environments.next_action.lock_wait")
	msgWriteLockActionTwo   = i18n.MsgID("domain.environments.next_action.lock_permissions")
)
