package backup

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// SpaceChecker reports free bytes on the filesystem that holds the backup
// output. The default reads the host filesystem with `df`; the controller
// tests replace it with a fake.
type SpaceChecker interface {
	AvailableBytes(path string) (int64, error)
}

// DiskSpace is the production SpaceChecker.
type DiskSpace struct{}

// AvailableBytes implements SpaceChecker for the host filesystem above path.
// An unreadable path is reported as an error, and the caller skips the check
// rather than failing a backup it cannot size.
func (DiskSpace) AvailableBytes(path string) (int64, error) {
	dir := nearestExistingDir(path)
	out, err := exec.Command("df", "-Pk", dir).Output()
	if err != nil {
		return 0, fmt.Errorf("df %s: %w", dir, err)
	}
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
