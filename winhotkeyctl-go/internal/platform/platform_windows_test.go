package platform

import (
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestRelaunchRequiresSameAccount(t *testing.T) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateRelaunch([]string{"--portable", relaunchSIDPrefix + user.User.Sid.String()}); err != nil {
		t.Fatal(err)
	}
	if err := ValidateRelaunch([]string{relaunchSIDPrefix + "S-1-0-0"}); err == nil {
		t.Fatal("accepted a different user's SID")
	}
}

func TestOperationLockContention(t *testing.T) {
	path := filepath.Join(t.TempDir(), "operation.lock")
	release, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	second, busy := lockFile(path)
	if second != nil {
		second()
	}
	release()
	if busy == nil {
		t.Fatal("second handle acquired an already held lock")
	}
	again, err := lockFile(path)
	if err != nil {
		t.Fatalf("lock not released: %v", err)
	}
	again()
}
