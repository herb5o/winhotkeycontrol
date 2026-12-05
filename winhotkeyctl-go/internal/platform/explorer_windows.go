package platform

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	restartMu              sync.Mutex
	createProcessWithToken = windows.NewLazySystemDLL("advapi32.dll").NewProc("CreateProcessWithTokenW")
)

func shellPID() (uint32, error) {
	w := windows.GetShellWindow()
	if w == 0 {
		return 0, nil
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(w, &pid); err != nil {
		return 0, err
	}
	return pid, nil
}

// RestartExplorer only replaces the Explorer process that owns the desktop shell.
func RestartExplorer() error {
	restartMu.Lock()
	defer restartMu.Unlock()

	pid, err := shellPID()
	if err != nil {
		return fmt.Errorf("find desktop shell: %w", err)
	}
	if pid == 0 {
		return fmt.Errorf("no desktop shell found")
	}

	var session, shellSession uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session); err != nil {
		return fmt.Errorf("identify current session: %w", err)
	}
	if err := windows.ProcessIdToSessionId(pid, &shellSession); err != nil {
		return fmt.Errorf("identify shell session: %w", err)
	}
	if session != shellSession {
		return fmt.Errorf("desktop shell belongs to a different session")
	}

	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return fmt.Errorf("open desktop shell: %w", err)
	}
	defer windows.CloseHandle(process)

	image := make([]uint16, 32768)
	n := uint32(len(image))
	if err := windows.QueryFullProcessImageName(process, 0, &image[0], &n); err != nil {
		return fmt.Errorf("identify desktop shell: %w", err)
	}
	exe := windows.UTF16ToString(image[:n])
	winDir, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return fmt.Errorf("locate Windows directory: %w", err)
	}
	if !strings.EqualFold(filepath.Clean(exe), filepath.Join(winDir, "explorer.exe")) {
		return fmt.Errorf("desktop shell is not Windows Explorer: %s", exe)
	}

	caller := windows.GetCurrentProcessToken()
	elevated, err := tokenElevated(caller)
	if err != nil {
		return fmt.Errorf("check current token elevation: %w", err)
	}
	var access uint32 = windows.TOKEN_QUERY
	if elevated {
		access |= windows.TOKEN_DUPLICATE | windows.TOKEN_ASSIGN_PRIMARY
	}
	var token windows.Token
	if err := windows.OpenProcessToken(process, access, &token); err != nil {
		return fmt.Errorf("open Explorer token: %w", err)
	}
	defer token.Close()
	if err := checkShellToken(caller, token); err != nil {
		return err
	}

	// Prepare the replacement without running it. If Windows won't create a
	// non-elevated replacement, leave the existing shell untouched.
	replacement, err := prepareExplorer(exe, elevated, token)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(replacement.Process)
	defer windows.CloseHandle(replacement.Thread)
	started := false
	defer func() {
		if !started {
			windows.TerminateProcess(replacement.Process, 0)
		}
	}()

	if current, err := shellPID(); err != nil || current != pid {
		return fmt.Errorf("desktop shell changed before restart")
	}
	if err := windows.TerminateProcess(process, 0); err != nil {
		return fmt.Errorf("stop Explorer: %w", err)
	}
	if status, err := windows.WaitForSingleObject(process, 5000); err != nil {
		return fmt.Errorf("wait for Explorer to stop: %w", err)
	} else if status != windows.WAIT_OBJECT_0 {
		return fmt.Errorf("Explorer did not stop within 5 seconds")
	}

	// Windows may already bring the shell back itself.
	if replacementShellAppeared(pid, time.Second) {
		return nil
	}
	if _, err := windows.ResumeThread(replacement.Thread); err != nil {
		return fmt.Errorf("start Explorer: %w", err)
	}
	started = true
	if !replacementShellAppeared(pid, 5*time.Second) {
		return fmt.Errorf("Explorer started but the desktop shell did not reappear within 5 seconds")
	}
	return nil
}

func checkShellToken(caller, token windows.Token) error {
	shellUser, err := token.GetTokenUser()
	if err != nil {
		return fmt.Errorf("identify Explorer user: %w", err)
	}
	callerUser, err := caller.GetTokenUser()
	if err != nil {
		return fmt.Errorf("identify current user: %w", err)
	}
	if !callerUser.User.Sid.Equals(shellUser.User.Sid) {
		return fmt.Errorf("Explorer belongs to a different user")
	}

	elevated, err := tokenElevated(token)
	if err != nil {
		return fmt.Errorf("check Explorer token elevation: %w", err)
	}
	if elevated {
		return fmt.Errorf("will not relaunch Explorer with an elevated token")
	}
	return nil
}

func tokenElevated(token windows.Token) (bool, error) {
	var elevated, n uint32
	err := windows.GetTokenInformation(token, windows.TokenElevation, (*byte)(unsafe.Pointer(&elevated)), 4, &n)
	return elevated != 0, err
}

func prepareExplorer(exe string, elevated bool, token windows.Token) (pi windows.ProcessInformation, err error) {
	app, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return pi, err
	}
	dir, err := windows.UTF16PtrFromString(filepath.Dir(exe))
	if err != nil {
		return pi, err
	}
	var si windows.StartupInfo
	si.Cb = uint32(unsafe.Sizeof(si))
	const flags = windows.CREATE_SUSPENDED | windows.CREATE_NO_WINDOW
	if !elevated {
		if err := windows.CreateProcess(app, nil, nil, nil, false, flags, nil, dir, &si, &pi); err != nil {
			return pi, fmt.Errorf("prepare Explorer restart: %w", err)
		}
		return pi, nil
	}

	// Do not inherit this process's elevated token. Use the shell's own token,
	// in the current session, via the supported Windows API.
	if err := createProcessWithToken.Find(); err != nil {
		return pi, err
	}
	ok, _, callErr := createProcessWithToken.Call(uintptr(token), 0, uintptr(unsafe.Pointer(app)), 0, flags, 0, uintptr(unsafe.Pointer(dir)), uintptr(unsafe.Pointer(&si)), uintptr(unsafe.Pointer(&pi)))
	if ok == 0 {
		return pi, fmt.Errorf("prepare non-elevated Explorer restart: %w", callErr)
	}
	return pi, nil
}

func replacementShellAppeared(oldPID uint32, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if pid, err := shellPID(); err == nil && pid != 0 && pid != oldPID {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
}
