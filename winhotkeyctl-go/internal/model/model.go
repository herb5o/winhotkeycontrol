package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type Mod struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Desc    string   `json:"desc"`
	Risk    string   `json:"risk"`
	Restart string   `json:"restart"`
	Docs    []string `json:"docs"`
	Ops     []Op     `json:"ops"`
}

type Op struct {
	Kind string          `json:"kind"`
	Char string          `json:"char,omitempty"`
	Path string          `json:"path,omitempty"`
	Name string          `json:"name,omitempty"`
	Type string          `json:"type,omitempty"`
	Data json.RawMessage `json:"data,omitempty"`
}

type Value struct {
	Type string
	Data json.RawMessage
}

// NormalizeData validates a value and produces deterministic JSON without float conversion.
// Signed DWORD/QWORD representations are accepted for PowerShell snapshots.
func NormalizeData(typ string, raw json.RawMessage) (json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, fmt.Errorf("%s requires non-null data", typ)
	}
	switch typ {
	case "DWord", "QWord":
		bits := 32
		if typ == "QWord" {
			bits = 64
		}
		text := string(raw)
		if text[0] == '-' {
			n, err := strconv.ParseInt(text, 10, bits)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", typ, err)
			}
			if bits == 32 {
				return json.RawMessage(strconv.FormatUint(uint64(uint32(n)), 10)), nil
			}
			return json.RawMessage(strconv.FormatUint(uint64(n), 10)), nil
		}
		n, err := strconv.ParseUint(text, 10, bits)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", typ, err)
		}
		return json.RawMessage(strconv.FormatUint(n, 10)), nil
	case "String", "ExpandString":
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return nil, fmt.Errorf("%s: %w", typ, err)
		}
		if strings.ContainsRune(text, 0) {
			return nil, fmt.Errorf("%s cannot contain NUL", typ)
		}
		return json.Marshal(text)
	case "Binary":
		var value []byte
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, fmt.Errorf("Binary: %w", err)
		}
		return json.Marshal(value)
	case "MultiString":
		var value []string
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, fmt.Errorf("MultiString: %w", err)
		}
		for _, text := range value {
			if strings.ContainsRune(text, 0) {
				return nil, fmt.Errorf("MultiString cannot contain NUL")
			}
		}
		return json.Marshal(value)
	default:
		return nil, fmt.Errorf("unsupported registry type %q", typ)
	}
}

type Snapshot struct {
	SnapshotID string          `json:"snapshotId"`
	Tag        string          `json:"tag"`
	CreatedAt  string          `json:"createdAt"`
	Machine    string          `json:"machine"`
	User       string          `json:"user"`
	OS         string          `json:"os"`
	Profile    string          `json:"profile,omitempty"`
	Mods       []string        `json:"mods"`
	Values     []SnapshotValue `json:"values"`
}

type SnapshotValue struct {
	Kind          string          `json:"kind"`
	Path          string          `json:"path"`
	Name          string          `json:"name"`
	Type          string          `json:"type"`
	Data          json.RawMessage `json:"data"`
	Existed       bool            `json:"existed"`
	After         *RegistryState  `json:"after,omitempty"`
	WriteStatus   string          `json:"writeStatus,omitempty"`
	BeforeOwner   *ValueOwner     `json:"beforeOwner,omitempty"`
	AfterOwner    *ValueOwner     `json:"afterOwner,omitempty"`
	BeforeWriteID string          `json:"beforeWriteId,omitempty"`
	// An explicit ID (possibly empty) means a rollback restored an earlier state.
	// Nil means this write creates a new state identified by the snapshot ID.
	AfterWriteID *string  `json:"afterWriteId,omitempty"`
	ModIDs       []string `json:"modIds,omitempty"`
}

type RegistryState struct {
	Existed bool            `json:"existed"`
	Type    string          `json:"type,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ValueOwner records the original value for a confirmed policy write.
type ValueOwner struct {
	ModIDs   []string      `json:"modIds"`
	Original RegistryState `json:"original"`
}

type JournalEntry struct {
	TS       string   `json:"ts"`
	Action   string   `json:"action"`
	Snapshot string   `json:"snapshot"`
	Mods     []string `json:"mods"`
	Reverted []string `json:"reverted"`
	Restart  string   `json:"restart"`
	Errors   []string `json:"errors"`
	Issues   []Notice `json:"issues,omitempty"` // structured errors; Errors is retained for legacy rows
	Host     string   `json:"host"`
	User     string   `json:"user"`
}

type JournalRef struct {
	TS       string `json:"ts"`
	Action   string `json:"action"`
	Snapshot string `json:"snapshot"`
}

type ModView struct {
	ID        string      `json:"id"`
	KeyLabel  string      `json:"keyLabel"`
	Title     string      `json:"title"`
	RawName   string      `json:"rawName"`
	Desc      string      `json:"desc"`
	Risk      string      `json:"risk"`
	Restart   string      `json:"restart"`
	Docs      []string    `json:"docs"`
	Status    string      `json:"status"`
	Ops       []OpLive    `json:"ops"`
	LastTouch *JournalRef `json:"lastTouch,omitempty"`
}

type OpLive struct {
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
	Hit    bool   `json:"hit"`
	Live   string `json:"live"`
	Error  string `json:"error,omitempty"`
}

type Overview struct {
	Mods            []ModView `json:"mods"`
	DisabledHotkeys string    `json:"disabledHotkeys"`
	IsAdmin         bool      `json:"isAdmin"`
	SnapshotCount   int       `json:"snapshotCount"`
	DataDir         string    `json:"dataDir"`
}

type ShortcutScan struct {
	CheckedAt            string          `json:"checkedAt"`
	NoWinKeys            string          `json:"noWinKeys"`
	DisabledHotkeys      string          `json:"disabledHotkeys"`
	DisabledHotkeysKnown bool            `json:"disabledHotkeysKnown"`
	Shortcuts            []ShortcutState `json:"shortcuts"`
	Warnings             []string        `json:"warnings"`
}

type ShortcutState struct {
	Key     string   `json:"key"`
	Title   string   `json:"title"`
	Status  string   `json:"status"`
	Reasons []string `json:"reasons"`
}

type ApplyRequest struct {
	EnableIDs       []string `json:"enableIds"`
	DisableIDs      []string `json:"disableIds"`
	RestartExplorer bool     `json:"restartExplorer"`
	DryRun          bool     `json:"dryRun"`
}

// Notice separates display text from the machine-readable operation result.
// Args are positional data for Code; Detail is an untranslated diagnostic.
type Notice struct {
	Code   string   `json:"code"`
	Args   []string `json:"args,omitempty"`
	Detail string   `json:"detail,omitempty"`
}

type ActionResult struct {
	Success        bool     `json:"success"`
	SnapshotID     string   `json:"snapshotId,omitempty"`
	Restarted      string   `json:"restarted"`
	Errors         []Notice `json:"errors"`
	NeedAdmin      bool     `json:"needAdmin"`
	PreviewChanges []Notice `json:"previewChanges,omitempty"`
	Logs           []Notice `json:"logs"`
}

const (
	WritePending = "pending"
	WriteDone    = "written"
	WriteFailed  = "failed"
)

type SnapshotSummary struct {
	SnapshotID    string   `json:"snapshotId"`
	Tag           string   `json:"tag"`
	CreatedAt     string   `json:"createdAt"`
	Mods          []string `json:"mods"`
	RestoreStatus string   `json:"restoreStatus"`
}

type DoctorItem struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}
