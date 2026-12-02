package environments

import "github.com/rootmyself/dcraft/internal/i18n"

// text resolves one message in the catalog the run started in. Every feature
// receives that catalog through core.Invocation (decision D2), so a finished
// run keeps the language it was produced in and a directly constructed feature
// in a test falls back to Korean.
func text(c *i18n.Catalog, id i18n.MsgID, args ...any) string {
	return i18n.Resolve(c, id, args...)
}
