package backup

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// installStalledDf puts a df earlier on PATH that ignores termination and keeps
// a child holding stdout open, so even a killed df does not let Wait return
// until that child exits. It simulates a process stuck in an uninterruptible
// wait.
func installStalledDf(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("stalled df shim requires a POSIX shell")
	}
	bin := t.TempDir()
	pidFile := filepath.Join(t.TempDir(), "df-child.pid")
	script := "#!/bin/sh\n" +
		"trap '' TERM INT\n" +
		"sleep 5 &\n" +
		"echo $! > \"$DF_STALL_PID_FILE\"\n" +
		"wait\n"
	if err := os.WriteFile(filepath.Join(bin, "df"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DF_STALL_PID_FILE", pidFile)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Cleanup(func() {
		deadline := time.Now().Add(time.Second)
		for {
			data, err := os.ReadFile(pidFile)
			if err == nil {
				if pid, convErr := strconv.Atoi(strings.TrimSpace(string(data))); convErr == nil {
					if process, findErr := os.FindProcess(pid); findErr == nil {
						_ = process.Kill()
					}
				}
				return
			}
			if time.Now().After(deadline) {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	})
}

func availableWithin(t *testing.T, checker SpaceChecker, ctx context.Context, path string, limit time.Duration) (int64, error, time.Duration) {
	t.Helper()
	type result struct {
		available int64
		err       error
	}
	done := make(chan result, 1)
	start := time.Now()
	go func() {
		available, err := checker.AvailableBytes(ctx, path)
		done <- result{available: available, err: err}
	}()
	select {
	case res := <-done:
		return res.available, res.err, time.Since(start)
	case <-time.After(limit):
		t.Fatalf("AvailableBytes did not return within %v", limit)
		return 0, nil, 0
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
	installStalledDf(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(500*time.Millisecond, cancel)

	_, err, elapsed := availableWithin(t, DiskSpace{}, ctx, t.TempDir(), 2*time.Second)
	if elapsed > 2*time.Second {
		t.Fatalf("AvailableBytes blocked for %v after cancellation", elapsed)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestDiskSpaceTimeoutReturnsPromptly(t *testing.T) {
	installStalledDf(t)

	_, err, elapsed := availableWithin(t, DiskSpace{timeout: 500 * time.Millisecond}, context.Background(), t.TempDir(), 2*time.Second)
	if elapsed > 2*time.Second {
		t.Fatalf("AvailableBytes blocked for %v after timeout", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}
}
