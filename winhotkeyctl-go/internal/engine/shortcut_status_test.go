package engine

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"winhotkeyctl/internal/model"
)

func TestShortcutScanReadsCurrentConfigWithoutWrites(t *testing.T) {
	e, mem := fixture(t)
	e.restartExplorer = func() error { t.Fatal("scan attempted to restart Explorer"); return nil }
	// Make history unusable: detection should still depend only on registry reads.
	if err := os.WriteFile(e.snaps.Dir, []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	set := func(a address, typ, raw string) {
		mem.values[a.key()] = model.Value{Type: typ, Data: json.RawMessage(raw)}
	}
	set(hotkeysAddress, "ExpandString", `"eEaLſ"`)
	set(shortcutSettings['C'].address, "DWord", "1")
	set(shortcutSettings['G'].address, "DWord", "0")
	set(shortcutSettings['V'].address, "DWord", "0")

	scan := e.ScanShortcutStatus()
	if _, err := time.Parse(time.RFC3339, scan.CheckedAt); err != nil {
		t.Fatal(err)
	}
	if len(scan.Shortcuts) != 26 || scan.NoWinKeys != "off" || !scan.DisabledHotkeysKnown || scan.DisabledHotkeys != "eEaLſ" || len(scan.Warnings) != 0 {
		t.Fatalf("unexpected scan: %+v", scan)
	}
	for ch, want := range map[byte]string{'A': "blocked", 'C': "restricted", 'E': "blocked", 'G': "restricted", 'H': "clear", 'L': "clear", 'S': "clear", 'V': "restricted", 'Z': "clear"} {
		assertShortcut(t, scan, ch, want)
	}

	set(noWinKeysAddress, "DWord", "1")
	set(shortcutSettings['L'].address, "DWord", "1")
	scan = e.ScanShortcutStatus()
	if scan.NoWinKeys != "on" {
		t.Fatalf("NoWinKeys = %q", scan.NoWinKeys)
	}
	assertShortcut(t, scan, 'E', "blocked")
	assertShortcut(t, scan, 'H', "restricted")
	assertShortcut(t, scan, 'L', "blocked")
	if mem.writes != 0 {
		t.Fatalf("scan wrote %d registry values", mem.writes)
	}
	if journal, err := e.ListJournal(0); err != nil || len(journal) != 0 {
		t.Fatalf("unexpected scan journal: %v, %v", journal, err)
	}
}

type failingReadStore struct {
	*memoryRegistry
	bad address
}

func (s failingReadStore) GetValue(path, name string) (model.Value, bool, error) {
	if (address{path, name}).key() == s.bad.key() {
		return model.Value{}, false, errors.New("access denied")
	}
	return s.memoryRegistry.GetValue(path, name)
}

func TestShortcutScanDistinguishesUnknownFromClear(t *testing.T) {
	e, mem := fixture(t)
	e.store = failingReadStore{mem, noWinKeysAddress}
	mem.values[hotkeysAddress.key()] = model.Value{Type: "DWord", Data: json.RawMessage(`1`)}
	mem.values[shortcutSettings['L'].address.key()] = model.Value{Type: "DWord", Data: json.RawMessage(`1`)}
	scan := e.ScanShortcutStatus()
	if scan.NoWinKeys != "unknown" || scan.DisabledHotkeysKnown || len(scan.Warnings) != 2 {
		t.Fatalf("bad uncertainty metadata: %+v", scan)
	}
	assertShortcut(t, scan, 'A', "unknown")
	assertShortcut(t, scan, 'L', "blocked")

	e.store = mem
	delete(mem.values, hotkeysAddress.key())
	mem.values[shortcutSettings['G'].address.key()] = model.Value{Type: "String", Data: json.RawMessage(`"0"`)}
	scan = e.ScanShortcutStatus()
	assertShortcut(t, scan, 'A', "clear")
	assertShortcut(t, scan, 'G', "unknown")
	if len(scan.Warnings) != 1 || !strings.Contains(scan.Warnings[0], "AllowGameBar") {
		t.Fatalf("warnings = %v", scan.Warnings)
	}
}

func assertShortcut(t *testing.T, scan model.ShortcutScan, ch byte, want string) {
	t.Helper()
	row := scan.Shortcuts[ch-'A']
	if row.Key != "Win+"+string(ch) || row.Status != want || (want != "clear" && len(row.Reasons) == 0) {
		t.Fatalf("Win+%c = %+v, want %s", ch, row, want)
	}
}

func TestOverviewDetectsRulesOutsideAZScan(t *testing.T) {
	e, mem := fixture(t)
	ids := []string{
		"no-win-keys", "prtscn-snipping", "win-alt-g-gamedvr", "win-ctrl-c-colorfilter",
		"win-ctrl-enter-narrator", "win-office-key", "win-plus-magnifier", "win-shift-s-snipping",
	}
	scanned := make(map[string]bool)
	for _, row := range e.ScanShortcutStatus().Shortcuts {
		scanned[strings.ToUpper(row.Key)] = true
	}
	assertViews := func(defaultStatus string, exceptions map[string]string) {
		t.Helper()
		ov, err := e.Overview()
		if err != nil {
			t.Fatal(err)
		}
		views := make(map[string]model.ModView)
		for _, view := range ov.Mods {
			views[view.ID] = view
		}
		for _, id := range ids {
			view := views[id]
			want := defaultStatus
			if status, ok := exceptions[id]; ok {
				want = status
			}
			if scanned[strings.ToUpper(view.KeyLabel)] || len(view.Ops) == 0 || view.Status != want {
				t.Errorf("%s: expected %s from the rule outside A–Z, got %+v", id, want, view)
			}
		}
	}

	assertViews("disabled", nil) // Absent values are readable but do not match.
	for _, id := range ids {
		for _, op := range e.byID[id].Ops {
			mem.values[addressOf(op).key()] = model.Value{Type: op.Type, Data: op.Data}
		}
	}
	assertViews("enabled", nil)

	delete(mem.values, addressOf(e.byID["win-alt-g-gamedvr"].Ops[0]).key())
	mem.readErrors = map[string]error{addressOf(e.byID["prtscn-snipping"].Ops[0]).key(): errors.New("test read failure")}
	assertViews("enabled", map[string]string{"win-alt-g-gamedvr": "partial", "prtscn-snipping": "unknown"})
	if mem.writes != 0 {
		t.Fatalf("detection wrote %d registry values", mem.writes)
	}
}
