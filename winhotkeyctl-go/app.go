package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"winhotkeyctl/internal/catalog"
	"winhotkeyctl/internal/doctor"
	"winhotkeyctl/internal/engine"
	"winhotkeyctl/internal/model"
	"winhotkeyctl/internal/platform"
	"winhotkeyctl/internal/reg"
	"winhotkeyctl/internal/report"
	"winhotkeyctl/internal/snapshot"
)

type App struct {
	ready   chan struct{}
	ctx     context.Context
	initErr error
	dataDir string
	store   reg.RegistryStore
	engine  *engine.Engine
}

func newApp() *App { return &App{ready: make(chan struct{})} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	defer close(a.ready)
	a.initErr = a.initialise()
}

func (a *App) initialise() error {
	if err := platform.ValidateRelaunch(os.Args[1:]); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exeDir := filepath.Dir(exe)
	mods, err := catalog.Load(filepath.Join(exeDir, "mods"))
	if err != nil {
		return err
	}
	a.dataDir, err = prepareDataDir(exeDir, os.Args[1:])
	if err != nil {
		return err
	}
	a.store = reg.Windows{}
	a.engine = engine.New(a.store, mods, a.dataDir)
	return nil
}

func (a *App) GetOverview() (model.Overview, error) {
	<-a.ready
	if a.initErr != nil {
		return model.Overview{}, a.initErr
	}
	return a.engine.Overview()
}

func (a *App) ScanShortcutStatus() (model.ShortcutScan, error) {
	<-a.ready
	if a.initErr != nil {
		return model.ShortcutScan{}, a.initErr
	}
	return a.engine.ScanShortcutStatus(), nil
}

func (a *App) lockChanges() (func(), error) {
	unlockUser, err := platform.LockUserData()
	if err != nil {
		return nil, err
	}
	unlockStorage, err := platform.LockStorage(a.dataDir)
	if err != nil {
		unlockUser()
		return nil, err
	}
	return func() {
		unlockStorage()
		unlockUser()
	}, nil
}

func lockFailure(err error) model.ActionResult {
	code := "operation_lock_failed"
	if platform.IsOperationBusy(err) {
		code = "operation_busy"
	}
	return model.ActionResult{Restarted: "none", Errors: []model.Notice{{Code: code, Detail: err.Error()}}}
}

func (a *App) ApplyMods(req model.ApplyRequest) (model.ActionResult, error) {
	<-a.ready
	if a.initErr != nil {
		return model.ActionResult{}, a.initErr
	}
	if !req.DryRun {
		release, err := a.lockChanges()
		if err != nil {
			return lockFailure(err), nil
		}
		defer release()
	}
	return a.engine.Apply(req), nil
}

func (a *App) ListSnapshots() ([]model.SnapshotSummary, error) {
	<-a.ready
	if a.initErr != nil {
		return nil, a.initErr
	}
	return a.engine.ListSnapshots()
}

func (a *App) UndoSnapshot(snapshotID string, restartExplorer bool) (model.ActionResult, error) {
	<-a.ready
	if a.initErr != nil {
		return model.ActionResult{}, a.initErr
	}
	release, err := a.lockChanges()
	if err != nil {
		return lockFailure(err), nil
	}
	defer release()
	return a.engine.Undo(snapshotID, restartExplorer), nil
}

func (a *App) ListJournal(limit int) ([]model.JournalEntry, error) {
	<-a.ready
	if a.initErr != nil {
		return nil, a.initErr
	}
	return a.engine.ListJournal(limit)
}

func (a *App) RunDoctor() ([]model.DoctorItem, error) {
	<-a.ready
	if a.initErr != nil {
		return []model.DoctorItem{{Name: "启动初始化", Status: "error", Detail: a.initErr.Error()}}, nil
	}
	items := doctor.Run(a.store, a.dataDir)
	_, issues, err := (snapshot.Store{Dir: filepath.Join(a.dataDir, "snapshots")}).Scan()
	if err != nil {
		items = append(items, model.DoctorItem{Name: "快照", Status: "error", Detail: err.Error()})
	}
	for _, issue := range issues {
		items = append(items, model.DoctorItem{Name: "已跳过无法读取的快照", Status: "warn", Detail: issue.Error()})
	}
	return items, nil
}

func (a *App) GenerateAndOpenReport(openBrowser bool) (string, error) {
	<-a.ready
	if a.initErr != nil {
		return "", a.initErr
	}
	overview, entries, err := a.engine.ReportData()
	if err != nil {
		return "", err
	}
	path := filepath.Join(a.dataDir, "report.html")
	if err := report.Write(path, overview, entries); err != nil {
		return "", err
	}
	if openBrowser {
		if err := platform.Open(path); err != nil {
			return "", fmt.Errorf("报告已保存到 %s，但无法打开: %w", path, err)
		}
	}
	return path, nil
}

func (a *App) OpenExternalURL(rawURL string) error {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.Contains(rawURL, `\`) || (u.Scheme != "https" && u.Scheme != "http") {
		return fmt.Errorf("仅支持有效的 HTTP/HTTPS 文档链接")
	}
	return platform.Open(u.String())
}

func (a *App) RestartAsAdmin() *model.Notice {
	<-a.ready
	if platform.IsAdmin() {
		return &model.Notice{Code: "already_admin"}
	}
	if err := platform.RestartAsAdmin(); err != nil {
		return &model.Notice{Code: "admin_restart_failed", Detail: err.Error()}
	}
	runtime.Quit(a.ctx)
	return nil
}
