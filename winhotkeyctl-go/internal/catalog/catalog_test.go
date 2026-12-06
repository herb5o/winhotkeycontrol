package catalog

import (
	"winhotkeyctl/mods"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestAllBuiltinMods(t *testing.T) {
	entries, err := mods.FS.ReadDir(".")
	if err != nil || len(entries) != 32 {
		t.Fatalf("embedded files = %d, err = %v", len(entries), err)
	}
	all, err := Load("")
	if err != nil || len(all) != 32 {
		t.Fatalf("embedded mods = %d, err = %v", len(all), err)
	}
}

func TestExternalOverrideAndValidation(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "override.json")
	override := `{"id":"win-e-explorer","name":"override","risk":"low","restart":"none","ops":[{"kind":"hotkeyChar","char":"n"}]}`
	if err := os.WriteFile(file, []byte(override), 0600); err != nil {
		t.Fatal(err)
	}
	all, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range all {
		if m.ID == "win-e-explorer" && (m.Name != "override" || m.Ops[0].Char != "N") {
			t.Fatalf("not overridden: %+v", m)
		}
	}
	if len(all) != 32 {
		t.Fatalf("overlay expanded catalog: %d", len(all))
	}
	for _, invalid := range []string{
		strings.Replace(override, `"char":"n"`, `"char":"10"`, 1),
		strings.Replace(override, `"low"`, `"critical"`, 1),
		strings.Replace(override, `"none"`, `"reboot"`, 1),
		strings.Replace(override, `{"kind":"hotkeyChar","char":"n"}`, `{"kind":"value","path":"HKLM\\Software","name":"Outside","type":"DWord","data":1}`, 1),
		strings.Replace(override, `{"kind":"hotkeyChar","char":"n"}`, `{"kind":"value","path":"HKCU\\Software","name":"Overflow","type":"DWord","data":4294967296}`, 1),
	} {
		if _, err := read(fstest.MapFS{"bad.json": &fstest.MapFile{Data: []byte(invalid)}}); err == nil {
			t.Fatalf("accepted invalid mod %s", invalid)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "duplicate.json"), []byte(override), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate was not rejected: %v", err)
	}
}
