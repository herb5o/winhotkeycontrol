// Package journal manages the append-only operation ledger.
package journal

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"winhotkeyctl/internal/model"
)

// Serialize access across Journal instances in this process.
var mu sync.Mutex

type Journal struct{ path string }

func New(path string) *Journal { return &Journal{path: path} }

func (j *Journal) Append(entry model.JournalEntry) error {
	if entry.TS == "" {
		entry.TS = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if entry.Host == "" {
		entry.Host, _ = os.Hostname()
	}
	if entry.User == "" {
		entry.User = os.Getenv("USERNAME")
		if entry.User == "" {
			entry.User = os.Getenv("USER")
		}
	}
	if entry.Mods == nil {
		entry.Mods = []string{}
	}
	if entry.Reverted == nil {
		entry.Reverted = []string{}
	}
	if entry.Errors == nil {
		entry.Errors = []string{}
	}
	row, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(j.path), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(j.path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Size() > 0 {
		var last [1]byte
		if _, err := f.ReadAt(last[:], info.Size()-1); err != nil {
			return err
		}
		if last[0] != '\n' {
			row = append([]byte{'\n'}, row...)
		}
	}
	if _, err := f.Write(append(row, '\n')); err != nil {
		return err
	}
	return f.Close()
}

// List returns valid rows in reverse append order. A nonpositive limit
// returns all entries. Blank and malformed rows are skipped, as in PowerShell.
func (j *Journal) List(limit int) ([]model.JournalEntry, error) {
	out := []model.JournalEntry{}
	if err := j.scan(func(e model.JournalEntry) { out = append(out, e) }); err != nil {
		return nil, err
	}
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	for i, k := 0, len(out)-1; i < k; i, k = i+1, k-1 {
		out[i], out[k] = out[k], out[i]
	}
	return out, nil
}

func (j *Journal) GetState() (map[string]model.JournalRef, error) {
	out := map[string]model.JournalRef{}
	err := j.scan(func(e model.JournalEntry) {
		ref := model.JournalRef{TS: e.TS, Action: e.Action, Snapshot: e.Snapshot}
		for _, group := range [][]string{e.Mods, e.Reverted} {
			for _, id := range group {
				id = strings.ToLower(strings.TrimSpace(id))
				if id != "" {
					out[id] = ref
				}
			}
		}
	})
	return out, err
}

func (j *Journal) scan(visit func(model.JournalEntry)) error {
	mu.Lock()
	defer mu.Unlock()
	f, err := os.Open(j.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	rd := bufio.NewReader(f)
	for first := true; ; first = false {
		line, err := rd.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return err
		}
		if first {
			line = bytes.TrimPrefix(line, []byte{0xef, 0xbb, 0xbf})
		}
		var e model.JournalEntry
		if json.Unmarshal(line, &e) == nil && (e.Action == "apply" || e.Action == "undo") {
			visit(e)
		}
		if err == io.EOF {
			return nil
		}
	}
}
