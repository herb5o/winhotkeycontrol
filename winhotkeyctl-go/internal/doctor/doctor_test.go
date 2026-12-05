package doctor

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"winhotkeyctl/internal/model"
	"winhotkeyctl/internal/reg"
)

type readProbe func(path, name string) (model.Value, bool, error)

func (fn readProbe) GetValue(path, name string) (model.Value, bool, error) { return fn(path, name) }
func (readProbe) SetValue(string, string, model.Value) error {
	panic("doctor attempted a registry write")
}
func (readProbe) DeleteValue(string, string) error { panic("doctor attempted a registry delete") }

func TestRun(t *testing.T) {
	dir := t.TempDir()
	items := Run(readProbe(func(path, name string) (model.Value, bool, error) {
		if path != reg.Advanced || name != reg.DisabledHotkeys {
			t.Fatalf("unexpected registry lookup %q %q", path, name)
		}
		return model.Value{Type: "DWord", Data: []byte("42")}, true, nil
	}), dir)
	if len(items) != 4 || items[2].Status != "warn" || items[3].Status != "ok" {
		t.Fatalf("unexpected doctor results: %+v", items)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("data probe left files: %v, %v", entries, err)
	}

	items = Run(readProbe(func(_, _ string) (model.Value, bool, error) {
		return model.Value{Type: "ExpandString", Data: []byte(`"C"`)}, true, nil
	}), dir)
	if items[2].Status != "ok" {
		t.Fatalf("ExpandString should be accepted: %+v", items[2])
	}

	items = Run(readProbe(func(_, _ string) (model.Value, bool, error) {
		return model.Value{}, false, errors.New("registry read failed")
	}), filepath.Join(dir, "missing"))
	if items[2].Status != "error" || items[3].Status != "error" {
		t.Fatalf("unexpected doctor results: %+v", items)
	}
}
