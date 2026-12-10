// Package report renders an offline HTML overview and journal.
package report

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"

	"winhotkeyctl/internal/model"
)

func isPolicyMod(m model.ModView) bool {
	for _, op := range m.Ops {
		if op.Kind == "value" {
			return true
		}
	}
	return false
}

var page = template.Must(template.New("report").Funcs(template.FuncMap{
	"join":     func(values []string) string { return strings.Join(values, ", ") },
	"isPolicy": isPolicyMod,
	"statusText": func(s string) string {
		switch s {
		case "enabled":
			return "已屏蔽"
		case "partial":
			return "部分生效"
		default:
			return "生效中"
		}
	},
	"statusClass": func(s string) string {
		switch s {
		case "enabled":
			return "ok"
		case "partial":
			return "warn"
		default:
			return "dim"
		}
	},
	"restartText": func(r string) string {
		switch r {
		case "explorer":
			return "重启资源管理器"
		case "logon":
			return "注销重登"
		case "none":
			return "立即生效"
		default:
			return r
		}
	},
	"actionText": func(a string) string {
		switch a {
		case "apply":
			return "变更"
		case "undo":
			return "回滚"
		default:
			return a
		}
	},
}).Parse(`<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>winhotkeyctl 状态报告</title>
<style>
:root{--bg:#0f1115;--card:#161920;--line:#272d3a;--fg:#eef2f6;--sub:#c9d1dc;--dim:#939ead;--ok:#34d399;--ok-bg:rgba(16,185,129,.12);--bad:#f87171;--bad-bg:rgba(248,113,113,.12);--warn:#fbbf24;--warn-bg:rgba(245,158,11,.12);--info:#93c5fd;--info-bg:rgba(59,130,246,.12)}
*{box-sizing:border-box}
body{font:14px/1.5 'Segoe UI Variable Text','Microsoft YaHei UI',system-ui,sans-serif;margin:0;padding:28px;color:var(--fg);background:var(--bg)}
.wrap{max-width:1240px;margin:0 auto}
h1{margin:0 0 6px;font-size:22px} h2{margin:24px 0 10px;font-size:16px}
.sub{color:var(--dim);font-size:13px;margin:0 0 16px}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:10px;margin-bottom:18px}
.card{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:12px 14px}
.card .k{color:var(--dim);font-size:12px} .card .v{margin-top:4px;font-weight:600;overflow-wrap:anywhere}
code{font-family:Consolas,ui-monospace,monospace;font-size:12px;background:#11141a;border:1px solid var(--line);border-radius:5px;padding:1px 6px;color:var(--sub)}
a{color:var(--info);text-decoration:none} a:hover{text-decoration:underline}
.tbl{background:var(--card);border:1px solid var(--line);border-radius:10px;overflow:auto}
table{border-collapse:collapse;width:100%;font-size:13px}
th,td{border-bottom:1px solid var(--line);text-align:left;padding:9px 11px;vertical-align:top;overflow-wrap:anywhere}
th{background:#1c2029;color:var(--dim);font-size:12px;font-weight:600}
tr:last-child td{border-bottom:none}
.pill{display:inline-block;padding:2px 8px;border-radius:999px;font-size:11.5px;border:1px solid var(--line);color:var(--dim)}
.pill.ok{color:var(--ok);background:var(--ok-bg);border-color:rgba(52,211,153,.3)}
.pill.bad{color:var(--bad);background:var(--bad-bg);border-color:rgba(248,113,113,.3)}
.pill.warn{color:var(--warn);background:var(--warn-bg);border-color:rgba(251,191,36,.3)}
.pill.info{color:var(--info);background:var(--info-bg);border-color:rgba(96,165,250,.3)}
</style></head><body><div class="wrap">
<h1>winhotkeyctl 状态报告</h1>
<p class="sub">生成于 {{.GeneratedAt}}</p>
<div class="cards">
  <div class="card"><div class="k">权限状态</div><div class="v">{{if .Overview.IsAdmin}}管理员{{else}}普通权限 (HKCU){{end}}</div></div>
  <div class="card"><div class="k">本地快照数量</div><div class="v">{{.Overview.SnapshotCount}}</div></div>
  <div class="card"><div class="k">DisabledHotkeys</div><div class="v"><code>{{if .Overview.DisabledHotkeys}}{{.Overview.DisabledHotkeys}}{{else}}&lt;空&gt;{{end}}</code></div></div>
  <div class="card"><div class="k">数据目录</div><div class="v"><code>{{.Overview.DataDir}}</code></div></div>
</div>
<h2>当前状态</h2>
<div class="tbl"><table><thead><tr><th>规则 ID</th><th>名称</th><th>状态</th><th>作用方式</th><th>生效时机</th><th>最近变更</th><th>注册表实况</th><th>文档</th></tr></thead><tbody>
{{range .Overview.Mods}}<tr><td><code>{{.ID}}</code></td><td><strong>{{.RawName}}</strong><br><span style="color:var(--dim)">{{.Desc}}</span></td><td><span class="pill {{statusClass .Status}}">{{statusText .Status}}</span></td><td>{{if isPolicy .}}<span class="pill bad">禁用系统功能</span>{{else}}<span class="pill info">仅屏蔽快捷键</span>{{end}}</td><td>{{restartText .Restart}}</td>
<td>{{with .LastTouch}}{{.TS}} · {{actionText .Action}} · {{.Snapshot}}{{else}}—{{end}}</td>
<td>{{range .Ops}}<code>{{.Detail}}</code> = {{.Live}} ({{if .Hit}}命中{{else}}未命中{{end}})<br>{{end}}</td>
<td>{{range .Docs}}<a href="{{.}}" rel="noreferrer">参考文档</a><br>{{end}}</td></tr>{{else}}<tr><td colspan="8">无条目</td></tr>{{end}}
</tbody></table></div>
<h2>操作账本</h2>
<div class="tbl"><table><thead><tr><th>时间</th><th>动作</th><th>快照</th><th>启用</th><th>还原</th><th>重启</th><th>错误</th><th>主机</th><th>用户</th></tr></thead><tbody>
{{range .Entries}}<tr><td>{{.TS}}</td><td>{{actionText .Action}}</td><td><code>{{.Snapshot}}</code></td><td>{{join .Mods}}</td><td>{{join .Reverted}}</td><td>{{.Restart}}</td><td>{{if .Issues}}{{range .Issues}}<code>{{.Code}}</code>{{if .Args}}: {{join .Args}}{{end}}{{with .Detail}}<br>{{.}}{{end}}<br>{{end}}{{else}}{{join .Errors}}{{end}}</td><td>{{.Host}}</td><td>{{.User}}</td></tr>{{else}}<tr><td colspan="9">无条目</td></tr>{{end}}
</tbody></table></div></div></body></html>`))

func Write(path string, overview model.Overview, entries []model.JournalEntry) error {
	var buf bytes.Buffer
	if err := page.Execute(&buf, struct {
		GeneratedAt string
		Overview    model.Overview
		Entries     []model.JournalEntry
	}{time.Now().Format(time.RFC3339), overview, entries}); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0600)
}
