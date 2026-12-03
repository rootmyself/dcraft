package update

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// Descriptor text is owned by the catalog; the Korean values are byte-identical
// to the literals they replaced.
var (
	msgTitle       = i18n.Msg("feature.update.title")
	msgSummary     = i18n.Msg("feature.update.summary")
	msgMenuLabel   = i18n.Msg("feature.update.menu.run.label")
	msgMenuSummary = i18n.Msg("feature.update.menu.run.summary")
	msgUsage       = core.Usage{Segments: []core.UsageSegment{
		{Literal: "dcraft update [--no-cache] [--build-pull] [--no-pull] [--force-recreate] [--timeout "},
		{Arg: core.UsageArgSeconds},
		{Literal: "] [-s "},
		{Arg: core.UsageArgService},
		{Literal: "]"},
	}}
	msgFlagNoCache       = i18n.Msg("feature.update.flag.no_cache.usage")
	msgFlagBuildPull     = i18n.Msg("feature.update.flag.build_pull.usage")
	msgFlagNoPull        = i18n.Msg("feature.update.flag.no_pull.usage")
	msgFlagForceRecreate = i18n.Msg("feature.update.flag.force_recreate.usage")
	msgFlagTimeout       = i18n.Msg("feature.update.flag.timeout.usage")
)

const (
	msgNoController     = i18n.MsgID("feature.update.diagnostic.not_wired")
	msgNoControllerNext = i18n.MsgID("feature.update.diagnostic.not_wired_next")
)
