package environments

import "github.com/rootmyself/dcraft/internal/i18n"

// Korean user-facing messages owned by environment config loading.
const (
	msgConfigUnreadable      = i18n.MsgID("domain.environments.diagnostic.config_unreadable")
	msgConfigMalformed       = i18n.MsgID("domain.environments.diagnostic.config_malformed")
	msgConfigRoot            = i18n.MsgID("domain.environments.diagnostic.config_root")
	msgConfigEnvironments    = i18n.MsgID("domain.environments.diagnostic.config_environments")
	msgConfigAliasKey        = i18n.MsgID("domain.environments.diagnostic.config_alias_key")
	msgConfigAliasInvalid    = i18n.MsgID("domain.environments.diagnostic.config_alias_invalid")
	msgConfigAliasDuplicate  = i18n.MsgID("domain.environments.diagnostic.config_alias_duplicate")
	msgEnvNotMapping         = i18n.MsgID("domain.environments.diagnostic.environment_not_mapping")
	msgEnvEmpty              = i18n.MsgID("domain.environments.diagnostic.environment_empty")
	msgEnvUnknownField       = i18n.MsgID("domain.environments.diagnostic.environment_unknown_field")
	msgEnvDuplicateField     = i18n.MsgID("domain.environments.diagnostic.environment_duplicate_field")
	msgEnvNotList            = i18n.MsgID("domain.environments.diagnostic.environment_not_list")
	msgEnvListItem           = i18n.MsgID("domain.environments.diagnostic.environment_list_item")
	msgEnvListEmpty          = i18n.MsgID("domain.environments.diagnostic.environment_list_empty")
	msgEnvListDuplicate      = i18n.MsgID("domain.environments.diagnostic.environment_list_duplicate")
	msgEnvProfileInvalid     = i18n.MsgID("domain.environments.diagnostic.environment_profile_invalid")
	msgEnvComposeFileMissing = i18n.MsgID("domain.environments.diagnostic.environment_compose_file_missing")
	msgEnvEnvFileMissing     = i18n.MsgID("domain.environments.diagnostic.environment_env_file_missing")
	msgUnknownEnv            = i18n.MsgID("domain.environments.diagnostic.unknown_environment")
	msgUnknownEnvNone        = i18n.MsgID("domain.environments.diagnostic.unknown_environment_none")
)

var (
	msgConfigActionOne     = i18n.MsgID("domain.environments.next_action.config_check")
	msgConfigActionTwo     = i18n.MsgID("domain.environments.next_action.config_alias_format")
	msgEnvFileAction       = i18n.MsgID("domain.environments.next_action.env_file_check")
	msgUnknownEnvActionOne = i18n.MsgID("domain.environments.next_action.environment_name")
	msgUnknownEnvActionTwo = i18n.MsgID("domain.environments.next_action.environment_add")
)
