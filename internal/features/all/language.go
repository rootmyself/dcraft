package all

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/deps"
	"github.com/rootmyself/dcraft/internal/features/language"
)

// Ticket 3 registration: the only glue between the shared assembly and the
// language feature. The engine is the one write path for the preference, so the
// feature receives the narrow language seam instead of the engine.
func init() {
	register(func(reg *core.Registry, d *deps.Deps) {
		reg.MustRegister(language.New(d.Language))
	})
}
