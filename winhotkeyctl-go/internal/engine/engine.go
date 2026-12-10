package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"winhotkeyctl/internal/journal"
	"winhotkeyctl/internal/model"
	"winhotkeyctl/internal/platform"
	"winhotkeyctl/internal/reg"
	"winhotkeyctl/internal/snapshot"
)

type Engine struct {
	mu              sync.Mutex
	store           reg.RegistryStore
	mods            []model.Mod
	byID            map[string]model.Mod
	dataDir         string
	snaps           snapshot.Store
	journal         *journal.Journal
	restartExplorer func() error
}

func New(store reg.RegistryStore, mods []model.Mod, dataDir string) *Engine {
	e := &Engine{
		store: store, mods: mods, byID: make(map[string]model.Mod, len(mods)), dataDir: dataDir,
		snaps:           snapshot.Store{Dir: filepath.Join(dataDir, "snapshots"), Profile: platform.RegistryProfile()},
		journal:         journal.New(filepath.Join(dataDir, "journal.jsonl")),
		restartExplorer: platform.RestartExplorer,
	}
	for _, m := range mods {
		e.byID[strings.ToLower(m.ID)] = m
	}
	return e
}

type address struct{ path, name string }

var hotkeysAddress = address{reg.Advanced, reg.DisabledHotkeys}

