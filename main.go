// 拾遗 (shiyi) — 待做事项与固定计划，MyGo 原生 UI，一套 Go 代码出桌面版和
// 安卓 APK。待做一行一条；固定计划按每天/每周/每月分组，过了周期自动把
// 勾选归零。数据是 JSON，存在用户的配置目录。
//
//	go run .    # desktop preview
//
// 文件一览：main.go 入口与根视图，theme.go 样式与图标，data.go 数据模型
// 与存取，tasks.go 待做页，plans.go 计划页与周期归零，settings.go 设置页，
// sheets.go 弹层。
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

// app holds the signals (state) and the window context.
type app struct {
	tab        *ui.Signal[int] // 0 待做, 1 计划, 2 设置
	search     *ui.Signal[string]
	sheetOpen  *ui.Signal[bool] // the item actions
	taskOpen   *ui.Signal[bool] // the new-task sheet
	planOpen   *ui.Signal[bool] // the new-plan sheet
	newTask    *ui.Signal[string]
	newPlan    *ui.Signal[string]
	newCycle   *ui.Signal[int]
	tasks      *ui.Signal[[]*task]
	plans      *ui.Signal[[]*plan]
	actionID   int  // the row the action sheet acts on
	actionKind byte // 't' task, 'p' plan
	nextID     int
	path       string
	ctx        *ui.Context
}

// view is the root: three panes over a bottom bar, plus the sheets.
func (a *app) view() {
	if a.ctx == nil {
		a.ctx = ui.Current()
		go a.watchCycles()
	}
	ui.Column().Style(page).Children(func() {
		a.pane(0, a.taskPane)
		a.pane(1, a.planPane)
		a.pane(2, a.settingsPane)
		mobile.BottomBar(a.tab, tabs...)
		a.sheets()
	})
}

// pane shows v when its tab is on, and keeps its state otherwise.
func (a *app) pane(i int, v func()) {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Hidden(func() bool { return a.tab.Get() != i }).Children(v)
}

func main() {
	a := load()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:    "拾遗",
			Width:    400,
			Height:   860,
			MinWidth: 320, MinHeight: 560,
			StateKey: "shiyi",
			Content:  ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
