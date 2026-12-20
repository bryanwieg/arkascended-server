package backup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"pkg/ark/filelock"
)

// ErrLockHeld marks an instance lock that another holder kept for the whole timeout.
var ErrLockHeld = errors.New("lock held")

// lockHeldError keeps the user-facing text while matching ErrLockHeld.
type lockHeldError struct{ msg string }

func (e lockHeldError) Error() string { return e.msg }
func (lockHeldError) Unwrap() error   { return ErrLockHeld }

// InstanceLockDir is the directory holding instance's lock file.
func InstanceLockDir(backupRoot, instance string) string {
	return filepath.Join(backupRoot, instance)
}

// withInstanceLockUnless runs fn directly when the caller already holds the lock.
func withInstanceLockUnless(held bool, lockDir, instance string, timeout time.Duration, fn func() error) error {
	if held {
		return fn()
	}
	return WithInstanceLock(lockDir, instance, timeout, fn)
}

func instanceLockPath(lockDir, instance string) string {
	return filepath.Join(lockDir, fmt.Sprintf(".%s-backup.lock", instance))
}

// AcquireInstanceLock takes the kernel lock for instance, retrying every 2 s
// until timeout (0 = one try). Still held → an error wrapping ErrLockHeld.
func AcquireInstanceLock(lockDir, instance string, timeout time.Duration) (func(), error) {
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		return nil, err
	}
	lockPath := instanceLockPath(lockDir, instance)
	release, err := filelock.Acquire(lockPath, timeout, 2*time.Second)
	if errors.Is(err, filelock.ErrHeld) {
		return nil, lockHeldError{fmt.Sprintf("Error: backup lock is held for %s: %s", instance, lockPath)}
	}
	return release, err
}

// WithInstanceLock runs fn while holding the instance lock.
func WithInstanceLock(lockDir, instance string, timeout time.Duration, fn func() error) error {
	release, err := AcquireInstanceLock(lockDir, instance, timeout)
	if err != nil {
		return err
	}
	defer release()
	return fn()
}

// InstanceLockHeld reports whether anyone holds the instance lock, without taking it.
func InstanceLockHeld(lockDir, instance string) (bool, error) {
	return filelock.Held(instanceLockPath(lockDir, instance))
}
