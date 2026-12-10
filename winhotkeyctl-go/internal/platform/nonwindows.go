//go:build !windows

package platform

import (
	"errors"
	"runtime"
)

var errUnsupported = errors.New("Windows desktop integration is unavailable on this platform")

func IsAdmin() bool                      { return false }
func IdentifyOS() string                 { return runtime.GOOS }
func RestartAsAdmin() error              { return errUnsupported }
func RestartExplorer() error             { return errUnsupported }
func Open(string) error                  { return errUnsupported }
func ValidateRelaunch([]string) error    { return errUnsupported }
func LockUserData() (func(), error)      { return nil, errUnsupported }
func LockStorage(string) (func(), error) { return nil, errUnsupported }
func RegistryProfile() string            { return runtime.GOOS }
func IsOperationBusy(error) bool         { return false }
