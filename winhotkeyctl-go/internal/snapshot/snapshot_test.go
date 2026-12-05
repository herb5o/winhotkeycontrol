package snapshot

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"winhotkeyctl/internal/model"
	"winhotkeyctl/internal/reg"
)

type memoryRegistry map[string]model.Value

func (r memoryRegistry) GetValue(path, name string) (model.Value, bool, error) {
	value, ok := r[path+"|"+name]
	return value, ok, nil
}

func (r memoryRegistry) SetValue(path, name string, v model.Value) error {
	r[path+"|"+name] = v
	return nil
}

func (r memoryRegistry) DeleteValue(path, name string) error {
	delete(r, path+"|"+name)
	return nil
}

func TestSnapshotRestoreRoundTrip(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	const policy = `HKCU\Software\Policies\Example`
	initial := model.Snapshot{Tag: "before change", Mods: []string{"example"}, Values: []model.SnapshotValue{
		{Kind: "hotkeyChar", Path: reg.Advanced, Name: reg.DisabledHotkeys, Type: "String"},
		{Kind: "value", Path: policy, Name: "Flags", Type: "QWord", Existed: true, Data: json.RawMessage(`18446744073709551615`)},
		{Kind: "value", Path: policy, Name: "Location", Type: "ExpandString", Existed: true, Data: json.RawMessage(`"%TEMP%"`)},
	}}
	saved, err := store.Save(initial)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := time.Parse(time.RFC3339Nano, saved.CreatedAt); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(saved.SnapshotID)
	if err != nil {
		t.Fatal(err)
	}
	if string(loaded.Values[0].Data) != "null" {
		t.Fatalf("missing value data = %s", loaded.Values[0].Data)
	}
	registry := memoryRegistry{
		reg.Advanced + "|" + reg.DisabledHotkeys: {Type: "String", Data: json.RawMessage(`"C"`)},
		policy + "|Flags":                        {Type: "String", Data: json.RawMessage(`"wrong type"`)},
	}
	if errs := Restore(registry, loaded); len(errs) > 0 {
		t.Fatal(errs)
	}
	if _, exists, _ := registry.GetValue(reg.Advanced, reg.DisabledHotkeys); exists {
		t.Fatal("originally missing data was not deleted")
	}
	for _, row := range initial.Values[1:] {
		got, exists, _ := registry.GetValue(row.Path, row.Name)
		if !exists || got.Type != row.Type || string(got.Data) != string(row.Data) {
			t.Fatalf("%s = %+v, exists=%t", row.Name, got, exists)
		}
	}
	newer, err := store.Save(model.Snapshot{CreatedAt: "2099-01-01T01:00:00+01:00"})
	if err != nil {
		t.Fatal(err)
	}
	if saved.SnapshotID == newer.SnapshotID {
		t.Fatal("reused snapshot ID")
	}
	summaries, err := store.List()
	if err != nil || len(summaries) != 2 || summaries[0].SnapshotID != newer.SnapshotID {
		t.Fatalf("list = %+v, %v", summaries, err)
	}
	if _, err := store.Load("../" + saved.SnapshotID); err == nil {
		t.Fatal("path traversal accepted")
	}
}

func TestLegacySnapshot(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	const id = "20260102-030405"
	raw := "\xef\xbb\xbf" + `{"snapshotId":"20260102-030405","values":[
        {"kind":"hotkeyChar","path":"HKCU:\\Software\\Explorer","name":"DisabledHotkeys","data":"V","type":"String"},
        {"kind":"value","path":"HKCU:\\Software\\Explorer","name":"Flags","data":-1,"type":"DWord","existed":true}
    ]}`
	if err := os.WriteFile(filepath.Join(store.Dir, id+".json"), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	snap, err := store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	registry := memoryRegistry{}
	if errs := Restore(registry, snap); len(errs) != 0 {
		t.Fatal(errs)
	}
	if got := string(registry[`HKCU\Software\Explorer|DisabledHotkeys`].Data); got != `"V"` {
		t.Fatalf("legacy DisabledHotkeys = %s", got)
	}
	if got := string(registry[`HKCU\Software\Explorer|Flags`].Data); got != "4294967295" {
		t.Fatalf("legacy DWORD = %s", got)
	}
}

func TestRestorePrevalidates(t *testing.T) {
	registry := memoryRegistry{}
	snap := model.Snapshot{Values: []model.SnapshotValue{
		{Path: `HKCU\Software\Example`, Name: "Valid", Existed: true, Type: "String", Data: json.RawMessage(`"ok"`)},
		{Path: `HKCU\Software\Example`, Name: "Invalid", Existed: true, Type: "DWord", Data: json.RawMessage(`null`)},
	}}
	errs := Restore(registry, snap)
	var rowErr *RestoreError
	if len(errs) != 1 || !errors.As(errs[0], &rowErr) || rowErr.Name != "Invalid" || len(registry) != 0 {
		t.Fatalf("restore = %v, registry = %+v", errs, registry)
	}
}

func TestScanPreservesHealthySnapshots(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	saved, err := store.Save(model.Snapshot{Mods: []string{"sample"}, Values: []model.SnapshotValue{{Kind: "value", Path: `HKCU\Software\Sample`, Name: "X"}}})
	if err != nil {
		t.Fatal(err)
	}
	const damaged = "20260102-030406"
	if err := os.WriteFile(filepath.Join(store.Dir, damaged+".json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	list, issues, err := store.Scan()
	if err != nil || len(issues) != 1 || len(list) != 1 || list[0].SnapshotID != saved.SnapshotID {
		t.Fatalf("scan: list=%v, issues=%v, err=%v", list, issues, err)
	}
	if _, err := store.Load(damaged); err == nil {
		t.Fatal("damaged snapshot can be loaded")
	}
}
