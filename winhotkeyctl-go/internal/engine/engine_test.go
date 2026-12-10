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
	values      map[string]model.Value
	writes      int
	writeError  error
	readErrors  map[string]error
	writeErrors map[string]error
}

func (m *memoryRegistry) GetValue(path, name string) (model.Value, bool, error) {
	key := (address{path, name}).key()
	if err := m.readErrors[key]; err != nil {
		return model.Value{}, false, err
	}
	v, ok := m.values[key]
	return v, ok, nil
}
func (m *memoryRegistry) SetValue(path, name string, v model.Value) error {
	if m.writeError != nil {
		return m.writeError
	}
	if err := m.writeErrors[(address{path, name}).key()]; err != nil {
		return err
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
	if mem.writes != 0 || restarts != 0 || len(preview.PreviewChanges) != 1 {
		t.Fatalf("invalid preview: %+v", preview)
	}
	diff := preview.PreviewChanges[0]
	if diff.Code != "value_diff" || len(diff.Args) != 3 || diff.Args[0] != a.String() || diff.Args[2] != `"bBbAaEH" (String)` {
		t.Fatalf("wrong preview notice: %+v", diff)
	}
	if _, err := os.Stat(e.snaps.Dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("preview created snapshot storage: %v", err)
	}
	req.DryRun = false
	applied := e.Apply(req)
	requireOK(t, applied)
	current, _, _ := mem.GetValue(a.path, a.name)
	if current.Type != "String" || string(current.Data) != `"bBbAaEH"` || mem.writes != 1 || restarts != 1 {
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
	issue := r.Errors[0]
	if issue.Code != "registry_access_denied" || len(issue.Args) != 1 || issue.Args[0] != noWinKeysAddress.String() || issue.Detail != windows.ERROR_ACCESS_DENIED.Error() {
		t.Fatalf("wrong denial notice: %+v", issue)
	}
	entries, err := e.ListJournal(1)
	if err != nil || len(entries) != 1 || len(entries[0].Issues) != 1 || entries[0].Issues[0].Code != issue.Code || entries[0].Issues[0].Detail != issue.Detail {
		t.Fatalf("denial detail not persisted: %+v, %v", entries, err)
	}
	if fallback := entries[0].Errors; len(fallback) != 1 || !strings.Contains(fallback[0], issue.Detail) {
		t.Fatalf("missing diagnostic for legacy journal readers: %v", fallback)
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
	if got := string(mem.values[a.key()].Data); got != `"EH"` && got != `"HE"` {
		t.Fatalf("got %s, want both E and H", got)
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

func TestDisableDoesNotDeleteUnownedPolicy(t *testing.T) {
	e, mem := fixture(t)
	a := address{`HKCU\Software\Classes\ms-officeapp\Shell\Open\Command`, ""}
	for _, v := range []string{`"custom"`, `"rundll32"`} {
		mem.values[a.key()] = model.Value{Type: "String", Data: json.RawMessage(v)}
		r := e.Apply(model.ApplyRequest{DisableIDs: []string{"win-office-key"}})
		requireOK(t, r)
		if got := string(mem.values[a.key()].Data); got != v || mem.writes != 0 || r.SnapshotID != "" {
			t.Fatalf("unowned value changed: got=%s want=%s writes=%d", got, v, mem.writes)
		}
	}
}

func TestDisableRestoresRecordedPolicyBaseline(t *testing.T) {
	e, mem := fixture(t)
	a := address{`HKCU\Software\Classes\ms-officeapp\Shell\Open\Command`, ""}
	mem.values[a.key()] = model.Value{Type: "String", Data: json.RawMessage(`"custom"`)}
	requireOK(t, e.Apply(model.ApplyRequest{EnableIDs: []string{"win-office-key"}}))
	disabled := e.Apply(model.ApplyRequest{DisableIDs: []string{"win-office-key"}})
	requireOK(t, disabled)
	if got := string(mem.values[a.key()].Data); got != `"custom"` {
		t.Fatalf("did not restore original value: %s", got)
	}
	requireOK(t, e.Undo(disabled.SnapshotID, false))
	requireOK(t, e.Apply(model.ApplyRequest{DisableIDs: []string{"win-office-key"}}))
	if got := string(mem.values[a.key()].Data); got != `"custom"` {
		t.Fatalf("undo did not restore ownership of the original value: %s", got)
	}
}

func TestUndoKeepsUntouchedValuesAndRejectsConflicts(t *testing.T) {
	e, mem := fixture(t)
	a := address{`HKCU\Software\Classes\ms-officeapp\Shell\Open\Command`, ""}
	mem.values[a.key()] = model.Value{Type: "String", Data: json.RawMessage(`"rundll32"`)}
	r := e.Apply(model.ApplyRequest{EnableIDs: []string{"win-e-explorer", "win-office-key"}})
	requireOK(t, r)
	mem.values[a.key()] = model.Value{Type: "String", Data: json.RawMessage(`"later"`)}
	requireOK(t, e.Undo(r.SnapshotID, false))
	if got := string(mem.values[a.key()].Data); got != `"later"` {
		t.Fatalf("undo changed an untouched value: %s", got)
	}

	r = e.Apply(model.ApplyRequest{EnableIDs: []string{"win-e-explorer", "win-office-key"}})
	requireOK(t, r)
	requireOK(t, e.Apply(model.ApplyRequest{EnableIDs: []string{"win-h-voice"}}))
	writes := mem.writes
	undo := e.Undo(r.SnapshotID, false)
	if undo.Success || len(undo.Errors) == 0 || mem.writes != writes {
		t.Fatalf("conflicting rollback must not write anything: %+v", undo)
	}
	if issue := undo.Errors[0]; issue.Code != "rollback_conflict" || len(issue.Args) != 3 || issue.Args[0] != hotkeysAddress.String() || issue.Detail != "" {
		t.Fatalf("wrong conflict notice: %+v", issue)
	}
}

func TestRollbackSkipsFailedWrites(t *testing.T) {
	e, mem := fixture(t)
	a := address{`HKCU\Software\Classes\ms-officeapp\Shell\Open\Command`, ""}
	mem.writeErrors = map[string]error{a.key(): windows.ERROR_ACCESS_DENIED}
	r := e.Apply(model.ApplyRequest{EnableIDs: []string{"win-e-explorer", "win-office-key"}})
	if r.Success || !r.NeedAdmin || r.SnapshotID == "" {
		t.Fatalf("expected partial write: %+v", r)
	}
	entries, err := e.ListJournal(1)
	if err != nil || len(entries) != 1 || strings.Join(entries[0].Mods, ",") != "win-e-explorer" {
		t.Fatalf("journal should only mark confirmed writes: %+v, %v", entries, err)
	}
	mem.values[a.key()] = model.Value{Type: "String", Data: json.RawMessage(`"later"`)}
	requireOK(t, e.Undo(r.SnapshotID, false))
	if got := string(mem.values[a.key()].Data); got != `"later"` {
		t.Fatalf("rollback touched a failed write: %s", got)
	}
	if _, ok := mem.values[hotkeysAddress.key()]; ok {
		t.Fatal("confirmed write was not rolled back")
	}
}

func TestOverviewKeepsReadableModsWhenOneReadFails(t *testing.T) {
	e, mem := fixture(t)
	a := address{`HKCU\Software\Microsoft\Clipboard`, "EnableClipboardHistory"}
	mem.readErrors = map[string]error{a.key(): errors.New("test read failure")}
	mem.values[hotkeysAddress.key()] = model.Value{Type: "ExpandString", Data: json.RawMessage(`"eſ"`)}
	ov, err := e.Overview()
	if err != nil {
		t.Fatal(err)
	}
	views := map[string]model.ModView{}
	for _, m := range ov.Mods {
		views[m.ID] = m
	}
	v := views["win-v-clipboard"]
	if v.Status != "unknown" || len(v.Ops) != 1 || !strings.Contains(v.Ops[0].Error, "test read failure") {
		t.Fatalf("bad unreadable view: %+v", v)
	}
	if views["win-e-explorer"].Status != "enabled" || views["win-s-search"].Status != "disabled" {
		t.Fatal("unrelated read failed or non-ASCII character was treated as a hotkey")
	}
	requireOK(t, e.Apply(model.ApplyRequest{EnableIDs: []string{"win-h-voice"}}))
	if got := string(mem.values[hotkeysAddress.key()].Data); got != `"eſH"` {
		t.Fatalf("editing H should preserve unrelated characters, got %s", got)
	}
}

func TestUndoRejectsSameBytesFromNewerWrite(t *testing.T) {
	e, mem := fixture(t)
	a := address{`HKCU\Software\Classes\ms-officeapp\Shell\Open\Command`, ""}
	on := model.ApplyRequest{EnableIDs: []string{"win-office-key"}}
	first := e.Apply(on)
	requireOK(t, first)
	requireOK(t, e.Apply(model.ApplyRequest{DisableIDs: []string{"win-office-key"}}))
	mem.values[a.key()] = model.Value{Type: "String", Data: json.RawMessage(`"new-original"`)}
	next := e.Apply(on)
	requireOK(t, next)
	if r := e.Undo(first.SnapshotID, false); r.Success || mem.writes != 3 {
		t.Fatalf("stale undo must not touch a newer write with the same bytes: %+v", r)
	}
	requireOK(t, e.Undo(next.SnapshotID, false))
	if got := string(mem.values[a.key()].Data); got != `"new-original"` {
		t.Fatalf("did not restore the latest original: %s", got)
	}
}

func TestUndoFollowsRestoredWriteLineage(t *testing.T) {
	e, mem := fixture(t)
	first := e.Apply(model.ApplyRequest{EnableIDs: []string{"win-e-explorer"}})
	requireOK(t, first)
	second := e.Apply(model.ApplyRequest{EnableIDs: []string{"win-h-voice"}})
	requireOK(t, second)
	requireOK(t, e.Undo(second.SnapshotID, false))
	requireOK(t, e.Undo(first.SnapshotID, false))
	if _, exists := mem.values[hotkeysAddress.key()]; exists {
		t.Fatal("sequential undo did not reach the original absence")
	}
}

func TestUndoRecoversConfirmedRowsAfterInterruption(t *testing.T) {
	e, mem := fixture(t)
	r := e.Apply(model.ApplyRequest{EnableIDs: []string{"win-e-explorer", "win-office-key"}})
	requireOK(t, r)
	saved, err := e.snaps.Load(r.SnapshotID)
	if err != nil {
		t.Fatal(err)
	}
	saved.Values[1].WriteStatus = model.WritePending
	if err := e.snaps.Update(saved); err != nil {
		t.Fatal(err)
	}
	summaries, err := e.ListSnapshots()
	if err != nil || len(summaries) != 1 || summaries[0].RestoreStatus != "partial" {
		t.Fatalf("expected confirmed rows to be recoverable: %+v, %v", summaries, err)
	}
	undo := e.Undo(r.SnapshotID, false)
	requireOK(t, undo)
	if mem.writes != 3 || len(undo.Logs) == 0 || undo.Logs[0].Code != "pending_write_skipped" || len(undo.Logs[0].Args) != 1 || !strings.Contains(undo.Logs[0].Args[0], "ms-officeapp") {
		t.Fatalf("pending row was not skipped and reported: %+v", undo)
	}
}

func TestUndoRejectsOtherProfileSnapshot(t *testing.T) {
	e, mem := fixture(t)
	r := e.Apply(model.ApplyRequest{EnableIDs: []string{"win-e-explorer"}})
	requireOK(t, r)
	e.snaps.Profile = "different-profile"
	if undo := e.Undo(r.SnapshotID, false); undo.Success || mem.writes != 1 {
		t.Fatalf("must not apply values from another profile: %+v", undo)
	}
}
