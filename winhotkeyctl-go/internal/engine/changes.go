package engine

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"winhotkeyctl/internal/model"
	"winhotkeyctl/internal/reg"
)

func (v stored) state() model.RegistryState {
	return model.RegistryState{Existed: v.exists, Type: v.value.Type, Data: v.value.Data}
}

func fromState(s model.RegistryState) (stored, error) {
	if !s.Existed {
		return stored{}, nil
	}
	raw, err := model.NormalizeData(s.Type, s.Data)
	return stored{model.Value{Type: s.Type, Data: raw}, true}, err
}

type writeOrigin struct {
	snapshotID string // most recent physical write
	stateID    string // mutation that originally produced the current state
	owner      *model.ValueOwner
}

// latestWrites follows only the latest recorded mutation of each address.
// Failed rows leave the previous record in place; pending and legacy rows
// prevent older records from being mistaken for the latest write.
func (e *Engine) latestWrites(targets []*target) (map[string]writeOrigin, error) {
	remaining := map[string]stored{}
	origins := map[string]writeOrigin{}
	for _, t := range targets {
		remaining[t.address.key()] = t.before
	}
	history, issues, err := e.snaps.Scan()
	if err != nil {
		return nil, err
	}
	if len(issues) > 0 {
		return nil, fmt.Errorf("无法核验设置原值：%w", issues[0])
	}
	for _, summary := range history {
		if summary.RestoreStatus == "foreign" {
			continue
		}
		saved, err := e.snaps.Load(summary.SnapshotID)
		if err != nil {
			return nil, err
		}
		for _, row := range saved.Values {
			path, err := reg.CanonicalPath(row.Path)
			if err != nil || row.WriteStatus == model.WriteFailed {
				continue
			}
			key := (address{path, row.Name}).key()
			current, wanted := remaining[key]
			if !wanted {
				continue
			}
			delete(remaining, key)
			if row.WriteStatus != model.WriteDone || row.After == nil || saved.Profile == "" {
				continue
			}
			after, err := fromState(*row.After)
			if err == nil && current.equals(after) {
				stateID := saved.SnapshotID
				if row.AfterWriteID != nil {
					stateID = *row.AfterWriteID
				}
				origins[key] = writeOrigin{saved.SnapshotID, stateID, row.AfterOwner}
			}
		}
		if len(remaining) == 0 {
			break
		}
	}
	return origins, nil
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
	for _, t := range targets {
		t.before, err = e.read(t.address)
		if err != nil {
			recordError(&r, t.address, fmt.Errorf("read %s: %w", t.address, err))
		}
	}
	if len(r.Errors) > 0 {
		return r
	}
	origins, err := e.latestWrites(targets)
	if err != nil {
		recordError(&r, address{}, err)
		return r
	}
	var changes []*target
	for _, t := range targets {
		t.after = t.before
		origin := origins[t.address.key()]
		t.beforeOwner, t.beforeWriteID = origin.owner, origin.stateID
		switch {
		case t.kind == "hotkeyChar":
			current, err := t.before.hotkeys()
			if err != nil {
				recordError(&r, t.address, err)
				continue
			}
			if next := changedHotkeys(current, t.chars); next != current {
				t.after = stored{}
				if next != "" {
					typ := "ExpandString"
					if t.before.exists {
						typ = t.before.value.Type
					}
					raw, _ := json.Marshal(next)
					t.after = stored{model.Value{Type: typ, Data: raw}, true}
				}
				filterChangedLetters(t, current)
			}
		case t.enable:
			t.after = t.policy
			original := t.before.state()
			if t.beforeOwner != nil {
				original = t.beforeOwner.Original
			}
			t.afterOwner = &model.ValueOwner{ModIDs: t.modIDs, Original: original}
		case t.before.equals(t.policy):
			if !ownsValue(t.beforeOwner, off) {
				r.Logs = append(r.Logs, fmt.Sprintf("%s：没有可核验的原值，保留当前设置", t.address))
				continue
			}
			t.after, err = fromState(t.beforeOwner.Original)
			if err != nil {
				recordError(&r, t.address, fmt.Errorf("%s: invalid original value: %w", t.address, err))
			}
		}
		if !t.before.equals(t.after) {
			changes = append(changes, t)
		}
	}
	if len(r.Errors) > 0 {
		return r
	}
	if len(changes) == 0 {
		r.Logs = append(r.Logs, "无实际改动")
		r.Success = true
		return r
	}
	if req.DryRun {
		for _, t := range changes {
			r.PreviewChanges = append(r.PreviewChanges, fmt.Sprintf("%s: %s → %s", t.address, t.before.formatted(), t.after.formatted()))
		}
		r.Success = true
		return r
	}
	id, written := e.writeChanges(&r, "apply:"+strings.Join(append(slices.Clone(on), off...), ","), changes)
	if id != "" {
		r.SnapshotID = id
		affected := e.finishChanges(&r, written, req.RestartExplorer)
		e.log(&r, "apply", id, matchingIDs(on, affected), matchingIDs(off, affected))
	}
	return r
}

