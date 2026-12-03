package up

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle   = i18n.Msg("feature.up.title")
	msgSummary = i18n.Msg("feature.up.summary")
	// The menu names the operation by what it acts on; the screen keeps the
	// stack title because a run without -s covers the whole stack.
	msgMenuLabel   = i18n.Msg("feature.up.menu.run.label")
	msgMenuSummary = i18n.Msg("feature.up.menu.run.summary")
	msgUsage       = core.Usage{
		Segments: []core.UsageSegment{
			{Literal: "dcraft up [--service <"},
			{Arg: core.UsageArgService},
			{Literal: ">] [--path <"},
			{Arg: core.UsageArgFolder},
			{Literal: ">] [--profile <"},
			{Arg: core.UsageArgProfile},
			{Literal: ">] [--json]\n\n"},
		},
		Note: i18n.Msg("feature.up.usage.note"),
	}
)

const (
	msgNoController     = i18n.MsgID("feature.up.diagnostic.not_wired")
	msgNoControllerNext = i18n.MsgID("feature.up.diagnostic.not_wired_next")
)
