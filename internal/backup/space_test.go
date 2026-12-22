package backup

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// installStalledDf puts a df earlier on PATH that ignores termination and keeps
// a child holding stdout open for a bounded time, so even a killed df does not
// let Wait return until that child exits. It simulates a process stuck in an
// uninterruptible wait and writes a start marker once the script is running.
func installStalledDf(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("stalled df shim requires a POSIX shell")
	}
	bin := t.TempDir()
	started := filepath.Join(t.TempDir(), "df-started")
	script := "#!/bin/sh\n" +
		"trap '' TERM INT\n" +
		": > \"$DF_STALL_STARTED\"\n" +
		"sleep 2 &\n" +
		"wait\n"
	if err := os.WriteFile(filepath.Join(bin, "df"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DF_STALL_STARTED", started)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return started
}

func waitForStarted(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("stalled df did not write start marker %s", path)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

type spaceResult struct {
	available int64
	err       error
}

func startAvailable(checker SpaceChecker, ctx context.Context, path string) <-chan spaceResult {
	done := make(chan spaceResult, 1)
	go func() {
		available, err := checker.AvailableBytes(ctx, path)
		done <- spaceResult{available: available, err: err}
	}()
	return done
}

func waitAvailable(t *testing.T, done <-chan spaceResult, limit time.Duration) (int64, error) {
	t.Helper()
	select {
	case res := <-done:
		return res.available, res.err
	case <-time.After(limit):
		t.Fatalf("AvailableBytes did not return within %v", limit)
		return 0, nil
	}
}

func TestDiskSpaceReadsAvailableBytes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("df shim requires a POSIX shell")
	}
	bin := t.TempDir()
	script := "#!/bin/sh\n" +
		"printf 'Filesystem 1024-blocks Used Available Capacity Mounted on\\n/dev/disk 100 10 2048 1%% /\\n'\n"
	if err := os.WriteFile(filepath.Join(bin, "df"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	got, err := (DiskSpace{}).AvailableBytes(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("AvailableBytes: %v", err)
	}
	if want := int64(2048 * 1024); got != want {
		t.Fatalf("available = %d, want %d", got, want)
	}
}

func TestDiskSpaceCancellationReturnsPromptly(t *testing.T) {
	started := installStalledDf(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := startAvailable(DiskSpace{}, ctx, t.TempDir())
	waitForStarted(t, started)
	cancel()

	_, err := waitAvailable(t, done, time.Second)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestDiskSpaceTimeoutReturnsPromptly(t *testing.T) {
	installStalledDf(t)
	done := startAvailable(DiskSpace{timeout: 100 * time.Millisecond}, context.Background(), t.TempDir())

	_, err := waitAvailable(t, done, time.Second)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}
}

func TestDiskSpaceDefaultTimeoutIsTenSeconds(t *testing.T) {
	if dfTimeout != 10*time.Second {
		t.Fatalf("dfTimeout = %v, want 10s", dfTimeout)
	}
}
