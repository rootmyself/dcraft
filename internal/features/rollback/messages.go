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
	msgNoController     = "이전 버전 복원 컨트롤러가 준비되지 않았음."
	msgNoControllerNext = "dcraft를 다시 빌드하거나 설치한 뒤 다시 실행."
)
