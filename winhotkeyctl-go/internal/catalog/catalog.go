package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"winhotkeyctl/internal/model"
	"winhotkeyctl/internal/reg"
	"winhotkeyctl/mods"
)

func Load(externalDir string) ([]model.Mod, error) {
	builtin, err := read(mods.FS)
	if err != nil {
		return nil, fmt.Errorf("embedded catalog: %w", err)
	}
	if externalDir != "" {
		external, err := read(os.DirFS(externalDir))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("catalog %s: %w", externalDir, err)
		}
		for id, mod := range external {
			builtin[id] = mod
		}
	}
	result := make([]model.Mod, 0, len(builtin))
	for _, mod := range builtin {
		result = append(result, mod)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func read(fsys fs.FS) (map[string]model.Mod, error) {
	files, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	result := make(map[string]model.Mod)
	for _, file := range files {
		name := file.Name()
		if file.IsDir() || !strings.EqualFold(path.Ext(name), ".json") {
			continue
		}
		contents, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		var mod model.Mod
		if err := json.Unmarshal(bytes.TrimPrefix(contents, []byte{0xef, 0xbb, 0xbf}), &mod); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if err := validate(&mod); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		id := strings.ToLower(mod.ID)
		if _, exists := result[id]; exists {
			return nil, fmt.Errorf("%s: duplicate mod id %q", name, mod.ID)
		}
		result[id] = mod
	}
	return result, nil
}

func validate(m *model.Mod) error {
	if m.ID == "" || m.ID != strings.TrimSpace(m.ID) {
		return fmt.Errorf("invalid mod id %q", m.ID)
	}
	switch m.Risk {
	case "low", "medium", "high":
	default:
		return fmt.Errorf("invalid risk %q", m.Risk)
	}
	switch m.Restart {
	case "explorer", "logon", "none":
	default:
		return fmt.Errorf("invalid restart %q", m.Restart)
	}
	if len(m.Ops) == 0 {
		return fmt.Errorf("mod %q has no operations", m.ID)
	}
	if m.Docs == nil {
		m.Docs = []string{}
	}
	for i := range m.Ops {
		if err := validateOp(&m.Ops[i]); err != nil {
			return fmt.Errorf("operation %d: %w", i+1, err)
		}
	}
	return nil
}

func validateOp(op *model.Op) error {
	switch op.Kind {
	case "hotkeyChar":
		if len(op.Char) != 1 || !(op.Char[0] >= 'A' && op.Char[0] <= 'Z' || op.Char[0] >= 'a' && op.Char[0] <= 'z') {
			return fmt.Errorf("char must be a single ASCII letter")
		}
		op.Char = strings.ToUpper(op.Char)
	case "value":
		if !strings.HasPrefix(strings.ToUpper(op.Path), `HKCU\`) {
			return fmt.Errorf("path must start with HKCU\\")
		}
		p, err := reg.CanonicalPath(op.Path)
		if err != nil {
			return err
		}
		op.Path = p
		if strings.ContainsRune(op.Name, 0) {
			return fmt.Errorf("value name cannot contain NUL")
		}
		switch op.Type {
		case "DWord", "QWord", "String", "ExpandString":
		default:
			return fmt.Errorf("invalid value type %q", op.Type)
		}
		op.Data, err = model.NormalizeData(op.Type, op.Data)
		return err
	default:
		return fmt.Errorf("invalid operation kind %q", op.Kind)
	}
	return nil
}
