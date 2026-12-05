# winhotkeyctl

[简体中文](README.md) | English

A lightweight, rollback-safe Windows `Win+*` shortcut manager built with Go and Wails.

Windows reserves many `Win+letter` combinations (such as `Win+S`, `Win+E`, and `Win+C`), which often conflict with custom launchers or productivity workflows. **winhotkeyctl** gives you a clean GUI to inspect active shortcut states, block individual shortcuts or related features on demand, and revert any change via automatic snapshots.

---

## Features

- **Unified Management & A–Z Detection**: View live status for all `Win+A` – `Win+Z` keys (`Active` / `Blocked` / `Policy Restricted`) alongside configurable rules, with search, filters, and batch actions.
- **Shortcut Block vs. System Feature**: Clearly separates pure key-blocking rules from policy rules that disable underlying Windows features (highlighted in red).
- **Automatic Snapshots & Rollback**: Backs up target registry values and existence flags before every change, with Dry-Run diff preview, an append-only audit journal, and one-click snapshot restore.
- **Diagnostics & Offline Reports**: Built-in environment check and offline HTML report export.
- **Bilingual & Dual Theme**: Instant **简体中文 / English** language switching and **Dark / Light** themes in Settings.

---

## How It Works

**winhotkeyctl** uses standard Windows `HKCU` registry settings with no background keyboard hook processes:

1. **Single-Key Blocking (`DisabledHotkeys`)**: Updates the `DisabledHotkeys` string under `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced` by adding/removing characters (and deletes the value when empty).
2. **Feature / Policy Rules**: Writes or removes the corresponding `HKCU` policy values for global or feature-level controls (`NoWinKeys`, `DisableLockWorkstation`, `AllowGameBar`, `EnableClipboardHistory`, `TurnOffWindowsCopilot`).
3. **Applying & Elevation**: Restarts the current user's `explorer.exe` when needed so desktop shortcut changes take effect immediately, and offers one-click UAC elevation if `Policies\` writes require administrator rights.
4. **Packaging**: Built-in rules (`mods/*.json`) and frontend assets (Vite + TypeScript) are embedded into a single binary via `//go:embed` and rendered through Windows' built-in Edge WebView2 via Wails v2.

---

## Download & Usage

1. Download `winhotkeyctl.exe` from the [Releases page](https://github.com/herb5o/winhotkeycontrol/releases) (you can also verify it with `winhotkeyctl.exe.sha256`).
2. Double-click `winhotkeyctl.exe` to run (requires Windows 10/11 with Edge WebView2 Runtime; no Go or Node.js installation needed).

### Data Location & Portable Mode

- **Default**: Snapshots, `journal.jsonl`, and exported `report.html` are stored in `%LOCALAPPDATA%\winhotkeyctl\`.
- **Portable Mode**: Place an empty file named `portable` next to `winhotkeyctl.exe` (or pass `--portable`) to store data in a local `.state\` directory.
- **Custom Rules**: Place JSON files in a `mods\` folder next to `winhotkeyctl.exe` to override or extend built-in rules by `id` (see [winhotkeyctl-go/mods](winhotkeyctl-go/mods)).

---

## Built-in Rules (18)

| Shortcut | Feature | Effect |
| :--- | :--- | :--- |
| `Win+E` | File Explorer | Shortcut Block Only |
| `Win+H` | Voice Typing | Shortcut Block Only |
| `Win+I` | Windows Settings | Shortcut Block Only |
| `Win+K` | Wireless Cast | Shortcut Block Only |
| `Win+N` | Notifications & Calendar | Shortcut Block Only |
| `Win+O` | Rotation Lock | Shortcut Block Only |
| `Win+P` | Project / Display Mode | Shortcut Block Only |
| `Win+R` | Run Dialog | Shortcut Block Only |
| `Win+S` | Windows Search | Shortcut Block Only |
| `Win+T` | Taskbar Focus Cycle | Shortcut Block Only |
| `Win+W` | Widgets | Shortcut Block Only |
| `Win+X` | Quick Link Menu | Shortcut Block Only |
| `Win+Z` | Snap Layouts | Shortcut Block Only |
| `Win+C` | Copilot | Disables System Feature (`TurnOffWindowsCopilot=1`) |
| `Win+G` | Xbox Game Bar | Disables System Feature (`AllowGameBar=0`) |
| `Win+V` | Clipboard History | Disables System Feature (`EnableClipboardHistory=0`) |
| `Win+L` | Lock Screen | Disables System Feature (`DisableLockWorkstation=1`) |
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
