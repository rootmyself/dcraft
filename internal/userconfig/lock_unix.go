//go:build unix

package userconfig

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/rootmyself/dcraft/internal/state"
)

// lockWait bounds how long a writer waits for a peer's read-modify-write. A
// language save is a short critical section, so a longer wait would only hide a
// stuck process.
const lockWait = 5 * time.Second

// acquireLock takes the exclusive user-config lock across processes. The
// returned function releases it exactly once.
func acquireLock(root string) (func(), error) {
	path := filepath.Join(root, LockFileName)
	f, err := state.OpenPrivateFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, &Error{Kind: KindLockFailed, Detail: err.Error()}
	}
	deadline := time.Now().Add(lockWait)
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() {
				_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
				_ = f.Close()
			}, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) {
			_ = f.Close()
			return nil, &Error{Kind: KindLockFailed, Detail: err.Error()}
		}
		if time.Now().After(deadline) {
			_ = f.Close()
			return nil, &Error{Kind: KindLockBusy, Detail: path}
		}
		time.Sleep(20 * time.Millisecond)
	}
}
