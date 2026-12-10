# winhotkeyctl

简体中文 | [English](README.en.md)

一个轻量、无后台常驻、可回滚的 Windows `Win+*` 快捷键禁用工具（基于 Go + Wails）。

Windows 默认占用了许多 `Win+字母` 组合键（如 `Win+S`、`Win+E`、`Win+R`、`Win+C` 等），容易与第三方启动器或个人习惯冲突。**winhotkeyctl** 通过图形界面集中查看这些系统热键：支持实时检测占用状态、按需屏蔽按键或禁用对应策略，并在每次修改前自动保存快照以便随时恢复——**配置完成后即可关闭软件，无需常驻后台**。

---

## 功能概要

- **热键禁用与 A–Z 检测**：根据当前用户的注册表推断 `Win+A` ~ `Win+Z` 的状态，支持搜索、筛选与批量操作。规则是否匹配与快捷键检测状态分别显示；检测不会模拟按键。
- **区分「屏蔽快捷键」与「禁用系统功能」**：仅释放按键的条目与会关掉功能本体的策略项清晰区分，后者以红字醒目标出，避免误操作。
- **自动快照与回滚**：写入前备份值，分别记录已完成的写入。回滚只还原已确认且当前值仍匹配的变更，遇到冲突会停下。旧版或写入未确认的快照仍可查看，但不会自动写回。批量预演可选启用或停用。
- **离线报告与环境自检**：支持一键导出离线 HTML 状态报告与运行环境自检。
- **双语与双主题**：内置**简体中文 / English** 界面切换及浅色 / 夜间模式，偏好自动保存。

---

## 实现原理

**winhotkeyctl** 采用纯注册表配置方式，不注入后台常驻钩子，也不修改系统程序文件：

1. **单键屏蔽（`DisabledHotkeys`）**：读写 `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced` 下的 `DisabledHotkeys` 字符串，按字母动态增删；清空时自动移除该键值。
2. **功能/策略级控制**：操作对应的 `HKCU` 注册表项。停用规则只恢复本工具写入且能核验原值的设置；找不到原值或当前值已不匹配时，保留现状。
3. **生效与权限**：默认以当前用户运行，需要时可手动选择以管理员身份重启。写入后可按需重启当前用户的资源管理器；部分规则需要注销重登。
4. **快照与前端封装**：所有内置规则（`mods/*.json`）与前端静态页面（Vite + TypeScript）均通过 `//go:embed` 打入单个可执行文件，由 Wails v2 调用 Windows 内置 WebView2 渲染。

> [!NOTE]
> **适用范围说明**：本工具专注于**零后台常驻**地禁用原生 `Win+字母`（`DisabledHotkeys`）及带原生 `HKCU` 开关的系统热键/策略；对**没有原生 `HKCU` 开关**的修饰键组合（如 `Win+Alt+B`、`Win+Alt+K`、`Win+Space`）以及自定义改键覆盖，建议搭配 **Microsoft PowerToys（键盘管理器）** 或 **AutoHotkey** 使用。

---

## 下载与使用

