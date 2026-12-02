package initconfig

import (
	"sync/atomic"

	"github.com/rootmyself/dcraft/internal/i18n"
)

// catalog is the language the process resolved. It is stored once at wiring,
// before any command runs, and only read afterwards. An atomic pointer lets a
// concurrent render read it while the wiring is still finishing without the
// package ever writing it from a run.
var catalog atomic.Pointer[i18n.Catalog]

// SetCatalog supplies the catalog this package renders its text in. It is the
// one process wiring call and must not be used as a per-run switch.
func SetCatalog(c *i18n.Catalog) { catalog.Store(c) }

// CurrentCatalog returns the wired catalog, or nil while a package-owned test
// builds the feature directly. A nil catalog resolves in Korean.
func CurrentCatalog() *i18n.Catalog { return catalog.Load() }

// text resolves one message. It is the only catalog lookup in this package, so
// every diagnostic and report line follows the same rule.
func text(id i18n.MsgID, args ...any) string {
	return i18n.Resolve(catalog.Load(), id, args...)
}
