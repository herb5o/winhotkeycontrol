package platform

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

func IsAdmin() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

// RegistryProfile identifies the HKCU being edited, including in portable mode.
func RegistryProfile() string {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	host, hostErr := os.Hostname()
	if err != nil || hostErr != nil {
		return ""
	}
	return strings.ToLower(host) + "/" + user.User.Sid.String()
}

func IdentifyOS() string {
	v := windows.RtlGetVersion()
	return fmt.Sprintf("Windows %d.%d (build %d)", v.MajorVersion, v.MinorVersion, v.BuildNumber)
}

const relaunchSIDPrefix = "--winhotkeyctl-relaunch-sid="

// ValidateRelaunch prevents a credential-based UAC relaunch from using a
// different user's HKCU or migrating state into that user's profile.
func ValidateRelaunch(args []string) error {
	for _, arg := range args {
		sid, ok := strings.CutPrefix(arg, relaunchSIDPrefix)
		if !ok {
			continue
		}
		user, err := windows.GetCurrentProcessToken().GetTokenUser()
		if err != nil {
			return err
		}
		if sid != user.User.Sid.String() {
			return fmt.Errorf("管理员凭据属于另一账户；未读取或更改其设置。请用原账户运行 winhotkeyctl")
		}
	}
	return nil
}

func RestartAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable: %w", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("resolve working directory: %w", err)
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return fmt.Errorf("identify current user: %w", err)
	}
	args := make([]string, 0, len(os.Args))
	for _, arg := range os.Args[1:] {
		if !strings.HasPrefix(arg, relaunchSIDPrefix) {
			args = append(args, windows.EscapeArg(arg))
		}
	}
	args = append(args, windows.EscapeArg(relaunchSIDPrefix+user.User.Sid.String()))
	return shellExecute("runas", exe, strings.Join(args, " "), cwd)
}

func Open(target string) error {
	return shellExecute("", target, "", "")
}

func shellExecute(verb, target, args, cwd string) error {
	if target == "" {
		return fmt.Errorf("shell target is empty")
	}
	fields := [4]string{verb, target, args, cwd}
	var ptrs [4]*uint16
	for i, field := range fields {
		if field == "" {
			continue
		}
		p, err := windows.UTF16PtrFromString(field)
		if err != nil {
			return fmt.Errorf("invalid shell argument: %w", err)
		}
		ptrs[i] = p
	}
	if err := windows.ShellExecute(0, ptrs[0], ptrs[1], ptrs[2], ptrs[3], windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("open %q via Windows shell: %w", target, err)
	}
	return nil
}
