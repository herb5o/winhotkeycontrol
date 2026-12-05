package doctor

import (
	"errors"
	"fmt"
	"os"
	"runtime"

	"winhotkeyctl/internal/model"
	"winhotkeyctl/internal/platform"
	"winhotkeyctl/internal/reg"
)

func Run(store reg.RegistryStore, dataDir string) []model.DoctorItem {
	osItem := model.DoctorItem{Name: "Operating system", Status: "ok", Detail: platform.IdentifyOS()}
	if runtime.GOOS != "windows" {
		osItem.Status = "error"
		osItem.Detail += ": Windows is required for registry and Explorer integration"
	}

	admin := model.DoctorItem{Name: "Elevation", Status: "ok", Detail: "Not elevated. Most HKCU settings do not need administrator access."}
	if platform.IsAdmin() {
		admin.Detail = "Running with an elevated token."
	}

	registry := model.DoctorItem{Name: "DisabledHotkeys", Status: "ok", Detail: "Value is not set."}
	if store == nil {
		registry.Status, registry.Detail = "error", "Registry store is unavailable."
	} else if v, exists, err := store.GetValue(reg.Advanced, reg.DisabledHotkeys); err != nil {
		registry.Status, registry.Detail = "error", err.Error()
	} else if exists && v.Type != "String" && v.Type != "ExpandString" {
		registry.Status, registry.Detail = "warn", fmt.Sprintf("Expected String or ExpandString, found %s.", v.Type)
	} else if exists {
		registry.Detail = fmt.Sprintf("Current value: %s", v.Data)
	}

	data := model.DoctorItem{Name: "Data directory", Status: "ok", Detail: dataDir}
	if err := probeDataDir(dataDir); err != nil {
		data.Status, data.Detail = "error", err.Error()
	}

	return []model.DoctorItem{osItem, admin, registry, data}
}

func probeDataDir(dir string) error {
	if dir == "" {
		return errors.New("data directory is not configured")
	}
	f, err := os.CreateTemp(dir, ".winhotkeyctl-doctor-*")
	if err != nil {
		return fmt.Errorf("probe write access to %q: %w", dir, err)
	}
	_, writeErr := f.WriteString("winhotkeyctl")
	if err := errors.Join(writeErr, f.Close(), os.Remove(f.Name())); err != nil {
		return fmt.Errorf("check data directory %q: %w", dir, err)
	}
	return nil
}
