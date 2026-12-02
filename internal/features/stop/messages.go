package stop

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle       = i18n.Msg("feature.stop.title")
	msgSummary     = i18n.Msg("feature.stop.summary")
	msgMenuLabel   = i18n.Msg("feature.stop.menu.run.label")
	msgMenuSummary = i18n.Msg("feature.stop.menu.run.summary")
	msgUsage       = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft stop [--service <"},
			{Arg: core.UsageArgService},
			{Literal: ">] [--path <"},
			{Arg: core.UsageArgFolder},
			{Literal: ">] [--profile <"},
			{Arg: core.UsageArgProfile},
			{Literal: ">] [--json]\n\n"},
		},
		Note: i18n.Msg("feature.stop.usage.note"),
	}
)

const (
	msgNoController     = i18n.MsgID("feature.stop.diagnostic.not_wired")
	msgNoControllerNext = i18n.MsgID("feature.stop.diagnostic.not_wired_next")
)
