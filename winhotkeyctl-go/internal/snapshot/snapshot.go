// Package snapshot persists registry backups and restores their recorded values.
package snapshot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"winhotkeyctl/internal/model"
	"winhotkeyctl/internal/reg"
)

const idLayout = "20060102-150405"

var (
	saveMu    sync.Mutex
	idPattern = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}(-[1-9][0-9]*)?$`)
)

type Store struct {
	Dir     string
	Profile string
}

func (s Store) Save(snap model.Snapshot) (model.Snapshot, error) {
	saveMu.Lock()
	defer saveMu.Unlock()
	now := time.Now().UTC()
	if snap.CreatedAt == "" {
		snap.CreatedAt = now.Format(time.RFC3339Nano)
	}
	if snap.Machine == "" {
		snap.Machine, _ = os.Hostname()
	}
	if snap.User == "" {
		snap.User = os.Getenv("USERNAME")
		if snap.User == "" {
			snap.User = os.Getenv("USER")
		}
	}
	if snap.OS == "" {
		snap.OS = runtime.GOOS
	}
	if snap.Profile == "" {
		snap.Profile = s.Profile
	}
	if snap.Mods == nil {
		snap.Mods = []string{}
	}
	if snap.Values == nil {
		snap.Values = []model.SnapshotValue{}
	}
	if err := os.MkdirAll(s.Dir, 0700); err != nil {
		return model.Snapshot{}, err
	}
	base := now.Format(idLayout)
	for seq := 0; ; seq++ {
		snap.SnapshotID = base
		if seq > 0 {
			snap.SnapshotID += "-" + strconv.Itoa(seq)
		}
		dest := filepath.Join(s.Dir, snap.SnapshotID+".json")
		if _, err := os.Lstat(dest); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return model.Snapshot{}, err
		}
		if err := writeFile(dest, snap); err != nil {
			return model.Snapshot{}, err
		}
		return snap, nil
	}
}

// Update atomically replaces a saved write-ahead record with its latest outcome.
func (s Store) Update(snap model.Snapshot) error {
	if !idPattern.MatchString(snap.SnapshotID) {
		return fmt.Errorf("invalid snapshot ID %q", snap.SnapshotID)
	}
	saveMu.Lock()
	defer saveMu.Unlock()
	return writeFile(filepath.Join(s.Dir, snap.SnapshotID+".json"), snap)
}

func writeFile(dest string, snap model.Snapshot) error {
	f, err := os.CreateTemp(filepath.Dir(dest), ".snapshot-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	err = enc.Encode(snap)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), dest)
}

func (s Store) Load(id string) (model.Snapshot, error) {
	if !idPattern.MatchString(id) {
		return model.Snapshot{}, fmt.Errorf("invalid snapshot ID %q", id)
	}
	path := filepath.Join(s.Dir, id+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return model.Snapshot{}, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	var parsed struct {
		model.Snapshot
		Values []struct {
			model.SnapshotValue
			Existed *bool `json:"existed"`
		} `json:"values"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return model.Snapshot{}, fmt.Errorf("snapshot %s: %w", id, err)
	}
	if parsed.SnapshotID != id || parsed.Values == nil {
		return model.Snapshot{}, fmt.Errorf("snapshot %s: mismatched ID or missing values", id)
	}
	snap := parsed.Snapshot
	snap.Values = make([]model.SnapshotValue, len(parsed.Values))
	for i, field := range parsed.Values {
		existed := false
		if field.Existed != nil {
			existed = *field.Existed
		} else if field.Kind == "hotkeyChar" && len(field.Data) > 0 {
			// The earliest PowerShell version omitted existed on DisabledHotkeys.
			existed = !bytes.Equal(bytes.TrimSpace(field.Data), []byte("null"))
		} else {
			return model.Snapshot{}, fmt.Errorf("snapshot %s: missing existed in row %d", id, i+1)
		}
		field.SnapshotValue.Existed = existed
		snap.Values[i] = field.SnapshotValue
	}
	return snap, nil
}

