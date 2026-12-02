package tui

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// The descriptor contract carries i18n.Text. Test fixtures keep their Korean
// literals and wrap them as raw values, so a test asserts the words without
// depending on a catalog key.

func text(value string) i18n.Text { return i18n.Raw(value) }

func usage(value string) core.Usage {
	return core.Usage{Segments: []core.UsageSegment{{Literal: value}}}
}
