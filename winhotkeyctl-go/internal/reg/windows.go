//go:build windows

package reg

import (
	"encoding/json"
	"errors"
	"fmt"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"winhotkeyctl/internal/model"
)

const errAccessDenied = windows.ERROR_ACCESS_DENIED

func subkey(path string) (string, error) {
	canonical, err := CanonicalPath(path)
	if err != nil {
		return "", err
	}
	return canonical[len(`HKCU\`):], nil
}

func (Windows) GetValue(path, name string) (model.Value, bool, error) {
	var v model.Value
	sub, err := subkey(path)
	if err != nil {
		return v, false, err
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, sub, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return v, false, nil
	}
	if err != nil {
		return v, false, fmt.Errorf("read %s: %w", path, err)
	}
	defer key.Close()

	_, typ, err := key.GetValue(name, nil)
	if errors.Is(err, registry.ErrNotExist) {
		return v, false, nil
	}
	if err != nil && !errors.Is(err, registry.ErrShortBuffer) {
		return v, false, fmt.Errorf("read %s\\%s: %w", path, name, err)
	}

	var actual uint32
	var data any
	switch typ {
	case registry.DWORD, registry.QWORD:
		data, actual, err = key.GetIntegerValue(name)
		v.Type = "DWord"
		if typ == registry.QWORD {
			v.Type = "QWord"
		}
	case registry.SZ, registry.EXPAND_SZ:
		// GetStringValue returns the literal text even for REG_EXPAND_SZ.
		data, actual, err = key.GetStringValue(name)
		v.Type = "String"
		if typ == registry.EXPAND_SZ {
			v.Type = "ExpandString"
		}
	case registry.BINARY:
		data, actual, err = key.GetBinaryValue(name)
		v.Type = "Binary"
	case registry.MULTI_SZ:
		var strs []string
		strs, actual, err = key.GetStringsValue(name)
		data = append([]string{}, strs...)
		v.Type = "MultiString"
	default:
		return v, false, fmt.Errorf("read %s\\%s: unsupported registry type %d", path, name, typ)
	}
	if errors.Is(err, registry.ErrNotExist) {
		return model.Value{}, false, nil
	}
	if err != nil {
		return model.Value{}, false, fmt.Errorf("read %s\\%s: %w", path, name, err)
	}
	if typ != actual {
		return model.Value{}, false, fmt.Errorf("read %s\\%s: registry type changed during read", path, name)
	}
	v.Data, err = json.Marshal(data)
	return v, err == nil, err
}

func (Windows) SetValue(path, name string, v model.Value) error {
	sub, err := subkey(path)
	if err != nil {
		return err
	}
	if _, err := windows.UTF16PtrFromString(name); err != nil {
		return fmt.Errorf("invalid registry value name: %w", err)
	}
	raw, err := model.NormalizeData(v.Type, v.Data)
	if err != nil {
		return err
	}

	var write func(registry.Key) error
	switch v.Type {
	case "DWord", "QWord":
		var n uint64
		if err := json.Unmarshal(raw, &n); err != nil {
			return err
		}
		if v.Type == "DWord" {
			write = func(k registry.Key) error { return k.SetDWordValue(name, uint32(n)) }
		} else {
			write = func(k registry.Key) error { return k.SetQWordValue(name, n) }
		}
	case "String", "ExpandString":
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return err
		}
		if _, err := windows.UTF16PtrFromString(s); err != nil {
			return fmt.Errorf("invalid registry string: %w", err)
		}
		if v.Type == "String" {
			write = func(k registry.Key) error { return k.SetStringValue(name, s) }
		} else {
			write = func(k registry.Key) error { return k.SetExpandStringValue(name, s) }
		}
	case "Binary":
		var b []byte
		if err := json.Unmarshal(raw, &b); err != nil {
			return err
		}
		write = func(k registry.Key) error { return k.SetBinaryValue(name, b) }
	case "MultiString":
		var ss []string
		if err := json.Unmarshal(raw, &ss); err != nil {
			return err
		}
		for _, s := range ss {
			if _, err := windows.UTF16PtrFromString(s); err != nil {
				return fmt.Errorf("invalid registry string: %w", err)
			}
		}
		write = func(k registry.Key) error { return k.SetStringsValue(name, ss) }
	default:
		return fmt.Errorf("unsupported registry value type %q", v.Type)
	}

	key, _, err := registry.CreateKey(registry.CURRENT_USER, sub, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open/create %s for writing: %w", path, err)
	}
	defer key.Close()
	if err := write(key); err != nil {
		return fmt.Errorf("write %s\\%s: %w", path, name, err)
	}
	return nil
}

func (Windows) DeleteValue(path, name string) error {
	sub, err := subkey(path)
	if err != nil {
		return err
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, sub, registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open %s for deletion: %w", path, err)
	}
	defer key.Close()
	if err := key.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("delete %s\\%s: %w", path, name, err)
	}
	return nil
}