func (s Store) List() ([]model.SnapshotSummary, error) {
	out, _, err := s.Scan()
	return out, err
}

// Scan keeps readable snapshots visible without hiding damaged files from Doctor.
func (s Store) Scan() ([]model.SnapshotSummary, []error, error) {
	var issues []error
	out := []model.SnapshotSummary{}
	files, err := os.ReadDir(s.Dir)
	if os.IsNotExist(err) {
		return out, issues, nil
	}
	if err != nil {
		return nil, nil, err
	}
	for _, file := range files {
		id, ok := strings.CutSuffix(file.Name(), ".json")
		if file.IsDir() || !ok || !idPattern.MatchString(id) {
			continue
		}
		snap, err := s.Load(id)
		if err != nil {
			issues = append(issues, err)
			continue
		}
		status := restoreStatus(snap)
		if s.Profile != "" && snap.Profile != "" && snap.Profile != s.Profile {
			status = "foreign"
		}
		out = append(out, model.SnapshotSummary{SnapshotID: id, Tag: snap.Tag, CreatedAt: snap.CreatedAt, Mods: snap.Mods, RestoreStatus: status})
	}
	timestamp := func(s model.SnapshotSummary) time.Time {
		if t, err := time.Parse(time.RFC3339Nano, s.CreatedAt); err == nil {
			return t
		}
		t, _ := time.Parse(idLayout, s.SnapshotID[:len(idLayout)])
		return t
	}
	seq := func(id string) int {
		if len(id) == len(idLayout) {
			return 0
		}
		n, _ := strconv.Atoi(id[len(idLayout)+1:])
		return n
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := timestamp(out[i]), timestamp(out[j])
		if !a.Equal(b) {
			return a.After(b)
		}
		return seq(out[i].SnapshotID) > seq(out[j].SnapshotID)
	})
	return out, issues, nil
}

func restoreStatus(s model.Snapshot) string {
	written, pending := false, false
	for _, row := range s.Values {
		switch row.WriteStatus {
		case model.WriteFailed:
		case model.WritePending:
			pending = true
		case model.WriteDone:
			if row.After == nil {
				return "incomplete"
			}
			written = true
		case "":
			return "legacy"
		default:
			return "incomplete"
		}
	}
	switch {
	case written && pending:
		return "partial"
	case written:
		return "ready"
	case pending:
		return "incomplete"
	default:
		return "empty"
	}
}

type RestoreError struct {
	Path string
	Name string
	Err  error
}

func (e *RestoreError) Error() string {
	return fmt.Sprintf("restore %s [%s]: %v", e.Path, e.Name, e.Err)
}
func (e *RestoreError) Unwrap() error { return e.Err }

// Restore validates every row before attempting any mutations. Store errors
// are collected while restoration continues for the remaining values.
func Restore(store reg.RegistryStore, snap model.Snapshot) []error {
	rows := make([]model.SnapshotValue, len(snap.Values))
	var errs []error
	for i, row := range snap.Values {
		path, err := reg.CanonicalPath(row.Path)
		if err == nil && strings.ContainsRune(row.Name, 0) {
			err = fmt.Errorf("invalid value name")
		}
		if err == nil && row.Existed {
			row.Data, err = model.NormalizeData(row.Type, row.Data)
		}
		if err != nil {
			errs = append(errs, &RestoreError{Path: row.Path, Name: row.Name, Err: err})
			continue
		}
		row.Path = path
		rows[i] = row
	}
	if len(errs) != 0 {
		return errs
	}
	for _, row := range rows {
		var err error
		if row.Existed {
			err = store.SetValue(row.Path, row.Name, model.Value{Type: row.Type, Data: row.Data})
		} else {
			err = store.DeleteValue(row.Path, row.Name)
		}
		if err != nil {
			errs = append(errs, &RestoreError{Path: row.Path, Name: row.Name, Err: err})
		}
	}
	return errs
}
