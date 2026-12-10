# winhotkeyctl

[简体中文](README.md) | English

A lightweight, zero-background, rollback-safe tool to disable built-in Windows `Win+*` shortcuts, built with Go and Wails.

Windows reserves many `Win+letter` combinations (such as `Win+S`, `Win+E`, `Win+R`, and `Win+C`), which often conflict with custom launchers or personal workflows. **winhotkeyctl** lets you inspect and change shortcut configuration, with automatic snapshots — **no background process or resident hook required**.

---

## Features

- **A–Z Detection & Shortcut Rules**: Review inferred status for `Win+A` – `Win+Z` and see separately which rules match the registry. Detection reads the current user's settings rather than simulating key presses.
- **Shortcut Block vs. System Feature**: Clearly separates pure key-blocking rules from policy rules that disable underlying Windows features (highlighted in red).
- **Automatic Snapshots & Rollback**: Stores original values before writing and identifies confirmed writes. Rollback stops on conflicting later changes. Legacy and unconfirmed snapshots remain visible but are read-only. Batch preview can show either enabling or disabling.
- **Diagnostics & Offline Reports**: Built-in environment check and offline HTML report export.
- **Bilingual & Dual Theme**: Instant **简体中文 / English** language switching and **Dark / Light** themes in Settings.

---

## How It Works

**winhotkeyctl** uses standard Windows `HKCU` registry settings with no background keyboard hook processes:

1. **Single-Key Blocking (`DisabledHotkeys`)**: Updates the `DisabledHotkeys` string under `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced` by adding/removing characters (and deletes the value when empty).
2. **Feature / Policy Rules**: Updates the corresponding `HKCU` settings. Disabling only restores values this app wrote and whose originals can be verified; otherwise it leaves the current values unchanged.
3. **Applying & Elevation**: Runs as the current user by default, with a manual restart-as-administrator option. You can restart Explorer after changes; some rules require signing out and back in.
4. **Packaging**: Built-in rules (`mods/*.json`) and frontend assets (Vite + TypeScript) are embedded into a single binary via `//go:embed` and rendered through Windows' built-in Edge WebView2 via Wails v2.

> [!NOTE]
> **Scope & Boundaries**: This tool focuses on **non-resident** disabling of built-in `Win+letter` shortcuts (`DisabledHotkeys`) and Windows hotkeys/policies that expose native `HKCU` switches. For combinations without a native `HKCU` switch (such as `Win+Alt+B`, `Win+Alt+K`, `Win+Space`) or custom key remapping, pair it with **Microsoft PowerToys (Keyboard Manager)** or **AutoHotkey**.

---

## Download & Usage

1. Download `winhotkeyctl.exe` from the [Releases page](https://github.com/herb5o/winhotkeycontrol/releases) (you can also verify it with `winhotkeyctl.exe.sha256`).
2. Double-click `winhotkeyctl.exe` to run (requires Windows 10/11 with Edge WebView2 Runtime; no Go or Node.js installation needed).

### Data Location & Portable Mode

- **Default**: Snapshots, `journal.jsonl`, and exported `report.html` are stored in `%LOCALAPPDATA%\winhotkeyctl\`.
- **Portable Mode**: Place an empty file named `portable` next to `winhotkeyctl.exe` (or pass `--portable`) to store data in a local `.state\` directory.
- **Custom Rules**: Place JSON files in a `mods\` folder next to `winhotkeyctl.exe` to override or extend built-in rules by `id` (see [winhotkeyctl-go/mods](winhotkeyctl-go/mods)).
  - Field names are case-sensitive. Unknown or duplicate fields, and fields not allowed for the operation kind, cause catalog loading to fail. Errors identify the file; when the JSON syntax is valid, operation validation errors also identify the operation number.
  - A `kind: "value"` operation must explicitly provide a string `name`. Only `"name": ""` targets the registry key’s `(Default)` value; missing or `null` names are rejected.

---

## Built-in Rules (32)

| Shortcut | Feature | Effect |
| :--- | :--- | :--- |
| `Win+A` | Quick Settings / Action Center | Shortcut Block Only |
| `Win+B` | System Tray Focus | Shortcut Block Only |
| `Win+D` | Show Desktop | Shortcut Block Only |
| `Win+E` | File Explorer | Shortcut Block Only |
| `Win+F` | Feedback Hub | Shortcut Block Only |
| `Win+H` | Voice Typing | Shortcut Block Only |
| `Win+I` | Windows Settings | Shortcut Block Only |
| `Win+K` | Wireless Cast | Shortcut Block Only |
| `Win+M` | Minimize All Windows | Shortcut Block Only |
| `Win+N` | Notifications & Calendar | Shortcut Block Only |
| `Win+O` | Rotation Lock | Shortcut Block Only |
| `Win+P` | Project / Display Mode | Shortcut Block Only |
| `Win+Q` | Quick Search | Shortcut Block Only |
| `Win+R` | Run Dialog | Shortcut Block Only |
| `Win+S` | Windows Search | Shortcut Block Only |
| `Win+T` | Taskbar Focus Cycle | Shortcut Block Only |
| `Win+U` | Accessibility Settings | Shortcut Block Only |
| `Win+W` | Widgets | Shortcut Block Only |
| `Win+X` | Quick Link Menu | Shortcut Block Only |
| `Win+Z` | Snap Layouts | Shortcut Block Only |
| `Win+C` | Copilot | Disables System Feature (`TurnOffWindowsCopilot=1`) |
| `Win+G` | Xbox Game Bar | Disables System Feature (`AllowGameBar=0`) |
| `Win+Alt+G/R` | Game Capture (GameDVR) | Disables Game Capture (`AppCaptureEnabled=0`, `GameDVR_Enabled=0`) |
| `Win+V` | Clipboard History | Disables System Feature (`EnableClipboardHistory=0`) |
| `Win+L` | Lock Screen | Disables System Feature (`DisableLockWorkstation=1`) |
| `Win+Ctrl+C` | Color Filters Hotkey | Disables Hotkey Trigger (`HotkeyEnabled=0`) |
| `Win++` | Magnifier Hotkey | Disables Hotkey Trigger (`ShortcutKeyEnabled=0`) |
| `Win+Ctrl+Enter` | Narrator Hotkey | Disables Hotkey Trigger (`WinEnterLaunchEnabled=0`) |
| `PrtScn` | Print Screen Snipping | Disables Print Screen Snipping Overlay (`PrintScreenKeyForSnippingEnabled=0`) |
| `Win+Shift+S` | Snipping Tool | Disables Snipping Tool (`DisableSnippingTool=1`) |
| `Win+Office` | Office Key Shortcut | Disables `ms-officeapp` Launch (Default command set to `rundll32`) |
| `NoWinKeys` | Disable All Win Shortcuts | Disables System Feature (`NoWinKeys=1`) |

---

## Build from Source

Requires Windows, **Go 1.26+**, **Node.js 24+**, and **Wails CLI v2**:

```powershell
cd winhotkeyctl-go
pwsh -NoProfile -File .\build.ps1
```

This generates Wails bindings, builds the frontend, runs `go test ./...`, and outputs `build\bin\winhotkeyctl.exe` with its `.sha256` checksum. See [winhotkeyctl-go/README.md](winhotkeyctl-go/README.md) for build options.

---

## Project Layout

```text
winhotkeycontrol/
├── winhotkeyctl-go/    # Go backend, unit tests, Wails frontend, and built-in mods
├── LICENSE             # MIT License
├── README.md           # Chinese documentation
└── README.en.md        # English documentation
```

## License

[MIT](LICENSE)
