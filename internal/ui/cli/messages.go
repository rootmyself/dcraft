package cli

import "github.com/rootmyself/dcraft/internal/i18n"

// Message IDs owned by the CLI surface. The command tree is built after the
// locale is resolved, so these are resolved once in New and Cobra holds the
// finished Korean or English text. A usage error is prose and may end with a
// period.
const (
	msgRootShort = i18n.MsgID("ui.cli.root.help_short")
	msgRootLong  = i18n.MsgID("ui.cli.root.help_long")

	msgFlagHelp        = i18n.MsgID("ui.cli.flag.help.usage")
	msgFlagJSON        = i18n.MsgID("ui.cli.flag.json.usage")
	msgFlagPath        = i18n.MsgID("ui.cli.flag.path.usage")
	msgFlagFile        = i18n.MsgID("ui.cli.flag.file.usage")
	msgFlagEnvFile     = i18n.MsgID("ui.cli.flag.env_file.usage")
	msgFlagProfile     = i18n.MsgID("ui.cli.flag.profile.usage")
	msgFlagProjectName = i18n.MsgID("ui.cli.flag.project_name.usage")
	msgFlagEnvironment = i18n.MsgID("ui.cli.flag.environment.usage")
	msgFlagApprove     = i18n.MsgID("ui.cli.flag.approve.usage")
	msgFlagService     = i18n.MsgID("ui.cli.flag.service.usage")
	msgFlagLang        = i18n.MsgID("ui.cli.flag.lang.usage")
	msgHelpShort       = i18n.MsgID("ui.cli.help_short")
	msgHelpUseArg      = i18n.MsgID("ui.cli.help.use_arg")

	msgLangInvalid     = i18n.MsgID("ui.cli.error.lang_invalid")
	msgLangNotReady    = i18n.MsgID("ui.cli.error.lang_not_ready")
	msgLangMissing     = i18n.MsgID("ui.cli.error.lang_missing_value")
	msgErrorLine       = i18n.MsgID("ui.cli.error.line")
	msgUsageError      = i18n.MsgID("ui.cli.error.usage")
	msgInitError       = i18n.MsgID("ui.cli.error.init")
	msgUnknownCommand  = i18n.MsgID("ui.cli.error.unknown_command")
	msgEngineUnready   = i18n.MsgID("ui.cli.error.engine_unavailable")
	msgJSONEncodeError = i18n.MsgID("ui.cli.error.json_encode")
	msgWriteError      = i18n.MsgID("ui.cli.error.write")
	msgUnknownApproval = i18n.MsgID("ui.cli.error.unknown_approval")

	msgNonInteractive      = i18n.MsgID("ui.cli.help_non_interactive")
	msgNonInteractiveJSON  = i18n.MsgID("ui.cli.non_interactive.help_json")
	msgHelpHint            = i18n.MsgID("ui.cli.help_hint")
	msgJSONNeedsCommand    = i18n.MsgID("ui.cli.error.json_needs_command")
	msgJSONLiveUnsupported = i18n.MsgID("ui.cli.error.help_json_live_unsupported")

	msgHelpUsage        = i18n.MsgID("ui.cli.help.usage")
	msgHelpCommands     = i18n.MsgID("ui.cli.help.commands")
	msgHelpFlags        = i18n.MsgID("ui.cli.help.flags")
	msgHelpGlobalFlags  = i18n.MsgID("ui.cli.help.global_flags")
	msgHelpTemplateHint = i18n.MsgID("ui.cli.help.template_hint")
)

// helpTemplate is the command skeleton. Only its labels move to the catalog:
// the braces and spacing are layout, and a translated skeleton would put the
// two languages' help out of step.
func helpTemplate(c *i18n.Catalog) string {
	return "{{with (or .Long .Short)}}{{. | trimTrailingWhitespaces}}\n\n{{end}}" +
		c.Text(msgHelpUsage) + ":\n  {{.UseLine}}{{if .HasAvailableSubCommands}}\n\n" +
		c.Text(msgHelpCommands) + ":\n{{range .Commands}}{{if .IsAvailableCommand}}  {{rpad .Name .NamePadding }} {{.Short}}\n{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}\n\n" +
		c.Text(msgHelpFlags) + ":\n{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}\n\n" +
		c.Text(msgHelpGlobalFlags) + ":\n{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}\n\n" +
		c.Text(msgHelpTemplateHint)
}
