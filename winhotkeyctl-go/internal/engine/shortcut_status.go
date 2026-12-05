package engine

import (
	"fmt"
	"strings"
	"time"

	"winhotkeyctl/internal/model"
)

var noWinKeysAddress = address{`HKCU\Software\Microsoft\Windows\CurrentVersion\Policies\Explorer`, "NoWinKeys"}

// Read the real Windows settings independently of the Mod catalog. External
// Mod overrides change what can be applied, not how known settings are probed.
var shortcutSettings = map[byte]shortcutSetting{
	'C': {address{`HKCU\Software\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot"}, "1", "restricted", "Copilot 关闭策略已配置"},
	'G': {address{`HKCU\Software\Microsoft\GameBar`, "AllowGameBar"}, "0", "restricted", "Game Bar 设置为不允许"},
	'L': {address{`HKCU\Software\Microsoft\Windows\CurrentVersion\Policies\System`, "DisableLockWorkstation"}, "1", "blocked", "锁定工作站策略已配置禁用锁屏"},
	'V': {address{`HKCU\Software\Microsoft\Clipboard`, "EnableClipboardHistory"}, "0", "restricted", "剪贴板历史设置为关闭"},
}

type shortcutSetting struct {
	address address
	target  string
	status  string
	reason  string
}

func (e *Engine) ScanShortcutStatus() model.ShortcutScan {
	e.mu.Lock()
	defer e.mu.Unlock()

	result := model.ShortcutScan{
		Shortcuts: make([]model.ShortcutState, 0, 26),
		Warnings:  []string{},
	}
	hotkeys, err := e.read(hotkeysAddress)
	if err == nil {
		result.DisabledHotkeys, err = hotkeys.hotkeys()
	}
	if err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("%s：%v", hotkeysAddress.name, err))
	} else {
		result.DisabledHotkeysKnown = true
	}
	result.NoWinKeys = e.probeDWORD(&result, noWinKeysAddress, "1")

	titles := make(map[byte]string)
	for _, m := range e.mods {
		label, title, ok := strings.Cut(m.Name, " · ")
		if !ok {
			continue
		}
		key, ok := strings.CutPrefix(strings.ToUpper(label), "WIN+")
		if ok && len(key) == 1 && key[0] >= 'A' && key[0] <= 'Z' {
			titles[key[0]] = title
		}
	}

	letters := result.DisabledHotkeys
	for ch := byte('A'); ch <= 'Z'; ch++ {
		row := model.ShortcutState{Key: "Win+" + string(ch), Title: titles[ch], Status: "clear", Reasons: []string{}}
		unknown := false

		// The lock shortcut has a dedicated Windows policy. Explorer's
		// flags do not establish whether Win+L is restricted.
		if ch != 'L' {
			if !result.DisabledHotkeysKnown {
				unknown = true
				row.Reasons = append(row.Reasons, "无法读取 DisabledHotkeys")
			} else if strings.IndexByte(letters, ch) >= 0 || strings.IndexByte(letters, ch+('a'-'A')) >= 0 {
				row.Status = "blocked"
				row.Reasons = append(row.Reasons, "DisabledHotkeys 含字母 "+string(ch))
			}
			switch result.NoWinKeys {
			case "on":
				if row.Status == "clear" {
					row.Status = "restricted"
				}
				row.Reasons = append(row.Reasons, "NoWinKeys 已配置；此组合是否受影响取决于 Windows")
			case "unknown":
				unknown = true
				row.Reasons = append(row.Reasons, "无法读取 NoWinKeys")
			}
		}
		if setting, ok := shortcutSettings[ch]; ok {
			switch e.probeDWORD(&result, setting.address, setting.target) {
			case "on":
				if row.Status != "blocked" {
					row.Status = setting.status
				}
				row.Reasons = append(row.Reasons, setting.reason)
			case "unknown":
				unknown = true
				row.Reasons = append(row.Reasons, "无法读取 "+setting.address.name)
			}
		}
		if row.Status == "clear" && unknown {
			row.Status = "unknown"
		}
		result.Shortcuts = append(result.Shortcuts, row)
	}
	result.CheckedAt = time.Now().UTC().Format(time.RFC3339)
	return result
}

// An absent value is not configured; errors and unexpected types are unknown.
func (e *Engine) probeDWORD(result *model.ShortcutScan, a address, target string) string {
	v, err := e.read(a)
	if err == nil && v.exists {
		if v.value.Type != "DWord" {
			err = fmt.Errorf("值类型为 %s，预期 DWord", v.value.Type)
		} else {
			var raw []byte
			raw, err = model.NormalizeData("DWord", v.value.Data)
			if err == nil && string(raw) == target {
				return "on"
			}
		}
	}
	if err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("%s：%v", a.name, err))
		return "unknown"
	}
	return "off"
}
