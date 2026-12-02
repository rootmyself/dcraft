package core

import (
	"strings"

	"github.com/rootmyself/dcraft/internal/i18n"
)

// Usage renders a command skeleton. It is the one piece of user-facing text that
// is not a single message: a fixed command line plus the placeholders whose
// words come from the catalog. A whole-string translation would duplicate the
// command and drift whenever a flag changes (docs/i18n.md §4.3).
//
// Literal segments are byte-identical in every language; only an Arg segment's
// placeholder word moves. The `<` `>` brackets stay in the literal segment, so an
// argument is written as `{Literal: "[", Arg: UsageArgInstance}`,
// `{Literal: "]"}`.
type Usage struct {
	Segments []UsageSegment
	// Note is optional prose after the skeleton, such as the sentences that
	// explain the effects of a command. A zero Note renders nothing.
	Note i18n.Text
}

// UsageSegment is either literal command text or one placeholder message. Arg is
// empty when the segment is literal only.
type UsageSegment struct {
	Literal string
	Arg     i18n.MsgID
}

// String renders the skeleton in the catalog's active language.
//
// The commands in this program use both one newline and a blank line between the
// skeleton and the note, and the rendered help text must stay byte-identical to
// what it was before the text moved. A skeleton whose last literal ends with a
// newline therefore appends the note directly (the indented continuation case);
// every other skeleton puts the usual blank line before the note. Layout stays in
// code, where it belongs, and a catalog value never carries indentation.
func (u Usage) String(c *i18n.Catalog) string {
	var b strings.Builder
	endsWithNewline := false
	for _, seg := range u.Segments {
		b.WriteString(seg.Literal)
		if seg.Arg != "" {
			b.WriteString(c.Text(seg.Arg))
		}
		if seg.Literal != "" {
			endsWithNewline = strings.HasSuffix(seg.Literal, "\n")
		}
	}
	note := u.Note.String(c)
	if hasContent(note) {
		// A skeleton may already end the line it wants the note on: the
		// indented continuation of a multi-line usage is one newline, while a
		// free-standing note follows a blank line. The literal owns that choice,
		// so a catalog value never carries indentation.
		if b.Len() > 0 && !endsWithNewline {
			b.WriteString("\n\n")
		}
		b.WriteString(note)
	}
	return b.String()
}

// empty reports whether the usage carries nothing to render. A note resolves to
// its own text, so a blank note is empty and a keyed one is not.
func (u Usage) empty(c *i18n.Catalog) bool {
	if hasContent(u.Note.String(c)) {
		return false
	}
	for _, seg := range u.Segments {
		if hasContent(seg.Literal) || seg.Arg != "" {
			return false
		}
	}
	return true
}
