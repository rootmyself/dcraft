package logs

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.logs.title")
	msgSummary = i18n.Msg("feature.logs.summary")
	msgUsage   = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft logs -s <"},
			{Arg: core.UsageArgService},
			{Literal: "> [-i <"},
			{Arg: core.UsageArgInstance},
			{Literal: ">] [--no-follow] [--tail <"},
			{Arg: core.UsageArgLines},
			{Literal: ">] [--since <"},
			{Arg: core.UsageArgTime},
			{Literal: ">] [--timestamps]\n"},
		},
		Note: i18n.Msg("feature.logs.usage.note"),
	}
	msgFlagNoFollow   = i18n.Msg("feature.logs.flag.no_follow.usage")
	msgFlagTail       = i18n.Msg("feature.logs.flag.tail.usage")
	msgFlagSince      = i18n.Msg("feature.logs.flag.since.usage")
	msgFlagTimestamps = i18n.Msg("feature.logs.flag.timestamps.usage")
	msgFlagIndex      = i18n.Msg("feature.logs.flag.index.usage")
)

// Korean user-facing text owned by the logs feature.
const (
	msgStageSelect = i18n.MsgID("feature.logs.stage_select")
	msgStageStream = i18n.MsgID("feature.logs.stage_stream")

	msgServiceRequired          = i18n.MsgID("feature.logs.diagnostic.service_required")
	msgServiceRequiredActionOne = i18n.MsgID("feature.logs.next_action.service_required_action_one")
	msgServiceRequiredActionTwo = i18n.MsgID("feature.logs.next_action.service_required_action_two")

	msgNoBackend       = i18n.MsgID("feature.logs.diagnostic.no_backend")
	msgNoBackendAction = i18n.MsgID("feature.logs.next_action.no_backend_action")
	msgNoPayload       = i18n.MsgID("feature.logs.diagnostic.no_payload")

	msgInvalidIndex          = i18n.MsgID("feature.logs.diagnostic.invalid_index")
	msgInvalidIndexActionOne = i18n.MsgID("feature.logs.next_action.invalid_index_action_one")
	msgInvalidIndexActionTwo = i18n.MsgID("feature.logs.next_action.invalid_index_action_two")

	msgStreamDetached    = i18n.MsgID("feature.logs.diagnostic.stream_detached")
	msgCanceled          = i18n.MsgID("feature.logs.diagnostic.canceled")
	msgCanceledActionOne = i18n.MsgID("feature.logs.next_action.canceled_action_one")
	msgCanceledActionTwo = i18n.MsgID("feature.logs.next_action.canceled_action_two")

	msgFailure          = i18n.MsgID("feature.logs.diagnostic.failure")
	msgFailureActionOne = i18n.MsgID("feature.logs.next_action.failure_action_one")
	msgFailureActionTwo = i18n.MsgID("feature.logs.next_action.failure_action_two")

	msgFinished     = i18n.MsgID("feature.logs.diagnostic.finished")
	msgWholeStack   = i18n.MsgID("feature.logs.diagnostic.whole_stack")
	msgTargetLabel  = i18n.MsgID("feature.logs.diagnostic.target_label")
	msgNoFollowDone = i18n.MsgID("feature.logs.diagnostic.no_follow_done")
)
