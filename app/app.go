// Package app 是拾遗的应用外壳与三个页面：待做、计划、设置。
package app

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"shiyi/store"
	"shiyi/theme"
)

// App holds the signals (state) and the window context.
type App struct {
	tab        *ui.Signal[int] // 0 待做, 1 计划, 2 设置
	search     *ui.Signal[string]
	sheetOpen  *ui.Signal[bool] // the item actions
	taskOpen   *ui.Signal[bool] // the new-task sheet
	planOpen   *ui.Signal[bool] // the new-plan sheet
	newTask    *ui.Signal[string]
	newPlan    *ui.Signal[string]
	newCycle   *ui.Signal[int]
	tasks      *ui.Signal[[]*store.Task]
	plans      *ui.Signal[[]*store.Plan]
	saveErr    *ui.Signal[string] // 非空 = 存盘失败，弹窗提示
	loadErr    *ui.Signal[string] // 非空 = 读档失败，弹窗提示
	actionID   int                // the row the action sheet acts on
	actionKind byte               // 't' task, 'p' plan
	nextID     int
	path       string
	ctx        *ui.Context
}

func NewApp() *App {
	tasks, plans, path, err := store.Load()
	if err != nil {
		slog.Error("Load failed", "err", err)
	}
	a := &App{
		tab:       ui.NewSignal(0),
		search:    ui.NewSignal(""),
		sheetOpen: ui.NewSignal(false),
		taskOpen:  ui.NewSignal(false),
		planOpen:  ui.NewSignal(false),
		newTask:   ui.NewSignal(""),
		newPlan:   ui.NewSignal(""),
		newCycle:  ui.NewSignal(0),
		tasks:     ui.NewSignalFunc(tasks, func(x, y []*store.Task) bool { return false }),
		plans:     ui.NewSignalFunc(plans, func(x, y []*store.Plan) bool { return false }),
		saveErr:   ui.NewSignal(""),
		loadErr:   ui.NewSignal(""),
		path:      path,
	}
	for _, t := range tasks {
		a.nextID = max(a.nextID, t.ID)
	}
	for _, p := range plans {
		a.nextID = max(a.nextID, p.ID)
	}
	a.resetPlans() // un-check what yesterday left checked
	if err != nil {
		a.loadErr.Set(err.Error()) // 窗口起来后弹窗告知；空列表继续用
	}
	return a
}

// View is the root: three panes over a bottom bar, plus the sheets.
func (a *App) View() {
	if a.ctx == nil {
		a.ctx = ui.Current()
		go a.watchCycles()
	}
	ui.Column().Style(theme.Page).Children(func() {
		a.pane(0, a.taskPane)
		a.pane(1, a.planPane)
		a.pane(2, a.settingsPane)
		mobile.BottomBar(a.tab, theme.Tabs...)
		a.sheets()
	})
}

// pane shows v when its tab is on, and keeps its state otherwise.
func (a *App) pane(i int, v func()) {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Hidden(func() bool { return a.tab.Get() != i }).Children(v)
}

func (a *App) save() {
	if err := store.Save(a.path, a.tasks.Peek(), a.plans.Peek()); err != nil {
		slog.Error("Save failed", "err", err)
		a.saveErr.Set(err.Error())
	}
}
