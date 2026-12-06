package engine

import (
	"bytes"
	"encoding/json"
	"errors"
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
		snaps:           snapshot.Store{Dir: filepath.Join(dataDir, "snapshots")},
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

func (a address) key() string    { return strings.ToLower(a.path + "\x00" + a.name) }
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
		return v.text()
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
	live, err := e.read(hotkeysAddress)
	if err != nil {
		return model.Overview{}, fmt.Errorf("read %s: %w", hotkeysAddress, err)
	}
	hotkeys, _ := live.hotkeys() // A differently typed value is displayed but does not match letter mods.
	snapshots, err := e.snaps.List()
	if err != nil {
		return model.Overview{}, err
	}
	state, err := e.journal.GetState()
	if err != nil {
		return model.Overview{}, err
	}
	result := model.Overview{Mods: make([]model.ModView, 0, len(e.mods)), IsAdmin: platform.IsAdmin(), SnapshotCount: len(snapshots), DataDir: e.dataDir}
	if live.exists {
		result.DisabledHotkeys = live.text()
	}
	cache := map[string]stored{hotkeysAddress.key(): live}
	for _, m := range e.mods {
		label, title, ok := strings.Cut(m.Name, " · ")
		if !ok {
			title = m.Name
		}
		view := model.ModView{ID: m.ID, KeyLabel: label, Title: title, RawName: m.Name, Desc: m.Desc, Risk: m.Risk, Restart: m.Restart, Docs: m.Docs, Status: "disabled", Ops: make([]model.OpLive, 0, len(m.Ops))}
		if event, ok := state[strings.ToLower(m.ID)]; ok {
			view.LastTouch = &event
		}
		count := 0
		for _, op := range m.Ops {
			a := addressOf(op)
			v, ok := cache[a.key()]
			if !ok {
				v, err = e.read(a)
				if err != nil {
					return model.Overview{}, fmt.Errorf("read %s: %w", a, err)
				}
				cache[a.key()] = v
			}
			row := model.OpLive{Kind: op.Kind, Detail: a.String(), Live: v.text()}
			if op.Kind == "hotkeyChar" {
				row.Detail = fmt.Sprintf("DisabledHotkeys ~= %q", op.Char)
				row.Hit = strings.Contains(strings.ToUpper(hotkeys), op.Char)
			} else {
				row.Hit = v.equals(stored{model.Value{Type: op.Type, Data: op.Data}, true})
			}
			if row.Hit {
				count++
			}
			view.Ops = append(view.Ops, row)
		}
		if count == len(view.Ops) {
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
	address            address
	kind, fallbackType string
	before, after      stored
	chars              map[rune]bool
	mods               []model.Mod
}

func (t *target) snapshotValue() model.SnapshotValue {
	s := model.SnapshotValue{Kind: t.kind, Path: t.address.path, Name: t.address.name, Type: t.fallbackType, Existed: t.before.exists}
	if s.Existed {
		s.Type, s.Data = t.before.value.Type, t.before.value.Data
	}
	return s
}

func newResult() model.ActionResult {
	return model.ActionResult{Restarted: "none", Errors: []string{}, Logs: []string{}}
}

func recordError(r *model.ActionResult, a address, err error) {
	r.Errors = append(r.Errors, err.Error())
	r.NeedAdmin = r.NeedAdmin || reg.NeedsAdmin(a.path, err)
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
				desired := stored{model.Value{Type: op.Type, Data: op.Data}, enable}
				if t == nil {
					t = &target{address: a, kind: op.Kind, fallbackType: op.Type, after: desired}
					if op.Kind == "hotkeyChar" {
						t.chars, t.fallbackType = map[rune]bool{}, "ExpandString"
					}
					byAddress[a.key()] = t
					ordered = append(ordered, t)
				}
				if t.kind != op.Kind || (op.Kind == "value" && !t.after.equals(desired)) {
					return nil, fmt.Errorf("conflicting changes for %s", a)
				}
				if op.Kind == "hotkeyChar" {
					ch := rune(op.Char[0])
					if previous, exists := t.chars[ch]; exists && previous != enable {
						return nil, fmt.Errorf("conflicting changes for DisabledHotkeys letter %c", ch)
					}
					t.chars[ch] = enable
				}
				t.mods = append(t.mods, m)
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

func changedHotkeys(current string, changes map[rune]bool) string {
	set := map[rune]bool{}
	for _, ch := range strings.ToUpper(current) {
		set[ch] = true
	}
	for ch, enabled := range changes {
		set[ch] = enabled
	}
	chars := make([]rune, 0, len(set))
	for ch, enabled := range set {
		if enabled {
			chars = append(chars, ch)
		}
	}
	slices.Sort(chars)
	return string(chars)
}

func (e *Engine) Apply(req model.ApplyRequest) model.ActionResult {
	e.mu.Lock()
	defer e.mu.Unlock()
	r := newResult()
	targets, on, off, err := e.plan(req)
	if err != nil {
		recordError(&r, address{}, err)
		return r
	}
	changes := []*target{}
	backup := model.Snapshot{Tag: "apply:" + strings.Join(append(slices.Clone(on), off...), ","), Mods: append(slices.Clone(on), off...)}
	for _, t := range targets {
		t.before, err = e.read(t.address)
		if err != nil {
			recordError(&r, t.address, fmt.Errorf("read %s: %w", t.address, err))
			continue
		}
		if t.kind == "hotkeyChar" {
			current, err := t.before.hotkeys()
			if err != nil {
				recordError(&r, t.address, err)
				continue
			}
			next := changedHotkeys(current, t.chars)
			if next != "" {
				typ := t.fallbackType
				if t.before.exists {
					typ = t.before.value.Type
				}
				// changedHotkeys returns a string; marshaling it cannot fail.
				raw, _ := json.Marshal(next)
				t.after = stored{model.Value{Type: typ, Data: raw}, true}
			} else {
				t.after = stored{}
			}
		}
		if !t.before.equals(t.after) {
			changes = append(changes, t)
		}
		backup.Values = append(backup.Values, t.snapshotValue())
	}
	// A failed read prevents safe snapshot creation. Never write in that case.
	if len(r.Errors) > 0 {
		return r
	}
	if req.DryRun {
		for _, t := range changes {
			r.PreviewChanges = append(r.PreviewChanges, fmt.Sprintf("%s: %s → %s", t.address, t.before.formatted(), t.after.formatted()))
		}
		if len(changes) == 0 {
			r.Logs = append(r.Logs, "无实际改动")
		}
		r.Success = true
		return r
	}
	if len(changes) == 0 {
		r.Logs = append(r.Logs, "当前已处于目标状态，无实际改动")
		r.Success = true
		return r
	}
	backup, err = e.snaps.Save(backup)
	if err != nil {
		recordError(&r, address{}, err)
		return r
	}
	r.SnapshotID = backup.SnapshotID
	r.Logs = append(r.Logs, "已保存快照 "+backup.SnapshotID)
	var affected []model.Mod
	for _, t := range changes {
		if t.after.exists {
			err = e.store.SetValue(t.address.path, t.address.name, t.after.value)
		} else {
			err = e.store.DeleteValue(t.address.path, t.address.name)
		}
		if err != nil {
			recordError(&r, t.address, fmt.Errorf("write %s: %w", t.address, err))
			continue
		}
		r.Logs = append(r.Logs, fmt.Sprintf("%s → %s", t.address, t.after.formatted()))
		affected = append(affected, t.mods...)
	}
	e.finish(&r, affected, req.RestartExplorer, false)
	e.log(&r, "apply", backup.SnapshotID, on, off)
	return r
}

func (e *Engine) Undo(id string, restart bool) model.ActionResult {
	e.mu.Lock()
	defer e.mu.Unlock()
	r := newResult()
	if id == "" {
		list, err := e.snaps.List()
		if err != nil {
			recordError(&r, address{}, err)
			return r
		}
		if len(list) == 0 {
			recordError(&r, address{}, fmt.Errorf("no snapshots to restore"))
			return r
		}
		id = list[0].SnapshotID
	}
	saved, err := e.snaps.Load(id)
	if err != nil {
		recordError(&r, address{}, err)
		return r
	}
	if len(saved.Mods) == 0 {
		recordError(&r, address{}, fmt.Errorf("snapshot %s has no mod IDs", id))
		return r
	}
	backup := model.Snapshot{Tag: "before-undo:" + id, Mods: saved.Mods}
	for _, row := range saved.Values {
		path, err := reg.CanonicalPath(row.Path)
		if err != nil {
			recordError(&r, address{}, err)
			continue
		}
		a := address{path, row.Name}
		before, err := e.read(a)
		if err != nil {
			recordError(&r, a, fmt.Errorf("read %s: %w", a, err))
			continue
		}
		t := target{address: a, kind: row.Kind, fallbackType: row.Type, before: before}
		backup.Values = append(backup.Values, t.snapshotValue())
	}
	if len(r.Errors) > 0 {
		return r
	}
	backup, err = e.snaps.Save(backup)
	if err != nil {
		recordError(&r, address{}, err)
		return r
	}
	r.SnapshotID = id
	r.Logs = append(r.Logs, "回滚前快照："+backup.SnapshotID)
	for _, err := range snapshot.Restore(e.store, saved) {
		var scoped *snapshot.RestoreError
		if errors.As(err, &scoped) {
			recordError(&r, address{scoped.Path, scoped.Name}, err)
		} else {
			recordError(&r, address{}, err)
		}
	}
	if len(r.Errors) == 0 {
		affected := make([]model.Mod, 0, len(saved.Mods))
		allKnown := len(saved.Mods) > 0
		for _, modID := range saved.Mods {
			if m, exists := e.byID[strings.ToLower(modID)]; exists {
				affected = append(affected, m)
			} else {
				allKnown = false
			}
		}
		e.finish(&r, affected, restart, !allKnown)
	}
	e.log(&r, "undo", id, nil, saved.Mods)
	return r
}

func (e *Engine) finish(r *model.ActionResult, mods []model.Mod, restart, fallbackExplorer bool) {
	explorer, logon := fallbackExplorer, false
	for _, m := range mods {
		explorer = explorer || m.Restart == "explorer"
		logon = logon || m.Restart == "logon"
	}
	if logon {
		r.Restarted = "logon_required"
		r.Logs = append(r.Logs, "部分设置需注销后重新登录才会生效")
	}
	if explorer && restart {
		// Wails invokes bindings off the GUI thread; the platform operation is bounded.
		if err := e.restartExplorer(); err != nil {
			recordError(r, address{}, err)
			return
		}
		if !logon {
			r.Restarted = "explorer"
		}
		r.Logs = append(r.Logs, "已重启资源管理器")
	} else if explorer {
		r.Logs = append(r.Logs, "部分设置需重启资源管理器或重新登录才会生效")
	}
}

func (e *Engine) log(r *model.ActionResult, action, id string, mods, reverted []string) {
	host, _ := os.Hostname()
	restart := r.Restarted
	if restart == "logon_required" {
		restart = "logon"
	}
	err := e.journal.Append(model.JournalEntry{TS: time.Now().Format(time.RFC3339Nano), Action: action, Snapshot: id, Mods: mods, Reverted: reverted, Restart: restart, Errors: r.Errors, Host: host, User: os.Getenv("USERNAME")})
	if err != nil {
		recordError(r, address{}, err)
	}
	r.Success = len(r.Errors) == 0
}
