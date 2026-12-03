//go:build !dcraft_e2e

package all

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/deps"
	"github.com/rootmyself/dcraft/internal/i18n"
	behavior "github.com/rootmyself/dcraft/internal/upgrade"
)

// recordingReleaseDownloader serves one checksum listing and records the URL.
type recordingReleaseDownloader struct {
	listing []byte
	urls    []string
}

func (d *recordingReleaseDownloader) Get(ctx context.Context, url string) ([]byte, error) {
	d.urls = append(d.urls, url)
	return d.listing, nil
}

func (d *recordingReleaseDownloader) Download(ctx context.Context, url, dest string) error {
	return nil
}

// Production must not read DCRAFT_RELEASE_BASE_URL: that variable would be a
// hidden release channel able to redirect the upgrade and its checksums.
func TestProductionUpgradeRegistrationUsesTheFixedReleaseHost(t *testing.T) {
	t.Setenv("DCRAFT_RELEASE_BASE_URL", "https://evil.example/dcraft")

	listing := []byte(fmt.Sprintf("%064d  dcraft_v9.9.9_%s_%s\n", 0, runtime.GOOS, runtime.GOARCH))
	downloader := &recordingReleaseDownloader{listing: listing}
	feature := newUpgradeFeature(&deps.Deps{Downloader: downloader})

	cat := i18n.MustNew()
	plan, err := feature.Plan(context.Background(), core.Invocation{Catalog: cat})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(downloader.urls) != 1 {
		t.Fatalf("release reads = %v, want one", downloader.urls)
	}
	wantPrefix := behavior.DefaultReleaseBaseURL + "/releases/latest/download/"
	if !strings.HasPrefix(downloader.urls[0], wantPrefix) {
		t.Fatalf("release URL = %q, want the fixed host %q", downloader.urls[0], wantPrefix)
	}
	if strings.Contains(downloader.urls[0], "evil.example") {
		t.Fatalf("release URL used DCRAFT_RELEASE_BASE_URL: %s", downloader.urls[0])
	}
	if !strings.Contains(plan.Text.String(cat), "v9.9.9") {
		t.Fatalf("plan text has no resolved version:\n%s", plan.Text.String(cat))
	}
}
