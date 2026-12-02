package core

import "github.com/rootmyself/dcraft/internal/i18n"

// UsageArg is the shared placeholder vocabulary for command skeletons.
//
// A placeholder is a translated word inside `<...>`, and the same word means the
// same thing in every command, so the key is owned here once instead of being
// spelled in eighteen feature packages. A new placeholder is a shared-contract
// addition: add it here and to internal/i18n/catalog/ko.yaml, and both languages
// must resolve it.
const (
	UsageArgService      i18n.MsgID = "usage.arg.service"
	UsageArgInstance     i18n.MsgID = "usage.arg.instance"
	UsageArgCommand      i18n.MsgID = "usage.arg.command"
	UsageArgFolder       i18n.MsgID = "usage.arg.folder"
	UsageArgStackFolder  i18n.MsgID = "usage.arg.stack_folder"
	UsageArgVolume       i18n.MsgID = "usage.arg.volume"
	UsageArgHostFolder   i18n.MsgID = "usage.arg.host_folder"
	UsageArgProfile      i18n.MsgID = "usage.arg.profile"
	UsageArgComposeFile  i18n.MsgID = "usage.arg.compose_file"
	UsageArgAlias        i18n.MsgID = "usage.arg.alias"
	UsageArgFile         i18n.MsgID = "usage.arg.file"
	UsageArgPath         i18n.MsgID = "usage.arg.path"
	UsageArgTime         i18n.MsgID = "usage.arg.time"
	UsageArgLines        i18n.MsgID = "usage.arg.lines"
	UsageArgBackup       i18n.MsgID = "usage.arg.backup"
	UsageArgBind         i18n.MsgID = "usage.arg.bind"
	UsageArgRepo         i18n.MsgID = "usage.arg.repo"
	UsageArgRef          i18n.MsgID = "usage.arg.ref"
	UsageArgDest         i18n.MsgID = "usage.arg.dest"
	UsageArgScriptPath   i18n.MsgID = "usage.arg.script_path"
	UsageArgS3Source     i18n.MsgID = "usage.arg.s3_source"
	UsageArgS3Mode       i18n.MsgID = "usage.arg.s3_mode"
	UsageArgName         i18n.MsgID = "usage.arg.name"
	UsageArgSecret       i18n.MsgID = "usage.arg.secret"
	UsageArgSecretRef    i18n.MsgID = "usage.arg.secret_ref"
	UsageArgFieldPath    i18n.MsgID = "usage.arg.field_path"
	UsageArgRegion       i18n.MsgID = "usage.arg.region"
	UsageArgBuildkitID   i18n.MsgID = "usage.arg.buildkit_id"
	UsageArgExistingFile i18n.MsgID = "usage.arg.existing_file"
	UsageArgSeconds      i18n.MsgID = "usage.arg.seconds"
	UsageArgOption       i18n.MsgID = "usage.arg.option"
	UsageArgArgs         i18n.MsgID = "usage.arg.args"
)
