//go:build !dcraft_e2e

package all

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/deps"
	feature "github.com/rootmyself/dcraft/internal/features/upgrade"
	behavior "github.com/rootmyself/dcraft/internal/upgrade"
)

// Ticket 24 registration: the only glue between the shared assembly and the
// self-upgrade command. It consumes only existing shared services, so no app
// wiring changes. Production always uses behavior.DefaultReleaseBaseURL; there
// is no environment override, so no shell or CI variable can redirect the
// upgrade and its checksum list to another host.
func init() {
	register(func(reg *core.Registry, d *deps.Deps) {
		reg.MustRegister(newUpgradeFeature(d))
	})
}

// newUpgradeFeature builds the production registration without a release-host
// override. The dcraft_e2e build defines its own test-only registration.
func newUpgradeFeature(d *deps.Deps) *feature.Feature {
	return feature.New(behavior.New(behavior.Config{
		Downloader: d.Downloader,
		Installer:  d.Installer,
		Runner:     d.Runner,
	}))
}
