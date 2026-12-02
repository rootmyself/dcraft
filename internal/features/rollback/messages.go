package rollback

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.rollback.title")
	msgSummary = i18n.Msg("feature.rollback.summary")
	msgUsage   = core.Usage{Segments: []core.UsageSegment{
		{Literal: "dcraft rollback [--timeout "},
		{Arg: core.UsageArgSeconds},
		{Literal: "] --approve previous_version"},
	}}
	msgFlagTimeout = i18n.Msg("feature.rollback.flag.timeout.usage")
)

const (
	msgNoController     = i18n.MsgID("feature.rollback.diagnostic.not_wired")
	msgNoControllerNext = i18n.MsgID("feature.rollback.diagnostic.not_wired_next")
)