1. 前往本仓库的 [Releases 页面](https://github.com/herb5o/winhotkeycontrol/releases) 下载 `winhotkeyctl.exe`（可对照同页面的 `winhotkeyctl.exe.sha256` 校验文件）。
2. 双击直接运行（需 Windows 10/11，系统已内置 Edge WebView2 Runtime，无需安装 Go 或 Node.js）。

### 数据存放与便携模式

- **默认位置**：快照、操作账本 `journal.jsonl` 与导出的 `report.html` 保存在 `%LOCALAPPDATA%\winhotkeyctl\`。
- **便携模式**：在 `winhotkeyctl.exe` 同级创建一个名为 `portable` 的空文件，或以 `--portable` 参数启动，数据将保存在同级 `.state\` 目录中。
- **自定义规则**：在 `winhotkeyctl.exe` 同级创建 `mods\` 目录并放入 JSON 文件，可按 `id` 覆盖或追加规则（格式参考 [winhotkeyctl-go/mods](winhotkeyctl-go/mods)）。
  - 字段名区分大小写；未知字段、重复字段和不适用于该操作类型的字段会让规则加载失败。报错会指出文件名；若 JSON 语法正确但操作字段未通过校验，还会标出是第几个操作。
  - `kind: "value"` 必须显式提供字符串 `name`。只有 `"name": ""` 才表示注册表项的 `(Default)` 值；省略或写 `null` 都会报错。

---

## 内置条目（32 项）

| 快捷键 | 功能 | 作用效果 |
| :--- | :--- | :--- |
| `Win+A` | 快速设置 / 操作中心 | 仅屏蔽快捷键 |
| `Win+B` | 通知区域焦点 | 仅屏蔽快捷键 |
| `Win+D` | 显示桌面 | 仅屏蔽快捷键 |
| `Win+E` | 文件资源管理器 | 仅屏蔽快捷键 |
| `Win+F` | 反馈中心 | 仅屏蔽快捷键 |
| `Win+H` | 语音输入 | 仅屏蔽快捷键 |
| `Win+I` | 系统设置 | 仅屏蔽快捷键 |
| `Win+K` | 无线投屏 | 仅屏蔽快捷键 |
| `Win+M` | 最小化所有窗口 | 仅屏蔽快捷键 |
| `Win+N` | 通知与日历 | 仅屏蔽快捷键 |
| `Win+O` | 旋转锁定 | 仅屏蔽快捷键 |
| `Win+P` | 投影与分屏模式 | 仅屏蔽快捷键 |
| `Win+Q` | 快速搜索 | 仅屏蔽快捷键 |
| `Win+R` | 运行 | 仅屏蔽快捷键 |
| `Win+S` | 系统搜索 | 仅屏蔽快捷键 |
| `Win+T` | 任务栏切换焦点 | 仅屏蔽快捷键 |
| `Win+U` | 辅助功能设置 | 仅屏蔽快捷键 |
| `Win+W` | 小组件 | 仅屏蔽快捷键 |
| `Win+X` | 开始右键菜单 | 仅屏蔽快捷键 |
| `Win+Z` | 窗口贴靠布局 | 仅屏蔽快捷键 |
| `Win+C` | Copilot | 禁用系统功能（`TurnOffWindowsCopilot=1`） |
| `Win+G` | Xbox Game Bar | 禁用系统功能（`AllowGameBar=0`） |
| `Win+Alt+G/R` | 游戏录屏 (GameDVR) | 禁用系统录屏（`AppCaptureEnabled=0`, `GameDVR_Enabled=0`） |
| `Win+V` | 剪贴板历史 | 禁用系统功能（`EnableClipboardHistory=0`） |
| `Win+L` | 锁屏 | 禁用系统功能（`DisableLockWorkstation=1`） |
| `Win+Ctrl+C` | 颜色滤镜快捷键 | 禁用快捷触发（`HotkeyEnabled=0`） |
| `Win++` | 放大镜快捷键 | 禁用快捷触发（`ShortcutKeyEnabled=0`） |
| `Win+Ctrl+Enter` | 讲述人快捷键 | 禁用快捷触发（`WinEnterLaunchEnabled=0`） |
| `PrtScn` | 截屏键唤起截图 | 禁用 Print Screen 弹截图栏（`PrintScreenKeyForSnippingEnabled=0`） |
| `Win+Shift+S` | 截图工具 | 禁用系统截图工具（`DisableSnippingTool=1`） |
| `Win+Office` | Office 组合键 | 禁用 `ms-officeapp` 协议唤醒（默认命令设为 `rundll32`） |
| `NoWinKeys` | Windows 键热键策略 | 配置 `NoWinKeys=1`；具体受影响的组合取决于 Windows |

---

## 从源码构建

需要 Windows 环境、**Go 1.26+**、**Node.js 24+** 与 **Wails CLI v2**：

```powershell
cd winhotkeyctl-go
pwsh -NoProfile -File .\build.ps1
```

构建脚本会自动生成 Wails 绑定、编译前端、运行 `go test ./...` 全部单元测试，并输出单文件 `build\bin\winhotkeyctl.exe` 与 `.sha256` 校验文件。更多构建参数见 [winhotkeyctl-go/README.md](winhotkeyctl-go/README.md)。

---

## 目录结构

```text
winhotkeycontrol/
├── winhotkeyctl-go/    # Go 后端、单元测试、Wails 前端工程与内置规则
├── LICENSE             # MIT License
├── README.md           # 中文文档
└── README.en.md        # 英文文档
```

## License

[MIT](LICENSE)
