//go:build !unix

package backup

import "os"

const hostOpenNonblockFlag = 0

type hostFileKey struct {
	dev uint64
	ino uint64
}

func hostFileIdentity(info os.FileInfo) (hostFileKey, uint64, bool) {
	return hostFileKey{}, 0, false
}
