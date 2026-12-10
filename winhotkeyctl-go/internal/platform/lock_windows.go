package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// LockUserData serializes changes across processes sharing this user's HKCU.
// The lock is intentionally outside portable storage so both modes share it.
func LockUserData() (func(), error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	return lockFile(filepath.Join(dir, ".winhotkeyctl-operation.lock"))
}

// LockStorage protects the journal and snapshots in a shared portable directory.
func LockStorage(dir string) (func(), error) {
	return lockFile(filepath.Join(dir, ".operation.lock"))
}

func IsOperationBusy(err error) bool { return errors.Is(err, windows.ERROR_LOCK_VIOLATION) }

func lockFile(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	var offset windows.Overlapped
	handle := windows.Handle(f.Fd())
	err = windows.LockFileEx(handle, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &offset)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("lock %s: %w", path, err)
	}
	return func() {
		_ = windows.UnlockFileEx(handle, 0, 1, 0, &offset)
		_ = f.Close()
	}, nil
}
