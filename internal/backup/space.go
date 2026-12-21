package backup

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// dfTimeout bounds one df invocation. A process stuck in an uninterruptible
// wait is abandoned by the caller after this long; its goroutine finishes when
// the process eventually returns.
const dfTimeout = 10 * time.Second

// SpaceChecker reports free bytes on the filesystem that holds the backup
// output. The default reads the host filesystem with `df`; the controller
// tests replace it with a fake.
type SpaceChecker interface {
	AvailableBytes(ctx context.Context, path string) (int64, error)
}

// DiskSpace is the production SpaceChecker.
type DiskSpace struct {
	// timeout overrides dfTimeout in tests; zero uses dfTimeout.
	timeout time.Duration
}

// AvailableBytes implements SpaceChecker for the host filesystem above path.
// An unreadable path or an expired df timeout is reported as an error, and the
// caller skips the check rather than failing a backup it cannot size. Caller
// cancellation is reported immediately even when the df process never exits.
func (d DiskSpace) AvailableBytes(ctx context.Context, path string) (int64, error) {
	dir := nearestExistingDir(path)
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("df %s: %w", dir, err)
	}
	timeout := d.timeout
	if timeout <= 0 {
		timeout = dfTimeout
	}
	childCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(childCtx, "df", "-Pk", dir)
	type result struct {
		out []byte
		err error
	}
	// The buffer lets the process goroutine finish after we stop waiting.
	done := make(chan result, 1)
	go func() {
		out, err := cmd.Output()
		done <- result{out: out, err: err}
	}()
	var res result
	select {
	case <-childCtx.Done():
		if err := ctx.Err(); err != nil {
			return 0, fmt.Errorf("df %s: %w", dir, err)
		}
		return 0, fmt.Errorf("df %s: %w", dir, context.DeadlineExceeded)
	case res = <-done:
		if err := ctx.Err(); err != nil {
			return 0, fmt.Errorf("df %s: %w", dir, err)
		}
		if childCtx.Err() == context.DeadlineExceeded {
			return 0, fmt.Errorf("df %s: %w", dir, context.DeadlineExceeded)
		}
	}
	if res.err != nil {
		return 0, fmt.Errorf("df %s: %w", dir, res.err)
	}
	lines := strings.Split(strings.TrimSpace(string(res.out)), "\n")
	if len(lines) < 2 {
		return 0, fmt.Errorf("df %s: unexpected output", dir)
	}
	fields := strings.Fields(lines[len(lines)-1])
	if len(fields) < 4 {
		return 0, fmt.Errorf("df %s: unexpected output %q", dir, lines[len(lines)-1])
	}
	kib, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("df %s: available %q: %w", dir, fields[3], err)
	}
	return kib * 1024, nil
}

// requiredImageSpace is the conservative estimate for one image payload: the
// inspected size plus a 10% margin and one MiB for the manifest and filesystem
// overhead.
func requiredImageSpace(bytes int64) int64 {
	if bytes < 0 {
		bytes = 0
	}
	return bytes + bytes/10 + 1<<20
}

func nearestExistingDir(path string) string {
	cur := filepath.Clean(path)
	for {
		if info, err := os.Stat(cur); err == nil {
			if info.IsDir() {
				return cur
			}
			return filepath.Dir(cur)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return cur
		}
		cur = parent
	}
}
