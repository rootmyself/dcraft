package i18n

import "strings"

// Usage is a command skeleton: fixed literal segments plus placeholders whose
// words come from the catalog. A whole-string translation would duplicate the
// command and drift whenever a flag changes.
type Usage struct {
	Segments []UsageSegment
	Note     Text
}

// UsageSegment is either literal command text or one placeholder message. Arg
// is empty when the segment is literal only.
type UsageSegment struct {
	Literal string
	Arg     MsgID
}

// String renders the skeleton in the catalog's active language. Literal
// segments are byte-identical in every language; only the placeholders move.
func (u Usage) String(c *Catalog) string {
	var b strings.Builder
	for _, seg := range u.Segments {
		b.WriteString(seg.Literal)
		if seg.Arg != "" {
			b.WriteString(c.Text(seg.Arg))
		}
	}
	if !u.Note.empty() {
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(u.Note.String(c))
	}
	return b.String()
}
