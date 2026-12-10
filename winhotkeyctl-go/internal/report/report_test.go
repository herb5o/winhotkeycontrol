package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"winhotkeyctl/internal/model"
)

func TestWriteEscapesUntrustedContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "report.html")
	view := model.Overview{Mods: []model.ModView{
		{ID: "example", RawName: `<script>alert(1)</script>`, Status: "enabled", Restart: "explorer", Docs: []string{`javascript:alert(1)`, `https://example.com/`}, Ops: []model.OpLive{{Kind: "hotkeyChar", Detail: `DisabledHotkeys ~= "E"`, Live: "E", Hit: true}}},
		{ID: "policy-example", RawName: "NoWinKeys", Status: "disabled", Restart: "logon", Ops: []model.OpLive{{Kind: "value", Detail: `HKCU\...\NoWinKeys`, Live: "<缺省>", Hit: false}}},
	}}
	entries := []model.JournalEntry{
		{Action: "apply", Errors: []string{`<img src=x onerror=alert(1)>`}},
		{Action: "undo", Issues: []model.Notice{{Code: "registry_access_denied", Args: []string{`HKCU\<tag>`}, Detail: `raw <img> detail`}}},
	}
	if err := Write(path, view, entries); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, unsafe := range []string{"<script>", "<img", "javascript:", "<th>风险</th>"} {
		if strings.Contains(text, unsafe) {
			t.Fatalf("unsafe or outdated HTML %q", unsafe)
		}
	}
	for _, safe := range []string{"&lt;script&gt;", "&lt;img", "https://example.com/", "变更", "仅屏蔽快捷键", "禁用系统功能", "registry_access_denied", `HKCU\&lt;tag&gt;`, "raw &lt;img&gt; detail"} {
		if !strings.Contains(text, safe) {
			t.Fatalf("missing expected output %q", safe)
		}
	}
}
