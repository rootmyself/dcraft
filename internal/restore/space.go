package restore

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

const defaultDFTimeout = 10 * time.Second

// SpaceChecker reports free bytes on the filesystem that actually holds the
// safety backup directory. The default checks the host filesystem with `df`
// because the safety archive is written through a host bind mount; named
// volume capacity itself is checked by the helper's own failure.
type SpaceChecker interface {
	AvailableBytes(ctx context.Context, path string) (int64, error)
}

// DiskSpace is the production SpaceChecker.
type DiskSpace struct {
	timeout time.Duration
}

func (d DiskSpace) dfTimeout() time.Duration {
	if d.timeout > 0 {
		return d.timeout
	}
	return defaultDFTimeout
}

func (d DiskSpace) AvailableBytes(ctx context.Context, path string) (int64, error) {
	dir := nearestExistingDir(path)
	timeout := d.dfTimeout()
	cmdCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, "df", "-Pk", dir)

	type result struct {
		out []byte
		err error
	}
	// Output can stay blocked after the child is signalled if its wait is
	// uninterruptible or a descendant keeps the pipe open. Wait in the
	// background and return on cancellation or the child timeout instead;
	// the buffered channel lets that goroutine finish without leaking.
	done := make(chan result, 1)
	go func() {
		out, err := cmd.Output()
		done <- result{out: out, err: err}
	}()

	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-cmdCtx.Done():
		if ctxErr := ctx.Err(); ctxErr != nil {
			return 0, ctxErr
		}
		return 0, fmt.Errorf("df %s: timed out after %s: %w", dir, timeout, context.DeadlineExceeded)
	case res := <-done:
		if ctxErr := ctx.Err(); ctxErr != nil {
			return 0, ctxErr
		}
		if cmdCtx.Err() != nil {
			return 0, fmt.Errorf("df %s: timed out after %s: %w", dir, timeout, context.DeadlineExceeded)
		}
		if res.err != nil {
			return 0, fmt.Errorf("df %s: %w", dir, res.err)
		}
		return parseDFAvailable(dir, res.out)
	}
}

func parseDFAvailable(dir string, out []byte) (int64, error) {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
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

// requiredSpace is a conservative estimate: the current content plus a 10%
// margin and one MiB for the archive metadata and filesystem overhead.
func requiredSpace(current ContentSummary) int64 {
	base := current.Bytes
	if base < 0 {
		base = 0
	}
	return base + base/10 + 1<<20
}
