package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"winhotkeyctl/mods"
)

func TestAllBuiltinMods(t *testing.T) {
	entries, err := mods.FS.ReadDir(".")
	if err != nil || len(entries) != 32 {
		t.Fatalf("embedded files = %d, err = %v", len(entries), err)
	}
	all, err := Load("")
	if err != nil || len(all) != 32 {
		t.Fatalf("embedded mods = %d, err = %v", len(all), err)
	}
}

func TestExternalOverrideAndValidation(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "override.json")
	override := `{"id":"win-e-explorer","name":"override","risk":"low","restart":"none","ops":[{"kind":"hotkeyChar","char":"n"}]}`
	if err := os.WriteFile(file, []byte(override), 0600); err != nil {
		t.Fatal(err)
	}
	all, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range all {
		if m.ID == "win-e-explorer" && (m.Name != "override" || m.Ops[0].Char != "N") {
			t.Fatalf("not overridden: %+v", m)
		}
	}
	if len(all) != 32 {
		t.Fatalf("overlay expanded catalog: %d", len(all))
	}
	for _, invalid := range []string{
		strings.Replace(override, `"char":"n"`, `"char":"10"`, 1),
		strings.Replace(override, `"low"`, `"critical"`, 1),
		strings.Replace(override, `"none"`, `"reboot"`, 1),
		strings.Replace(override, `{"kind":"hotkeyChar","char":"n"}`, `{"kind":"value","path":"HKLM\\Software","name":"Outside","type":"DWord","data":1}`, 1),
		strings.Replace(override, `{"kind":"hotkeyChar","char":"n"}`, `{"kind":"value","path":"HKCU\\Software","name":"Overflow","type":"DWord","data":4294967296}`, 1),
	} {
		if _, err := read(fstest.MapFS{"bad.json": &fstest.MapFile{Data: []byte(invalid)}}); err == nil {
			t.Fatalf("accepted invalid mod %s", invalid)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "duplicate.json"), []byte(override), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate was not rejected: %v", err)
	}
}

func TestRejectsMalformedCustomRules(t *testing.T) {
	const hotkey = `{"kind":"hotkeyChar","char":"e"}`
	const value = `{"kind":"value","path":"HKCU\\Software","type":"DWord","data":1`
	const ruleStart = `{"id":"custom","risk":"low","restart":"none","ops":[`
	for _, tc := range []struct {
		name string
		json string
		want string
	}{
		{"unknown rule field", ruleStart + hotkey + `],"description":"typo"}`, `unknown field "description"`},
		{"mis-cased rule field", strings.Replace(ruleStart, `"id"`, `"ID"`, 1) + hotkey + `]}`, `unknown field "ID"`},
		{"duplicate rule field", ruleStart + hotkey + `],"id":"other"}`, `duplicate field "id"`},
		{"unknown operation field", ruleStart + hotkey + `,` + value + `,"nmae":"Setting"}]}`, `operation 2: unknown field "nmae"`},
		{"mis-cased operation field", ruleStart + value + `,"Name":"Setting"}]}`, `operation 1: unknown field "Name"`},
		{"duplicate target name", ruleStart + value + `,"name":"Setting","name":""}]}`, `operation 1: duplicate field "name"`},
		{"missing target name", ruleStart + value + `}]}`, `operation 1: field "name" is required`},
		{"null target name", ruleStart + value + `,"name":null}]}`, `operation 1: field "name" is required`},
		{"numeric target name", ruleStart + value + `,"name":42}]}`, `operation 1: json: cannot unmarshal number`},
		{"value with hotkey field", ruleStart + value + `,"name":"Setting","char":"E"}]}`, `operation 1: field "char" is not allowed for kind "value"`},
		{"hotkey with value field", ruleStart + `{"kind":"hotkeyChar","char":"e","name":""}]}`, `operation 1: field "name" is not allowed for kind "hotkeyChar"`},
		{"null operation", ruleStart + `null]}`, `operation 1: expected a JSON object`},
		{"null rule", `null`, `expected a JSON object`},
		{"trailing object", ruleStart + hotkey + `]} {}`, `invalid character '{' after top-level value`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			all, err := read(fstest.MapFS{"broken.json": {Data: []byte(tc.json)}})
			if all != nil || err == nil || !strings.Contains(err.Error(), "broken.json: "+tc.want) {
				t.Fatalf("catalog = %v, err = %v; want filename and %q", all, err, tc.want)
			}
		})
	}
}

func TestCustomRuleAcceptsExplicitRegistryValueNames(t *testing.T) {
	dir := t.TempDir()
	rule := "\ufeff" + `{"id":"custom-default-and-named","risk":"low","restart":"none","ops":[
		{"kind":"value","path":"hkcu\\Software","name":"","type":"String","data":""},
		{"kind":"value","path":"HKCU\\Software","name":"Setting","type":"DWord","data":1}
	]}`
	if err := os.WriteFile(filepath.Join(dir, "custom.json"), []byte(rule), 0600); err != nil {
		t.Fatal(err)
	}
	all, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, mod := range all {
		if mod.ID == "custom-default-and-named" {
			if len(mod.Ops) != 2 || mod.Ops[0].Name != "" || mod.Ops[0].Path != `HKCU\Software` || mod.Ops[1].Name != "Setting" {
				t.Fatalf("unexpected operations: %+v", mod.Ops)
			}
			return
		}
	}
	t.Fatal("custom rule was not loaded")
}
