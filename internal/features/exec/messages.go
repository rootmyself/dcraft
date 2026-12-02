package exec

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

const (
	// Input field keys consumed by WithInputs and rendered by the TUI.
	fieldInstance      = "instance"
	fieldCommand       = "command"
	fieldCommandChoice = "command-choice"
)

// Descriptor and input text is owned by the catalog; the Korean values are
// byte-identical to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.exec.title")
	msgSummary = i18n.Msg("feature.exec.summary")
	msgUsage   = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft exec -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> [-i <"},
			{Arg: core.UsageArgInstance},
			{Literal: ">] [-T] -- <"},
			{Arg: core.UsageArgCommand},
			{Literal: "> ["},
			{Arg: core.UsageArgArgs},
			{Literal: "]\n  dcraft exec --forget <"},
			{Arg: core.UsageArgCommand},
			{Literal: ">\n"},
		},
		Note: i18n.Msg("feature.exec.usage.note"),
	}
	msgFlagIndex  = i18n.Msg("feature.exec.flag.index.usage")
	msgFlagNoTTY  = i18n.Msg("feature.exec.flag.no_tty.usage")
	msgFlagForget = i18n.Msg("feature.exec.flag.forget.usage")

	msgShellDefault            = i18n.MsgID("feature.exec.input.shell_default")
	msgShellFallback           = i18n.MsgID("feature.exec.input.shell_fallback")
	msgRecentPrefix            = i18n.MsgID("feature.exec.input.recent")
	msgNewCommand              = i18n.Msg("feature.exec.input.new_command")
	msgFieldCommandChoice      = i18n.Msg("feature.exec.input.command_choice.label")
	msgFieldCommandChoiceHelp  = i18n.Msg("feature.exec.input.command_choice.help")
	msgFieldInstance           = i18n.Msg("feature.exec.input.instance.label")
	msgFieldInstanceHelp       = i18n.Msg("feature.exec.input.instance.help")
	msgFieldCommand            = i18n.Msg("feature.exec.input.command.label")
	msgFieldCommandHelp        = i18n.Msg("feature.exec.input.command.help")
	msgFieldCommandHelpHistory = i18n.Msg("feature.exec.input.command.help_history")
)

