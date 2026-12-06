package engine

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"golang.org/x/sys/windows"

	"winhotkeyctl/internal/catalog"
	"winhotkeyctl/internal/model"
	"winhotkeyctl/internal/reg"
)

type memoryRegistry struct {
	values     map[string]model.Value
	writes     int
	writeError error
}

func (m *memoryRegistry) GetValue(path, name string) (model.Value, bool, error) {
	v, ok := m.values[(address{path, name}).key()]
	return v, ok, nil
}
func (m *memoryRegistry) SetValue(path, name string, v model.Value) error {
	if m.writeError != nil {
		return m.writeError
	}
	m.writes++
	m.values[(address{path, name}).key()] = v
	return nil
}
func (m *memoryRegistry) DeleteValue(path, name string) error {
	if m.writeError != nil {
		return m.writeError
	}
	m.writes++
	delete(m.values, (address{path, name}).key())
	return nil
}

func fixture(t *testing.T) (*Engine, *memoryRegistry) {
	t.Helper()
	mods, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	memory := &memoryRegistry{values: map[string]model.Value{}}
	return New(memory, mods, t.TempDir()), memory
}

func requireOK(t *testing.T, r model.ActionResult) {
	t.Helper()
	if !r.Success {
		t.Fatalf("operation failed: %+v", r)
	}
}

func TestHotkeyApplyPreviewUndo(t *testing.T) {
	e, mem := fixture(t)
	a := hotkeysAddress
	original := model.Value{Type: "String", Data: json.RawMessage(`"bBbAa"`)}
	mem.values[a.key()] = original
	restarts := 0
	e.restartExplorer = func() error { restarts++; return nil }
	req := model.ApplyRequest{EnableIDs: []string{"win-e-explorer", "win-h-voice"}, RestartExplorer: true, DryRun: true}
	preview := e.Apply(req)
	requireOK(t, preview)
	if mem.writes != 0 || restarts != 0 || len(preview.PreviewChanges) != 1 || !strings.Contains(preview.PreviewChanges[0], `"ABEH"`) {
		t.Fatalf("invalid preview: %+v", preview)
	}
	if _, err := os.Stat(e.snaps.Dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("preview created snapshot storage: %v", err)
	}
	req.DryRun = false
	applied := e.Apply(req)
	requireOK(t, applied)
	current, _, _ := mem.GetValue(a.path, a.name)
	if current.Type != "String" || string(current.Data) != `"ABEH"` || mem.writes != 1 || restarts != 1 {
		t.Fatalf("bad applied value: %+v, writes=%d restarts=%d", current, mem.writes, restarts)
	}
	undone := e.Undo(applied.SnapshotID, false)
	requireOK(t, undone)
	current, _, _ = mem.GetValue(a.path, a.name)
	if current.Type != original.Type || string(current.Data) != string(original.Data) {
		t.Fatalf("restored %+v, want %+v", current, original)
	}
	entries, err := e.ListJournal(1)
	if err != nil || len(entries) != 1 || entries[0].Action != "undo" || strings.Join(entries[0].Reverted, ",") != "win-e-explorer,win-h-voice" {
		t.Fatalf("journal = %+v, %v", entries, err)
	}
	snaps, err := e.ListSnapshots()
	if err != nil || len(snaps) != 2 || !strings.HasPrefix(snaps[0].Tag, "before-undo:") {
		t.Fatalf("snapshots = %+v, %v", snaps, err)
	}
}

func TestDisableDeletesEmptyValue(t *testing.T) {
	e, mem := fixture(t)
	mem.values[hotkeysAddress.key()] = model.Value{Type: "ExpandString", Data: json.RawMessage(`"eeE"`)}
	requireOK(t, e.Apply(model.ApplyRequest{DisableIDs: []string{"win-e-explorer"}}))
	if _, exists := mem.values[hotkeysAddress.key()]; exists {
		t.Fatal("empty DisabledHotkeys was not deleted")
	}
}

