package engine

import (
	"encoding/json"
	"errors"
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

var errValueChanged = errors.New("registry value changed before writing")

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
		return nil, issues[0]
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
		recordError(&r, "invalid_request", address{}, err)
		return r
	}
	for _, t := range targets {
		t.before, err = e.read(t.address)
		if err != nil {
			recordError(&r, "registry_read_failed", t.address, err)
		}
	}
	if len(r.Errors) > 0 {
		return r
	}
	origins, err := e.latestWrites(targets)
	if err != nil {
		recordError(&r, "history_check_failed", address{}, err)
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
				recordError(&r, "invalid_registry_value", t.address, err)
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
				r.Logs = append(r.Logs, notice("original_value_unverified", t.address.String()))
				continue
			}
			t.after, err = fromState(t.beforeOwner.Original)
			if err != nil {
				recordError(&r, "invalid_original_value", t.address, err)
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
		r.Logs = append(r.Logs, notice("no_changes"))
		r.Success = true
		return r
	}
	if req.DryRun {
		for _, t := range changes {
			r.PreviewChanges = append(r.PreviewChanges, notice("value_diff", t.address.String(), t.before.formatted(), t.after.formatted()))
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
			recordError(&r, "snapshot_list_failed", address{}, err)
			return r
		}
		for _, s := range list {
			if s.RestoreStatus == "ready" || s.RestoreStatus == "partial" {
				id = s.SnapshotID
				break
			}
		}
		if id == "" {
			recordError(&r, "no_confirmed_snapshots", address{}, nil)
			return r
		}
	}
	saved, err := e.snaps.Load(id)
	if err != nil {
		recordError(&r, "snapshot_load_failed", address{}, err, id)
		return r
	}
	if saved.Profile == "" || saved.Profile != e.snaps.Profile {
		recordError(&r, "snapshot_profile_mismatch", address{}, nil, id)
		return r
	}
	var changes []*target
	seen := map[string]bool{}
	for _, row := range saved.Values {
		switch row.WriteStatus {
		case model.WriteFailed:
			continue
		case model.WritePending:
			r.Logs = append(r.Logs, notice("pending_write_skipped", (address{row.Path, row.Name}).String()))
			continue
		case model.WriteDone:
			if row.After != nil {
				break
			}
			fallthrough
		default:
			recordError(&r, "snapshot_unverified", address{}, nil, id)
			return r
		}
		path, err := reg.CanonicalPath(row.Path)
		a := address{path, row.Name}
		if err != nil || strings.ContainsRune(row.Name, 0) || seen[a.key()] || (row.Kind != "value" && row.Kind != "hotkeyChar") {
			recordError(&r, "snapshot_invalid_address", address{}, err, id, (address{row.Path, row.Name}).String())
			return r
		}
		seen[a.key()] = true
		current, err := e.read(a)
		if err != nil {
			recordError(&r, "registry_read_failed", a, err)
			continue
		}
		restore, oldErr := fromState(model.RegistryState{Existed: row.Existed, Type: row.Type, Data: row.Data})
		expected, newErr := fromState(*row.After)
		if oldErr != nil || newErr != nil {
			recordError(&r, "snapshot_invalid_value", a, errors.Join(oldErr, newErr), id)
			continue
		}
		if current.equals(restore) {
			continue
		}
		if !current.equals(expected) {
			recordError(&r, "rollback_conflict", a, nil, current.formatted(), expected.formatted())
			continue
		}
		changes = append(changes, &target{address: a, kind: row.Kind, before: current, after: restore, afterOwner: row.BeforeOwner, afterWriteID: &row.BeforeWriteID, modIDs: row.ModIDs})
	}
	if len(r.Errors) > 0 {
		return r
	}
	if len(changes) == 0 {
		r.Success = true
		r.Logs = append(r.Logs, notice("no_changes"))
		return r
	}
	origins, err := e.latestWrites(changes)
	if err != nil {
		recordError(&r, "history_check_failed", address{}, err)
		return r
	}
	for _, t := range changes {
		origin := origins[t.address.key()]
		if origin.snapshotID != id && origin.stateID != id {
			recordError(&r, "rollback_newer_write", t.address, nil)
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
		recordError(r, "profile_unavailable", address{}, nil)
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
		recordError(r, "snapshot_save_failed", address{}, err)
		return "", nil
	}
	r.Logs = append(r.Logs, notice("snapshot_saved", backup.SnapshotID))
	var written []*target
	for i, t := range changes {
		a := t.address
		live, err := e.read(a)
		if err == nil {
			switch {
			case !live.equals(t.before):
				err = errValueChanged
			case t.after.exists:
				err = e.store.SetValue(a.path, a.name, t.after.value)
			default:
				err = e.store.DeleteValue(a.path, a.name)
			}
		}
		if err != nil {
			if errors.Is(err, errValueChanged) {
				recordError(r, "value_changed_before_write", a, nil)
			} else {
				recordError(r, "registry_write_failed", a, err)
			}
			backup.Values[i].WriteStatus = model.WriteFailed
		} else {
			backup.Values[i].WriteStatus = model.WriteDone
			written = append(written, t)
			r.Logs = append(r.Logs, notice("value_written", a.String(), t.after.formatted()))
		}
		if err := e.snaps.Update(backup); err != nil {
			recordError(r, "snapshot_update_failed", address{}, err, backup.SnapshotID)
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