func (a address) key() string { return strings.ToLower(a.path + "\x00" + a.name) }
func (a address) String() string {
	if a.name == "" {
		return a.path + `\(Default)`
	}
	return a.path + `\` + a.name
}

func addressOf(op model.Op) address {
	if op.Kind == "hotkeyChar" {
		return hotkeysAddress
	}
	return address{op.Path, op.Name}
}

type stored struct {
	value  model.Value
	exists bool
}

func (e *Engine) read(a address) (stored, error) {
	v, present, err := e.store.GetValue(a.path, a.name)
	return stored{v, present}, err
}

func (v stored) text() string {
	if !v.exists {
		return "<缺省>"
	}
	if v.value.Type == "String" || v.value.Type == "ExpandString" {
		var text string
		if json.Unmarshal(v.value.Data, &text) == nil {
			return text
		}
	}
	return string(v.value.Data)
}

func (v stored) formatted() string {
	if !v.exists {
		return "" // Empty denotes a missing value; existing values include their type.
	}
	return fmt.Sprintf("%s (%s)", v.value.Data, v.value.Type)
}

func (v stored) equals(other stored) bool {
	return v.exists == other.exists && (!v.exists || (v.value.Type == other.value.Type && bytes.Equal(v.value.Data, other.value.Data)))
}

func (v stored) hotkeys() (string, error) {
	if !v.exists {
		return "", nil
	}
	if v.value.Type != "String" && v.value.Type != "ExpandString" {
		return "", fmt.Errorf("DisabledHotkeys is %s, not a string", v.value.Type)
	}
	var text string
	err := json.Unmarshal(v.value.Data, &text)
	return text, err
}

func (e *Engine) Overview() (model.Overview, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.overview()
}

func (e *Engine) overview() (model.Overview, error) {
	live, liveErr := e.read(hotkeysAddress)
	hotkeys, hotkeyErr := live.hotkeys()
	// History is fetched independently; a damaged history directory must not hide registry status.
	snapshots, _ := e.snaps.List()
	state, _ := e.journal.GetState()
	result := model.Overview{Mods: make([]model.ModView, 0, len(e.mods)), IsAdmin: platform.IsAdmin(), SnapshotCount: len(snapshots), DataDir: e.dataDir}
	if live.exists {
		result.DisabledHotkeys = live.text()
	}
	type reading struct {
		value stored
		err   error
	}
	cache := map[string]reading{hotkeysAddress.key(): {live, liveErr}}
	for _, m := range e.mods {
		label, title, ok := strings.Cut(m.Name, " · ")
		if !ok {
			title = m.Name
		}
		view := model.ModView{ID: m.ID, KeyLabel: label, Title: title, RawName: m.Name, Desc: m.Desc, Risk: m.Risk, Restart: m.Restart, Docs: m.Docs, Status: "disabled", Ops: make([]model.OpLive, 0, len(m.Ops))}
		if event, ok := state[strings.ToLower(m.ID)]; ok {
			view.LastTouch = &event
		}
		count, unknown := 0, false
		for _, op := range m.Ops {
			a := addressOf(op)
			read, ok := cache[a.key()]
			if !ok {
				read.value, read.err = e.read(a)
				cache[a.key()] = read
			}
			row := model.OpLive{Kind: op.Kind, Detail: a.String(), Live: read.value.text()}
			if op.Kind == "hotkeyChar" {
				row.Detail = fmt.Sprintf("DisabledHotkeys ~= %q", op.Char)
				if read.err == nil {
					read.err = hotkeyErr
				}
				row.Hit = read.err == nil && hasHotkey(hotkeys, op.Char[0])
			} else {
				row.Hit = read.err == nil && read.value.equals(stored{model.Value{Type: op.Type, Data: op.Data}, true})
			}
			if read.err != nil {
				row.Error = fmt.Sprintf("%s: %v", a, read.err)
				unknown = true
			}
			if row.Hit {
				count++
			}
			view.Ops = append(view.Ops, row)
		}
		if unknown {
			view.Status = "unknown"
		} else if count == len(view.Ops) {
			view.Status = "enabled"
		} else if count > 0 {
			view.Status = "partial"
		}
		result.Mods = append(result.Mods, view)
	}
	return result, nil
}

func (e *Engine) ListSnapshots() ([]model.SnapshotSummary, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.snaps.List()
}

func (e *Engine) ListJournal(limit int) ([]model.JournalEntry, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.journal.List(limit)
}

func (e *Engine) ReportData() (model.Overview, []model.JournalEntry, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	view, err := e.overview()
	if err != nil {
		return view, nil, err
	}
	entries, err := e.journal.List(20)
	return view, entries, err
}

type target struct {
	address                 address
	kind                    string
	policy                  stored
	enable                  bool
	before, after           stored
	beforeOwner, afterOwner *model.ValueOwner
	beforeWriteID           string
	afterWriteID            *string
	chars                   map[rune]bool
	mods                    []model.Mod
	modIDs                  []string
}

func newResult() model.ActionResult {
	return model.ActionResult{Restarted: "none", Errors: []model.Notice{}, Logs: []model.Notice{}}
}

func notice(code string, args ...string) model.Notice {
	return model.Notice{Code: code, Args: args}
}

func recordError(r *model.ActionResult, code string, a address, err error, args ...string) {
	if reg.NeedsAdmin(a.path, err) {
		code, args = "registry_access_denied", nil
		r.NeedAdmin = true
	}
	if a.path != "" {
		args = append([]string{a.String()}, args...)
	}
	n := notice(code, args...)
	if err != nil {
		n.Detail = err.Error()
	}
	r.Errors = append(r.Errors, n)
}

func (e *Engine) plan(req model.ApplyRequest) ([]*target, []string, []string, error) {
	byAddress := make(map[string]*target)
	ordered := []*target{}
	seen := map[string]bool{}
	resolve := func(ids []string, enable bool) ([]string, error) {
		resolved := []string{}
		for _, id := range ids {
			m, ok := e.byID[strings.ToLower(id)]
			if !ok {
				return nil, fmt.Errorf("unknown mod %q", id)
			}
			k := strings.ToLower(m.ID)
			if previous, exists := seen[k]; exists {
				if previous != enable {
					return nil, fmt.Errorf("mod %q requested both enabled and disabled", m.ID)
				}
				continue
			}
			seen[k] = enable
			resolved = append(resolved, m.ID)
			for _, op := range m.Ops {
				a := addressOf(op)
				t := byAddress[a.key()]
				desired := stored{model.Value{Type: op.Type, Data: op.Data}, true}
				if t == nil {
					t = &target{address: a, kind: op.Kind, policy: desired, enable: enable}
					if op.Kind == "hotkeyChar" {
						t.chars = map[rune]bool{}
					}
					byAddress[a.key()] = t
					ordered = append(ordered, t)
				}
				if t.kind != op.Kind || (op.Kind == "value" && (t.enable != enable || !t.policy.equals(desired))) {
					return nil, fmt.Errorf("conflicting changes for %s", a)
				}
				if op.Kind == "hotkeyChar" {
					ch := rune(op.Char[0])
					if previous, exists := t.chars[ch]; exists && previous != enable {
						return nil, fmt.Errorf("conflicting changes for DisabledHotkeys letter %c", ch)
					}
					t.chars[ch] = enable
				}
				if !slices.Contains(t.modIDs, m.ID) {
					t.mods = append(t.mods, m)
					t.modIDs = append(t.modIDs, m.ID)
				}
			}
		}
		return resolved, nil
	}
	on, err := resolve(req.EnableIDs, true)
	if err != nil {
		return nil, nil, nil, err
	}
	off, err := resolve(req.DisableIDs, false)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(ordered) == 0 {
		return nil, nil, nil, fmt.Errorf("no mods selected")
	}
	return ordered, on, off, nil
}

func hasHotkey(current string, ch byte) bool {
	return strings.IndexByte(current, ch) >= 0 || strings.IndexByte(current, ch+('a'-'A')) >= 0
}

func changedHotkeys(current string, changes map[rune]bool) string {
	var next strings.Builder
	for _, ch := range current {
		key := ch
		if key >= 'a' && key <= 'z' {
			key -= 'a' - 'A'
		}
		if enable, selected := changes[key]; !selected || enable {
			next.WriteRune(ch)
		}
	}
	for ch := byte('A'); ch <= 'Z'; ch++ {
		if changes[rune(ch)] && !hasHotkey(current, ch) {
			next.WriteByte(ch)
		}
	}
	return next.String()
}

func (e *Engine) finish(r *model.ActionResult, mods []model.Mod, restart, fallbackExplorer bool) {
	explorer, logon := fallbackExplorer, false
	for _, m := range mods {
		explorer = explorer || m.Restart == "explorer"
		logon = logon || m.Restart == "logon"
	}
	if logon {
		r.Restarted = "logon_required"
		r.Logs = append(r.Logs, notice("logon_required"))
	}
	if explorer && restart {
		// Wails invokes bindings off the GUI thread; the platform operation is bounded.
		if err := e.restartExplorer(); err != nil {
			recordError(r, "explorer_restart_failed", address{}, err)
			return
		}
		if !logon {
			r.Restarted = "explorer"
		}
		r.Logs = append(r.Logs, notice("explorer_restarted"))
	} else if explorer {
		r.Logs = append(r.Logs, notice("explorer_restart_required"))
	}
}

func (e *Engine) log(r *model.ActionResult, action, id string, mods, reverted []string) {
	host, _ := os.Hostname()
	restart := r.Restarted
	if restart == "logon_required" {
		restart = "logon"
	}
	// Old versions only display errors. Preserve diagnostics without storing translated prose.
	legacy := make([]string, 0, len(r.Errors))
	for _, issue := range r.Errors {
		parts := append([]string{issue.Code}, issue.Args...)
		if issue.Detail != "" {
			parts = append(parts, issue.Detail)
		}
		legacy = append(legacy, strings.Join(parts, ": "))
	}
	err := e.journal.Append(model.JournalEntry{TS: time.Now().Format(time.RFC3339Nano), Action: action, Snapshot: id, Mods: mods, Reverted: reverted, Restart: restart, Errors: legacy, Issues: r.Errors, Host: host, User: os.Getenv("USERNAME")})
	if err != nil {
		recordError(r, "journal_write_failed", address{}, err)
	}
	r.Success = len(r.Errors) == 0
}