func TestPolicyDeniedNeedsAdmin(t *testing.T) {
	e, _ := fixture(t)
	e.store.(*memoryRegistry).writeError = windows.ERROR_ACCESS_DENIED
	r := e.Apply(model.ApplyRequest{EnableIDs: []string{"no-win-keys"}})
	if r.Success || !r.NeedAdmin || r.SnapshotID == "" || len(r.Errors) != 1 {
		t.Fatalf("denial not classified: %+v", r)
	}
}

func TestConcurrentBatchesDoNotLoseLetters(t *testing.T) {
	e, mem := fixture(t)
	var wg sync.WaitGroup
	for _, id := range []string{"win-e-explorer", "win-h-voice"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if r := e.Apply(model.ApplyRequest{EnableIDs: []string{id}}); !r.Success {
				t.Errorf("apply %s: %+v", id, r)
			}
		}()
	}
	wg.Wait()
	a := address{reg.Advanced, reg.DisabledHotkeys}
	if got := string(mem.values[a.key()].Data); got != `"EH"` {
		t.Fatalf("got %s, want EH", got)
	}
}

func TestApplyNoChangesSkipsSnapshotAndLogonUndoSkipsExplorer(t *testing.T) {
	e, mem := fixture(t)
	restarts := 0
	e.restartExplorer = func() error { restarts++; return nil }

	// Apply a logon-only mod, then apply it again with no effective change.
	first := e.Apply(model.ApplyRequest{EnableIDs: []string{"win-l-lock"}, RestartExplorer: true})
	requireOK(t, first)
	if restarts != 0 || first.Restarted != "logon_required" {
		t.Fatalf("unexpected restart on logon-only mod: %+v, restarts=%d", first, restarts)
	}

	noop := e.Apply(model.ApplyRequest{EnableIDs: []string{"win-l-lock"}, RestartExplorer: true})
	requireOK(t, noop)
	if noop.SnapshotID != "" {
		t.Fatalf("no-op apply created snapshot %q", noop.SnapshotID)
	}
	if snaps, err := e.ListSnapshots(); err != nil || len(snaps) != 1 {
		t.Fatalf("expected 1 snapshot, got %+v, err=%v", snaps, err)
	}

	undone := e.Undo(first.SnapshotID, true)
	requireOK(t, undone)
	if restarts != 0 || undone.Restarted != "logon_required" {
		t.Fatalf("logon-only undo unexpectedly restarted Explorer: %+v, restarts=%d", undone, restarts)
	}
	if _, exists := mem.values[(address{`HKCU\Software\Microsoft\Windows\CurrentVersion\Policies\System`, "DisableLockWorkstation"}).key()]; exists {
		t.Fatal("DisableLockWorkstation was not removed on undo")
	}
}

func TestDefaultRegistryValueApplyAndUndo(t *testing.T) {
	e, mem := fixture(t)
	defAddr := address{`HKCU\Software\Classes\ms-officeapp\Shell\Open\Command`, ""}
	if got := defAddr.String(); !strings.HasSuffix(got, `\(Default)`) {
		t.Fatalf("unexpected default address label: %s", got)
	}

	applied := e.Apply(model.ApplyRequest{EnableIDs: []string{"win-office-key"}})
	requireOK(t, applied)
	if v, ok := mem.values[defAddr.key()]; !ok || string(v.Data) != `"rundll32"` {
		t.Fatalf("default value not written: ok=%v val=%+v", ok, v)
	}

	ov, err := e.overview()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, m := range ov.Mods {
		if m.ID == "win-office-key" {
			found = true
			if m.Status != "enabled" {
				t.Fatalf("win-office-key status = %s, want enabled", m.Status)
			}
		}
	}
	if !found {
		t.Fatal("win-office-key missing from overview")
	}

	requireOK(t, e.Undo(applied.SnapshotID, false))
	if _, exists := mem.values[defAddr.key()]; exists {
		t.Fatal("default value was not deleted on undo")
	}
}
