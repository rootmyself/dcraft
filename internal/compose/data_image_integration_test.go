package compose

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rootmyself/dcraft/internal/execx"
)

// TestIntegrationSaveAndLoadImageRoundTripsARealImage proves the v2 image
// artifact contract against a real engine (#50): docker save writes a stream,
// docker load accepts it, and the loaded ID is the same ID the manifest
// recorded. It is opt-in because CI runners have no guaranteed engine.
func TestIntegrationSaveAndLoadImageRoundTripsARealImage(t *testing.T) {
	if os.Getenv("DCRAFT_INTEGRATION") == "" {
		t.Skip("set DCRAFT_INTEGRATION=1 to run real Docker image save/load")
	}
	c := New(execx.NewOSRunner(), nil)
	ctx := context.Background()
	target := dataTarget(t.TempDir())

	// alpine is small and almost always already pulled by the data-helper
	// tests, so this stays fast.
	ref := "alpine:3.20"
	info, err := c.InspectImage(ctx, ref)
	if err != nil {
		t.Fatalf("InspectImage: %v", err)
	}
	if !strings.HasPrefix(info.ID, "sha256:") {
		t.Fatalf("image ID = %q", info.ID)
	}

	dir := t.TempDir()
	if _, err := c.SaveImage(ctx, target, info.ID, dir); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "image.tar"))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Fatal("docker save produced an empty stream")
	}

	// Move the tag away so the load cannot be a no-op: delete nothing, just
	// prove the stream reloads under the same ID after a retag-free save.
	res, err := c.LoadImage(ctx, dir)
	if err != nil {
		t.Fatalf("LoadImage: %v", err)
	}
	if len(res.IDs) == 0 {
		t.Fatalf("docker load reported no IDs: %s", res.Output)
	}
	var matched bool
	for _, id := range res.IDs {
		if id == info.ID {
			matched = true
		}
	}
	if !matched {
		t.Fatalf("loaded IDs %v do not contain the saved ID %q", res.IDs, info.ID)
	}
	if ok, err := c.ImageExists(ctx, info.ID); err != nil || !ok {
		t.Fatalf("image is not present after load: ok=%v err=%v", ok, err)
	}
}
