//go:build !unix

package userconfig

// acquireLock cannot coordinate across processes on a platform without Unix
// flock. An explicit unsupported error is safer than an in-process mutex that
// would still lose a concurrent writer's update.
func acquireLock(string) (func(), error) {
	return nil, &Error{
		Kind:   KindLockUnsupported,
		Detail: "cross-process user config locking is unsupported on this platform",
	}
}
