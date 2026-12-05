package reg

import (
	"errors"
	"fmt"
	"strings"

	"winhotkeyctl/internal/model"
)

const (
	Advanced        = `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`
	DisabledHotkeys = "DisabledHotkeys"
)

type RegistryStore interface {
	GetValue(path, name string) (model.Value, bool, error)
	SetValue(path, name string, v model.Value) error
	DeleteValue(path, name string) error
}

type Windows struct{}

var _ RegistryStore = Windows{}

func CanonicalPath(path string) (string, error) {
	root, subkey, ok := strings.Cut(path, `\`)
	if !ok || (!strings.EqualFold(root, "HKCU") && !strings.EqualFold(root, "HKCU:")) || subkey == "" || strings.ContainsAny(subkey, "\x00/") {
		return "", fmt.Errorf("invalid HKCU registry path %q", path)
	}
	for _, part := range strings.Split(subkey, `\`) {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("invalid HKCU registry path %q", path)
		}
	}
	return `HKCU\` + subkey, nil
}

func NeedsAdmin(path string, err error) bool {
	if _, pathErr := CanonicalPath(path); pathErr != nil {
		return false
	}
	return errors.Is(err, errAccessDenied)
}
