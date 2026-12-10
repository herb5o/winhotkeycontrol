package journal

import (
	"os"
	"path/filepath"
	"testing"

	"winhotkeyctl/internal/model"
)

func TestJournalApplyUndoState(t *testing.T) {
	j := New(filepath.Join(t.TempDir(), "state", "journal.jsonl"))
	if entries, err := j.List(0); err != nil || len(entries) != 0 {
		t.Fatalf("empty journal = %+v, %v", entries, err)
	}
	apply := model.JournalEntry{Action: "apply", Snapshot: "first", Mods: []string{"a", "b"}, Reverted: []string{"c"}}
	undo := model.JournalEntry{Action: "undo", Snapshot: "second", Reverted: []string{"a"}}
	if err := j.Append(apply); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(undo); err != nil {
		t.Fatal(err)
	}
	state, err := j.GetState()
	if err != nil || len(state) != 3 {
		t.Fatalf("state = %+v, %v", state, err)
	}
	if state["a"].Action != "undo" || state["a"].Snapshot != "second" || state["b"].Action != "apply" || state["c"].Action != "apply" {
		t.Fatalf("unexpected state: %+v", state)
	}
	entries, err := j.List(1)
	if err != nil || len(entries) != 1 || entries[0].TS == "" || entries[0].Action != "undo" || entries[0].Mods == nil || entries[0].Errors == nil {
		t.Fatalf("latest entries = %+v, %v", entries, err)
	}
}

func TestJournalLegacyAndMalformedRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	data := "\xef\xbb\xbf" + `{"ts":"2026-12-05T14:00:00.1234567+08:00","action":"apply","snapshot":"old","mods":["a"],"reverted":[],"errors":["旧版错误"]}` + "\r\n\r\n{broken\r\n" +
		`{"ts":"2026-12-05T14:00:01+08:00","action":"undo","snapshot":"old","mods":[],"reverted":["a"]}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	j := New(path)
	if err := j.Append(model.JournalEntry{Action: "apply", Snapshot: "new", Mods: []string{"b"}}); err != nil {
		t.Fatal(err)
	}
	entries, err := j.List(0)
	if err != nil || len(entries) != 3 || entries[0].Snapshot != "new" || entries[1].Action != "undo" || entries[2].Snapshot != "old" {
		t.Fatalf("legacy entries = %+v, %v", entries, err)
	}
	if got := entries[2]; len(got.Errors) != 1 || got.Errors[0] != "旧版错误" || len(got.Issues) != 0 {
		t.Fatalf("legacy error text must remain readable: %+v", got)
	}
}
