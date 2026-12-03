package all

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/deps"
	feature "github.com/rootmyself/dcraft/internal/features/upgrade"
	behavior "github.com/rootmyself/dcraft/internal/upgrade"
)

// Ticket 24 registration: the only glue between the shared assembly and the
// self-upgrade command. It consumes only existing shared services, so no app
// wiring changes.
func init() {
	register(func(reg *core.Registry, d *deps.Deps) {
		getenv := d.Getenv
		if getenv == nil {
			getenv = func(string) string { return "" }
		}
		reg.MustRegister(feature.New(behavior.New(behavior.Config{
			Downloader:     d.Downloader,
			Installer:      d.Installer,
			Runner:         d.Runner,
			ReleaseBaseURL: getenv("DCRAFT_RELEASE_BASE_URL"),
		})))
	})
}
