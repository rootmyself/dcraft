package visual

import "github.com/rootmyself/dcraft/internal/i18n"

// testWords is the Korean vocabulary the renderer tests draw with. The catalog
// is the real one, so a moved key that loses its text fails here too.
func testWords() Words { return ResolveWords(i18n.MustNew()) }
