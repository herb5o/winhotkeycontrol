# winhotkeyctl-go

**winhotkeyctl** 的 Go + Wails v2 源码目录。

## 开发与构建

### 环境要求

- Windows 10 / 11（含系统内置 Edge WebView2 Runtime）
- Go 1.26+
- Node.js 24+（含 npm）
- Wails CLI v2

### 一键构建与测试

```powershell
pwsh -NoProfile -File .\build.ps1
```

`build.ps1` 会优先查找 `Documents\DevEnv` 中的工具链，找不到时自动从 `PATH` 查找（也可用 `-GoPath`、`-WailsPath` 手动指定），依次执行：

1. `wails generate module` 生成前端 TypeScript 绑定
2. `npm ci && npm run build` 类型检查并打包前端静态资源
3. `go test ./...` 运行全部单元测试（基于内存注册表，不修改本机设置）
4. `wails build -clean -ldflags "-s -w"` 生成单文件 `build\bin\winhotkeyctl.exe` 及 `.sha256`

### 本地开发调试

```powershell
wails dev
```

## 目录说明

- `main.go` / `app.go` / `paths.go`：Wails 窗口入口、前端绑定接口与数据目录定位
- `mods/`：内嵌的 32 个规则 JSON（通过 `//go:embed` 编入程序）
- `internal/`：目录加载校验、注册表抽象、快照/账本引擎、A–Z 状态扫描、报告导出与 Windows 平台操作
- `frontend/`：Vite + 原生 TypeScript 界面与多语言模块（`src/i18n.ts`）

## License

[MIT](../LICENSE)
