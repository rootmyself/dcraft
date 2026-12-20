//go:build unix

package backup

import (
	"os"
	"syscall"
)

// hostOpenNonblockFlag keeps opening a swapped-in FIFO from blocking; the
// SameFile and regular-file checks reject it after the open.
const hostOpenNonblockFlag = syscall.O_NONBLOCK

type hostFileKey struct {
	dev uint64
	ino uint64
}

// hostFileIdentity returns the inode identity used to detect hardlinks. On
// platforms without dev/ino this reports false and duplicate files are
// archived as separate regular files.
func hostFileIdentity(info os.FileInfo) (hostFileKey, uint64, bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return hostFileKey{}, 0, false
	}
	return hostFileKey{dev: uint64(stat.Dev), ino: uint64(stat.Ino)}, uint64(stat.Nlink), true
}