func ownsValue(owner *model.ValueOwner, disabled []string) bool {
	if owner == nil || len(owner.ModIDs) == 0 {
		return false
	}
	for _, id := range owner.ModIDs {
		if !slices.Contains(disabled, id) {
			return false
		}
	}
	return true
}

func filterChangedLetters(t *target, current string) {
	t.modIDs = nil
	for _, m := range t.mods {
		for _, op := range m.Ops {
			if op.Kind == "hotkeyChar" && hasHotkey(current, op.Char[0]) != t.chars[rune(op.Char[0])] {
				t.modIDs = append(t.modIDs, m.ID)
				break
			}
		}
	}
}

func matchingIDs(ids []string, affected map[string]bool) []string {
	matched := []string{}
	for _, id := range ids {
		if affected[id] {
			matched = append(matched, id)
		}
	}
	return matched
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
		for _, s := range list {
			if s.RestoreStatus == "ready" || s.RestoreStatus == "partial" {
				id = s.SnapshotID
				break
			}
		}
		if id == "" {
			recordError(&r, address{}, fmt.Errorf("no confirmed snapshots to restore"))
			return r
		}
	}
	saved, err := e.snaps.Load(id)
	if err != nil {
		recordError(&r, address{}, err)
		return r
	}
	if saved.Profile == "" || saved.Profile != e.snaps.Profile {
		recordError(&r, address{}, fmt.Errorf("快照 %s 不属于可核验的当前 Windows 用户，不能安全回滚", id))
		return r
	}
	var changes []*target
	seen := map[string]bool{}
	for _, row := range saved.Values {
		switch row.WriteStatus {
		case model.WriteFailed:
			continue
		case model.WritePending:
			r.Logs = append(r.Logs, fmt.Sprintf("跳过未确认写入：%s", address{row.Path, row.Name}))
			continue
		case model.WriteDone:
			if row.After != nil {
				break
			}
			fallthrough
		default:
			recordError(&r, address{}, fmt.Errorf("快照 %s 没有可核验的写入记录，不能安全回滚", id))
			return r
		}
		path, err := reg.CanonicalPath(row.Path)
		a := address{path, row.Name}
		if err != nil || strings.ContainsRune(row.Name, 0) || seen[a.key()] || (row.Kind != "value" && row.Kind != "hotkeyChar") {
			recordError(&r, a, fmt.Errorf("快照 %s 含无效或重复的注册表地址：%s", id, a))
			return r
		}
		seen[a.key()] = true
		current, err := e.read(a)
		if err != nil {
			recordError(&r, a, fmt.Errorf("read %s: %w", a, err))
			continue
		}
		restore, oldErr := fromState(model.RegistryState{Existed: row.Existed, Type: row.Type, Data: row.Data})
		expected, newErr := fromState(*row.After)
		if oldErr != nil || newErr != nil {
			recordError(&r, a, fmt.Errorf("快照 %s 中的值无效：%s", id, a))
			continue
		}
		if current.equals(restore) {
			continue
		}
		if !current.equals(expected) {
			recordError(&r, a, fmt.Errorf("%s：现在的值为 %s，快照写入时为 %s；已保留当前设置", a, current.formatted(), expected.formatted()))
			continue
		}
		changes = append(changes, &target{address: a, kind: row.Kind, before: current, after: restore, afterOwner: row.BeforeOwner, afterWriteID: &row.BeforeWriteID, modIDs: row.ModIDs})
	}
	if len(r.Errors) > 0 {
		return r
	}
	if len(changes) == 0 {
		r.Success = true
		r.Logs = append(r.Logs, "无实际改动")
		return r
	}
	origins, err := e.latestWrites(changes)
	if err != nil {
		recordError(&r, address{}, err)
		return r
	}
	for _, t := range changes {
		origin := origins[t.address.key()]
		if origin.snapshotID != id && origin.stateID != id {
			recordError(&r, t.address, fmt.Errorf("%s：快照已不是当前写入记录，保留较新的设置", t.address))
			continue
		}
		t.beforeOwner, t.beforeWriteID = origin.owner, origin.stateID
	}
	if len(r.Errors) > 0 {
		return r
	}
	backup, written := e.writeChanges(&r, "before-undo:"+id, changes)
	if backup != "" {
		r.SnapshotID = backup
		affected := e.finishChanges(&r, written, restart)
		e.log(&r, "undo", id, nil, matchingIDs(saved.Mods, affected))
	}
	return r
}

