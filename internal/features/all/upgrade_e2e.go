//go:build dcraft_e2e

// This file is test-only. It exists so process tests can point the upgrade at a
// local fake release server. It must never compile into a release binary:
// scripts/build.sh and every ordinary go build omit the dcraft_e2e tag.
package all

import (
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/deps"
	feature "github.com/rootmyself/dcraft/internal/features/upgrade"
	behavior "github.com/rootmyself/dcraft/internal/upgrade"
)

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
