//go:build !windows

package reg

import (
	"errors"
	"os"

	"winhotkeyctl/internal/model"
)

var (
	errAccessDenied = os.ErrPermission
	errUnsupported  = errors.New("Windows registry is unavailable on this platform")
)

func (Windows) GetValue(path, name string) (model.Value, bool, error) {
	return model.Value{}, false, errUnsupported
}

func (Windows) SetValue(path, name string, v model.Value) error {
	return errUnsupported
}

func (Windows) DeleteValue(path, name string) error {
	return errUnsupported
}