// writeChanges persists before-images before writing. Pending or failed rows
// are never treated as successful writes; after-images guard future restores.
func (e *Engine) writeChanges(r *model.ActionResult, tag string, changes []*target) (string, []*target) {
	if e.snaps.Profile == "" {
		recordError(r, address{}, fmt.Errorf("无法识别当前 Windows 用户，已取消写入"))
		return "", nil
	}
	backup := model.Snapshot{Tag: tag}
	for _, t := range changes {
		for _, id := range t.modIDs {
			if !slices.Contains(backup.Mods, id) {
				backup.Mods = append(backup.Mods, id)
			}
		}
		after := t.after.state()
		backup.Values = append(backup.Values, model.SnapshotValue{
			Kind: t.kind, Path: t.address.path, Name: t.address.name,
			Type: t.before.value.Type, Data: t.before.value.Data, Existed: t.before.exists,
			After: &after, WriteStatus: model.WritePending, ModIDs: t.modIDs,
			BeforeOwner: t.beforeOwner, AfterOwner: t.afterOwner,
			BeforeWriteID: t.beforeWriteID, AfterWriteID: t.afterWriteID,
		})
	}
	backup, err := e.snaps.Save(backup)
	if err != nil {
		recordError(r, address{}, err)
		return "", nil
	}
	r.Logs = append(r.Logs, "已保存快照 "+backup.SnapshotID)
	var written []*target
	for i, t := range changes {
		a := t.address
		live, err := e.read(a)
		if err == nil {
			switch {
			case !live.equals(t.before):
				err = fmt.Errorf("值在写入前已改变，保留当前设置")
			case t.after.exists:
				err = e.store.SetValue(a.path, a.name, t.after.value)
			default:
				err = e.store.DeleteValue(a.path, a.name)
			}
		}
		if err != nil {
			recordError(r, a, fmt.Errorf("write %s: %w", a, err))
			backup.Values[i].WriteStatus = model.WriteFailed
		} else {
			backup.Values[i].WriteStatus = model.WriteDone
			written = append(written, t)
			r.Logs = append(r.Logs, fmt.Sprintf("%s → %s", a, t.after.formatted()))
		}
		if err := e.snaps.Update(backup); err != nil {
			recordError(r, address{}, fmt.Errorf("无法记录快照 %s 的写入结果，已停止后续变更：%w", backup.SnapshotID, err))
			break
		}
	}
	return backup.SnapshotID, written
}

func (e *Engine) finishChanges(r *model.ActionResult, written []*target, restart bool) map[string]bool {
	affected := map[string]bool{}
	var mods []model.Mod
	fallback := false
	for _, t := range written {
		for _, id := range t.modIDs {
			if affected[id] {
				continue
			}
			affected[id] = true
			if m, ok := e.byID[strings.ToLower(id)]; ok {
				mods = append(mods, m)
			} else {
				fallback = true
			}
		}
	}
	e.finish(r, mods, restart, fallback)
	return affected
}
