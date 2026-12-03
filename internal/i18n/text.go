package i18n

// TextKind distinguishes a catalog message from a raw value that is never
// translated.
type TextKind int

const (
	// TextMsg resolves Msg through the active catalog.
	TextMsg TextKind = iota
	// TextRaw carries data (a path, a container name, another tool's output).
	TextRaw
)

// Text is finished prose at a boundary: either a catalog message with its
// arguments or a raw value that must stay exactly as written.
type Text struct {
	Kind TextKind
	Msg  MsgID
	Args []any
	Raw  string
}

// Msg builds a translatable text from a message ID and its arguments.
func Msg(id MsgID, args ...any) Text {
	return Text{Kind: TextMsg, Msg: id, Args: args}
}

// Raw builds an untranslated text from a value that is data, not prose.
func Raw(value string) Text {
	return Text{Kind: TextRaw, Raw: value}
}

// String resolves the text in the catalog's active language. A raw value does
// not consult the catalog. A missing catalog leaves the message ID visible
// rather than silently printing another language's text.
func (t Text) String(c *Catalog) string {
	if t.Kind == TextRaw {
		return t.Raw
	}
	if c == nil {
		return string(t.Msg)
	}
	return c.Text(t.Msg, t.Args...)
}

// empty reports whether the text carries nothing to render. A zero Text is the
// zero value of a struct field, so it must not add a blank paragraph.
func (t Text) empty() bool {
	if t.Kind == TextRaw {
		return t.Raw == ""
	}
	return t.Msg == ""
}
