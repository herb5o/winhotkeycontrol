package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"winhotkeyctl/internal/model"
)

func decodeMod(data []byte) (model.Mod, error) {
	// Keep operations raw until their individual fields can be checked.
	var input struct {
		model.Mod
		Ops []json.RawMessage `json:"ops"`
	}
	if _, err := decodeObject(data, &input, "id", "name", "desc", "risk", "restart", "docs", "ops"); err != nil {
		return model.Mod{}, err
	}
	input.Mod.Ops = make([]model.Op, 0, len(input.Ops))
	for i, raw := range input.Ops {
		op, err := decodeOp(raw)
		if err != nil {
			return model.Mod{}, fmt.Errorf("operation %d: %w", i+1, err)
		}
		input.Mod.Ops = append(input.Mod.Ops, op)
	}
	if err := validate(&input.Mod); err != nil {
		return model.Mod{}, err
	}
	return input.Mod, nil
}

func decodeOp(data []byte) (model.Op, error) {
	var op model.Op
	fields, err := decodeObject(data, &op, "kind", "char", "path", "name", "type", "data")
	if err != nil {
		return model.Op{}, err
	}
	var forbidden []string
	switch op.Kind {
	case "hotkeyChar":
		forbidden = []string{"path", "name", "type", "data"}
	case "value":
		name := fields["name"]
		if name == nil || bytes.Equal(bytes.TrimSpace(name), []byte("null")) {
			return model.Op{}, fmt.Errorf(`field "name" is required and must be a string; use "name": "" for the default registry value`)
		}
		forbidden = []string{"char"}
	}
	for _, field := range forbidden {
		if _, ok := fields[field]; ok {
			return model.Op{}, fmt.Errorf("field %q is not allowed for kind %q", field, op.Kind)
		}
	}
	return op, nil
}

// Check exact field spellings and duplicates before typed decoding: encoding/json
// ordinarily accepts case-insensitive matches and lets later fields overwrite earlier ones.
func decodeObject(data []byte, out any, allowed ...string) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	start, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if start != json.Delim('{') {
		return nil, fmt.Errorf("expected a JSON object")
	}
	fields := make(map[string]json.RawMessage, len(allowed))
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return nil, err
		}
		field, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("expected a JSON field name")
		}
		if !slices.Contains(allowed, field) {
			return nil, fmt.Errorf("unknown field %q", field)
		}
		if _, exists := fields[field]; exists {
			return nil, fmt.Errorf("duplicate field %q", field)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("field %q: %w", field, err)
		}
		fields[field] = raw
	}
	// Unmarshal also rejects incomplete objects and additional top-level values.
	if err := json.Unmarshal(data, out); err != nil {
		return nil, err
	}
	return fields, nil
}
