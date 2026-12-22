package restore

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func installFakeDF(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell df fixture is unavailable on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "df")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake df: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func stalledDFScript(marker string) string {
	return fmt.Sprintf("#!/bin/sh\ntrap '' TERM INT\n"+
		"echo call >> %q\n"+
		"sleep 2\n"+
		"cat <<'EOF'\n"+
		"Filesystem 1024-blocks Used Available Capacity Mounted on\n"+
		"/dev/disk1 100000000 400 99999999 1%% /tmp\n"+
		"EOF\n", marker)
}

func waitForFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", path)
}

func TestDiskSpaceAvailableBytesParsesDFOutput(t *testing.T) {
	installFakeDF(t, "#!/bin/sh\ncat <<'EOF'\n"+
		"Filesystem 1024-blocks Used Available Capacity Mounted on\n"+
		"/dev/disk1 1000 400 600 40% /tmp\n"+
		"EOF\n")
	got, err := (DiskSpace{}).AvailableBytes(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("AvailableBytes: %v", err)
	}
	if got != 600*1024 {
		t.Fatalf("available = %d, want %d", got, 600*1024)
	}
}

func TestDiskSpaceDefaultTimeoutIsTenSeconds(t *testing.T) {
	if got := (DiskSpace{}).dfTimeout(); got != 10*time.Second {
		t.Fatalf("default df timeout = %s, want 10s", got)
	}
}

func TestDiskSpaceAvailableBytesReturnsPromptlyWhenCanceled(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "df-started")
	script := fmt.Sprintf("#!/bin/sh\ntrap '' TERM INT\ntouch %q\nsleep 2\n"+
		"cat <<'EOF'\nFilesystem 1024-blocks Used Available Capacity Mounted on\n"+
		"/dev/disk1 1000 400 600 40%% /tmp\nEOF\n", marker)
	installFakeDF(t, script)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type result struct {
		bytes int64
		err   error
	}
	done := make(chan result, 1)
	go func() {
		bytes, err := (DiskSpace{}).AvailableBytes(ctx, t.TempDir())
		done <- result{bytes: bytes, err: err}
	}()
	waitForFile(t, marker)
	cancel()
	select {
	case res := <-done:
		if !errors.Is(res.err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", res.err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("AvailableBytes did not return promptly after cancellation")
	}
}

func TestDiskSpaceAvailableBytesTimeoutReturnsOrdinaryFailure(t *testing.T) {
	installFakeDF(t, "#!/bin/sh\ntrap '' TERM INT\nsleep 2\n"+
		"cat <<'EOF'\nFilesystem 1024-blocks Used Available Capacity Mounted on\n"+
		"/dev/disk1 1000 400 600 40% /tmp\nEOF\n")
	ctx := context.Background()
	start := time.Now()
	_, err := (DiskSpace{timeout: 100 * time.Millisecond}).AvailableBytes(ctx, t.TempDir())
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("stalled df was treated as success")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want deadline exceeded", err)
	}
	if ctx.Err() != nil {
		t.Fatalf("child timeout cancelled caller context: %v", ctx.Err())
	}
	if elapsed > time.Second {
		t.Fatalf("child timeout took %s, want prompt return", elapsed)
	}
}