// Korean user-facing text owned by the exec feature.
const (
	msgStageSelect = i18n.MsgID("feature.exec.stage_select")
	msgStageAttach = i18n.MsgID("feature.exec.stage_attach")

	msgForgotCommand         = i18n.MsgID("feature.exec.diagnostic.forgot_command")
	msgForgetNoProject       = i18n.MsgID("feature.exec.diagnostic.forget_no_project")
	msgForgetNoProjectAction = i18n.MsgID("feature.exec.next_action.forget_no_project_action")
	msgForgetAction          = i18n.MsgID("feature.exec.next_action.forget_action")

	msgNoBackend       = i18n.MsgID("feature.exec.diagnostic.no_backend")
	msgNoBackendAction = i18n.MsgID("feature.exec.next_action.no_backend_action")
	msgNoPayload       = i18n.MsgID("feature.exec.diagnostic.no_payload")

	msgCommandRequired          = i18n.MsgID("feature.exec.diagnostic.command_required")
	msgCommandRequiredActionOne = i18n.MsgID("feature.exec.next_action.command_required_action_one")
	msgCommandRequiredActionTwo = i18n.MsgID("feature.exec.next_action.command_required_action_two")

	msgInvalidIndex          = i18n.MsgID("feature.exec.diagnostic.invalid_index")
	msgInvalidIndexActionOne = i18n.MsgID("feature.exec.next_action.invalid_index_action_one")
	msgInvalidIndexActionTwo = i18n.MsgID("feature.exec.next_action.invalid_index_action_two")

	msgTerminalRestored  = i18n.MsgID("feature.exec.diagnostic.terminal_restored")
	msgCanceled          = i18n.MsgID("feature.exec.diagnostic.canceled")
	msgCanceledActionOne = i18n.MsgID("feature.exec.next_action.canceled_action_one")
	msgCanceledActionTwo = i18n.MsgID("feature.exec.next_action.canceled_action_two")

	msgNotStarted          = i18n.MsgID("feature.exec.diagnostic.not_started")
	msgNotStartedActionOne = i18n.MsgID("feature.exec.next_action.not_started_action_one")
	msgNotStartedActionTwo = i18n.MsgID("feature.exec.next_action.not_started_action_two")

	msgRemoteFailed          = i18n.MsgID("feature.exec.diagnostic.remote_failed")
	msgRemoteFailedActionOne = i18n.MsgID("feature.exec.next_action.remote_failed_action_one")
	msgRemoteFailedActionTwo = i18n.MsgID("feature.exec.next_action.remote_failed_action_two")

	msgCommandMissing          = i18n.MsgID("feature.exec.diagnostic.command_missing")
	msgCommandMissingActionOne = i18n.MsgID("feature.exec.next_action.command_missing_action_one")
	msgCommandMissingActionTwo = i18n.MsgID("feature.exec.next_action.command_missing_action_two")

	msgServiceStopped          = i18n.MsgID("feature.exec.diagnostic.service_stopped")
	msgServiceStoppedActionOne = i18n.MsgID("feature.exec.next_action.service_stopped_action_one")
	msgServiceStoppedActionTwo = i18n.MsgID("feature.exec.next_action.service_stopped_action_two")

	msgNothingRunning          = i18n.MsgID("feature.exec.diagnostic.nothing_running")
	msgNothingRunningActionOne = i18n.MsgID("feature.exec.next_action.nothing_running_action_one")
	msgNothingRunningActionTwo = i18n.MsgID("feature.exec.next_action.nothing_running_action_two")

	msgHistoryUnreadable = i18n.MsgID("feature.exec.diagnostic.history_unreadable")
	msgHistoryIgnore     = i18n.MsgID("feature.exec.diagnostic.history_ignore")

	msgPickInstance         = i18n.MsgID("feature.exec.diagnostic.pick_instance")
	msgPickInstanceAction   = i18n.MsgID("feature.exec.next_action.pick_instance_action")
	msgInvalidCommand       = i18n.MsgID("feature.exec.diagnostic.invalid_command")
	msgInvalidCommandAction = i18n.MsgID("feature.exec.next_action.invalid_command_action")

	msgFinished    = i18n.MsgID("feature.exec.diagnostic.finished")
	msgSubstituted = i18n.MsgID("feature.exec.diagnostic.substituted")
	// msgBashAbsent is the run's own notice, produced by the pre-attach probe
	// rather than by a failed first attempt. It says what the probe found, so
	// the reader knows dcraft checked instead of guessing.
	msgBashAbsent      = i18n.MsgID("feature.exec.diagnostic.bash_absent")
	msgServiceLabel    = i18n.MsgID("feature.exec.diagnostic.service_label")
	msgCommandLabel    = i18n.MsgID("feature.exec.diagnostic.command_label")
	msgExitLabel       = i18n.MsgID("feature.exec.diagnostic.exit_label")
	msgServicesRunning = i18n.MsgID("feature.exec.diagnostic.services_running")
)

// The attach screen warns when the typed command looks like it carries a
// credential. dcraft never inspects the value; it only names the risk so a
// command that would be stored in the project folder is not stored with a
// secret by accident.
const msgCredentialRisk = i18n.MsgID("feature.exec.diagnostic.credential_risk")

const (
	msgHistoryReadFailed        = i18n.MsgID("feature.exec.diagnostic.history_read_failed")
	msgHistoryCreateFailed      = i18n.MsgID("feature.exec.diagnostic.history_create_failed")
	msgCommandTrailingBackslash = i18n.MsgID("feature.exec.diagnostic.command_trailing_backslash")
	msgCommandUnclosedQuote     = i18n.MsgID("feature.exec.diagnostic.command_unclosed_quote")
	msgCommandEmpty             = i18n.MsgID("feature.exec.diagnostic.command_empty")
)
