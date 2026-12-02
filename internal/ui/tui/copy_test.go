package tui

import "github.com/rootmyself/dcraft/internal/i18n"

// testCopy is the Korean catalog every test assertion quotes. Using the real
// catalog keeps a moved key and its text in one place: a missing key fails as a
// visible ID instead of a silently different expected string.
var testCopy = i18n.MustNew()

func copyOf(id i18n.MsgID, args ...any) string { return testCopy.Text(id, args...) }
