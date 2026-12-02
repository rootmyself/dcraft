package compose

import "github.com/rootmyself/dcraft/internal/i18n"

// catalog is the language the process resolved. It is supplied once by the app
// wiring (or, for a feature-owned library, by the feature from its invocation);
// a nil catalog resolves in Korean, which keeps the migrated Korean output
// byte-identical.
var catalog *i18n.Catalog

// SetCatalog supplies the catalog this package renders its text in.
func SetCatalog(c *i18n.Catalog) { catalog = c }

// resolveText resolves one message. It is the only catalog lookup in this package, so
// every diagnostic and report line follows the same rule.
func resolveText(id i18n.MsgID, args ...any) string {
	return i18n.Resolve(catalog, id, args...)
}
