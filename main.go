// 拾遗 (shiyi) — 待做事项与固定计划，MyGo 原生 UI，一套 Go 代码出桌面版和
// 安卓 APK。待做一行一条；固定计划按每天/每周/每月分组，过了周期自动把
// 勾选归零。数据是 JSON，存在用户的配置目录。
//
//	go run .    # desktop preview
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

// ---------- data ----------

// task is a to-do: one line of text, done or not.
type task struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
	done *ui.Signal[bool]
}

func (t *task) sig() *ui.Signal[bool] {
	if t.done == nil {
		t.done = ui.NewSignal(t.Done)
	}
	return t.done
}

// plan is a recurring commitment: its Done lives within one Period.
type plan struct {
	ID     int    `json:"id"`
	Text   string `json:"text"`
	Cycle  int    `json:"cycle"` // 0 每天, 1 每周, 2 每月
	Done   bool   `json:"done"`
	Period string `json:"period"` // the cycle the Done belongs to
	done   *ui.Signal[bool]
}

func (p *plan) sig() *ui.Signal[bool] {
	if p.done == nil {
		p.done = ui.NewSignal(p.Done)
	}
	return p.done
}

type saved struct {
	Tasks []*task `json:"tasks"`
	Plans []*plan `json:"plans"`
}

// periodKey names the cycle a moment is in: a day, an ISO week, or a month.
// A plan's Done counts only inside the period it was checked in.
func periodKey(cycle int, t time.Time) string {
	switch cycle {
	case 1:
		y, w := t.ISOWeek()
		return fmt.Sprintf("%d-W%02d", y, w)
	case 2:
		return t.Format("2006-01")
	default:
		return t.Format("2006-01-02")
	}
}

// ---------- app ----------

type app struct {
	tab       *ui.Signal[int] // 0 待做, 1 计划, 2 设置
	search    *ui.Signal[string]
	sheetOpen *ui.Signal[bool] // the item actions
	taskOpen  *ui.Signal[bool] // the new-task sheet
	planOpen  *ui.Signal[bool] // the new-plan sheet
	newTask   *ui.Signal[string]
	newPlan   *ui.Signal[string]
	newCycle  *ui.Signal[int]
	tasks     *ui.Signal[[]*task]
	plans     *ui.Signal[[]*plan]
	actionID   int  // the row the action sheet acts on
	actionKind byte // 't' task, 'p' plan
	nextID     int
	path       string
	ctx        *ui.Context
}

// ---------- styles ----------

var (
	page   = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	muted  = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	padded = s.Of(s.Padding(12, 16), s.Width(s.Fill))
	headln = s.Of(s.FontSize(17), s.FontWeight(s.Bold))
	rowSt  = s.Of(s.Gap(12), s.Align(s.Center), s.Padding(2, 16), s.Width(s.Fill))
	textGr = s.Of(s.Grow(1), s.MinWidth(0))
	doneTx = s.Of(s.TextColor(s.Palette.TextMuted), s.Strikethrough(true))
)

// ---------- tabs and icons ----------

func icon(path func(p *ui.Path, r ui.Rect)) func(p *ui.Painter, r ui.Rect, color s.Color) {
	return func(p *ui.Painter, r ui.Rect, color s.Color) {
		var l ui.Path
		path(&l, r)
		p.StrokePath(&l, 2, color)
	}
}

var tabs = []mobile.BarButton{
	{Label: "待做", Icon: icon(func(p *ui.Path, r ui.Rect) {
		p.MoveTo(r.X+4, r.Y+4).LineTo(r.X+20, r.Y+4).LineTo(r.X+20, r.Y+20).LineTo(r.X+4, r.Y+20).Close()
		p.MoveTo(r.X+8, r.Y+12).LineTo(r.X+11, r.Y+15).LineTo(r.X+17, r.Y+8)
	})},
	{Label: "计划", Icon: icon(func(p *ui.Path, r ui.Rect) {
		p.MoveTo(r.X+4, r.Y+6).LineTo(r.X+20, r.Y+6).LineTo(r.X+20, r.Y+21).LineTo(r.X+4, r.Y+21).Close()
		p.MoveTo(r.X+8, r.Y+2).LineTo(r.X+8, r.Y+7)
		p.MoveTo(r.X+16, r.Y+2).LineTo(r.X+16, r.Y+7)
		p.MoveTo(r.X+7, r.Y+13).LineTo(r.X+17, r.Y+13)
	})},
	{Label: "设置", Icon: icon(func(p *ui.Path, r ui.Rect) {
		p.MoveTo(r.X+3, r.Y+6).LineTo(r.X+21, r.Y+6)
		p.MoveTo(r.X+3, r.Y+12).LineTo(r.X+21, r.Y+12)
		p.MoveTo(r.X+3, r.Y+18).LineTo(r.X+21, r.Y+18)
		p.Circle(r.X+8, r.Y+6, 2.4)
		p.Circle(r.X+15, r.Y+12, 2.4)
		p.Circle(r.X+6, r.Y+18, 2.4)
	})},
}

func plusIcon(p *ui.Painter, r ui.Rect, color s.Color) {
	var l ui.Path
	l.MoveTo(r.X+12, r.Y+5).LineTo(r.X+12, r.Y+19)
	l.MoveTo(r.X+5, r.Y+12).LineTo(r.X+19, r.Y+12)
	p.StrokePath(&l, 2.2, color)
}

// ---------- the root view ----------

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

// ---------- the to-dos ----------

func (a *app) taskPane() {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			mobile.TopBar(mobile.TopBarOptions{
				Title: "待做",
				Trailing: func() {
					ui.Button("新建").Label("新待做").OnClick(func() { a.taskOpen.Set(true) })
				},
			})
			ui.Box().Style(s.Padding(8, 12)).Children(func() {
				ui.TextInput(a.search).Search().Placeholder("搜索待做…").Label("搜索待做")
			})
			items := ui.NewMemoFunc(a.taskItems, func(x, y []*task) bool { return slices.Equal(x, y) })
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
						ui.Text("没有匹配的待做").Style(s.Of(muted, s.Padding(20, 16)))
					})
					ui.For(items, func(t *task) int { return t.ID }, a.taskRow)
				})
			})
		})
		mobile.FloatingButton("新待做", plusIcon).
			Style(s.Position(s.Absolute), s.Right(16), s.Bottom(20)).OnClick(func() { a.taskOpen.Set(true) })
	})
}

func (a *app) taskItems() []*task {
	q := strings.ToLower(strings.TrimSpace(a.search.Get()))
	var out []*task
	for _, t := range a.tasks.Get() {
		if q == "" || strings.Contains(strings.ToLower(t.Text), q) {
			out = append(out, t)
		}
	}
	return out
}

func (a *app) taskRow(t *task) {
	ui.Row().Style(rowSt).Children(func() {
		ui.Checkbox(t.sig(), "")
		ui.Text(t.Text).Style(s.Dynamic(func() s.Attr {
			if t.sig().Get() {
				return s.Of(textGr, doneTx)
			}
			return textGr
		}))
		ui.Button("⋯").Label("更多操作").OnClick(func() {
			a.actionID, a.actionKind = t.ID, 't'
			a.sheetOpen.Set(true)
		})
	})
	ui.Watch(t.sig().Get, func(_, cur bool) {
		t.Done = cur
		a.save()
	})
}

func (a *app) addTask() {
	txt := strings.TrimSpace(a.newTask.Peek())
	if txt == "" {
		return
	}
	a.nextID++
	t := &task{ID: a.nextID, Text: txt}
	t.sig()
	a.tasks.Set(append([]*task{t}, a.tasks.Peek()...))
	a.newTask.Set("")
	a.taskOpen.Set(false)
	a.save()
}

// ---------- the recurring plans ----------

func (a *app) planPane() {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			mobile.TopBar(mobile.TopBarOptions{
				Title: "固定计划",
				Trailing: func() {
					ui.Button("新建").Label("新计划").OnClick(func() { a.planOpen.Set(true) })
				},
			})
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Column().Style(s.Of(s.Padding(12, 0), s.Width(s.Fill)), s.Gap(10)).Children(func() {
					a.planGroup("每天", 0)
					a.planGroup("每周", 1)
					a.planGroup("每月", 2)
				})
			})
		})
		mobile.FloatingButton("新计划", plusIcon).
			Style(s.Position(s.Absolute), s.Right(16), s.Bottom(20)).OnClick(func() { a.planOpen.Set(true) })
	})
}

func (a *app) planGroup(label string, cycle int) {
	ui.Dynamic(func() {
		var rows []*plan
		for _, p := range a.plans.Get() {
			if p.Cycle == cycle {
				rows = append(rows, p)
			}
		}
		done := 0
		for _, p := range rows {
			if p.sig().Get() {
				done++
			}
		}
		ui.Untrack(func() struct{} {
			header := label
			if len(rows) > 0 {
				header = fmt.Sprintf("%s · %d/%d", label, done, len(rows))
			}
			mobile.Section(header, func() {
				if len(rows) == 0 {
					ui.Text("—").Style(muted)
					return
				}
				for _, p := range rows {
					a.planRow(p)
				}
			})
			return struct{}{}
		})
	})
}

func (a *app) planRow(p *plan) {
	ui.Row().Style(rowSt).Children(func() {
		ui.Checkbox(p.sig(), "")
		ui.Text(p.Text).Style(s.Dynamic(func() s.Attr {
			if p.sig().Get() {
				return s.Of(textGr, doneTx)
			}
			return textGr
		}))
		ui.Button("⋯").Label("更多操作").OnClick(func() {
			a.actionID, a.actionKind = p.ID, 'p'
			a.sheetOpen.Set(true)
		})
	})
	ui.Watch(p.sig().Get, func(_, cur bool) {
		p.Done = cur
		p.Period = periodKey(p.Cycle, time.Now())
		a.save()
	})
}

func (a *app) addPlan() {
	txt := strings.TrimSpace(a.newPlan.Peek())
	if txt == "" {
		return
	}
	a.nextID++
	p := &plan{ID: a.nextID, Text: txt, Cycle: a.newCycle.Peek()}
	p.sig()
	a.plans.Set(append([]*plan{p}, a.plans.Peek()...))
	a.newPlan.Set("")
	a.planOpen.Set(false)
	a.save()
}

// resetPlans un-checks plans whose Done belongs to a period that is over.
// Run on load, when a period turns over while the app runs, and never
// anywhere else.
func (a *app) resetPlans() {
	now := time.Now()
	changed := false
	for _, p := range a.plans.Peek() {
		k := periodKey(p.Cycle, now)
		if p.Done && p.Period != k {
			p.Done = false
			p.Period = k
			if p.done != nil {
				p.done.Set(false)
			}
			changed = true
		}
	}
	if changed {
		a.save()
	}
}

// watchCycles turns the day, the ISO week or the month while the app runs,
// and resets the plans of the cycle that just ended.
func (a *app) watchCycles() {
	now := time.Now()
	last := [3]string{periodKey(0, now), periodKey(1, now), periodKey(2, now)}
	for {
		time.Sleep(time.Minute)
		now = time.Now()
		changed := false
		for i := 0; i < 3; i++ {
			if k := periodKey(i, now); k != last[i] {
				last[i] = k
				changed = true
			}
		}
		if changed {
			a.ctx.Post(func() { a.resetPlans() })
		}
	}
}

// ---------- settings ----------

func (a *app) settingsPane() {
	now := time.Now()
	_, w := now.ISOWeek()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{Title: "设置"})
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Of(s.Padding(12, 0), s.Width(s.Fill)), s.Gap(10)).Children(func() {
				mobile.Section("关于", func() {
					mobile.ListRow(mobile.RowOptions{Title: "拾遗", Subtitle: "v0.2 · 待做与固定计划"})
					mobile.ListRow(mobile.RowOptions{Title: "数据文件", Subtitle: a.dataPath()})
				})
				mobile.Section("统计", func() {
					ui.Dynamic(func() {
						ts, td := 0, 0
						for _, t := range a.tasks.Get() {
							ts++
							if t.sig().Get() {
								td++
							}
						}
						ps, pd := 0, 0
						for _, p := range a.plans.Get() {
							ps++
							if p.sig().Get() {
								pd++
							}
						}
						ui.Untrack(func() struct{} {
							mobile.ListRow(mobile.RowOptions{
								Title: fmt.Sprintf("待做 %d 条，完成 %d", ts, td),
							})
							mobile.ListRow(mobile.RowOptions{
								Title: fmt.Sprintf("计划 %d 项，本周期完成 %d", ps, pd),
							})
							return struct{}{}
						})
					})
				})
				mobile.Section("周期", func() {
					mobile.ListRow(mobile.RowOptions{
						Title:    "今天 " + periodKey(0, now),
						Subtitle: "每天计划在次日 0 点归零",
					})
					mobile.ListRow(mobile.RowOptions{
						Title:    fmt.Sprintf("本周 第 %d 周", w),
						Subtitle: "每周计划在周一 0 点归零",
					})
					mobile.ListRow(mobile.RowOptions{
						Title:    "本月 " + periodKey(2, now),
						Subtitle: "每月计划在 1 号 0 点归零",
					})
				})
				mobile.Section("说明", func() {
					mobile.ListRow(mobile.RowOptions{
						Title:    "桌面预览版",
						Subtitle: "同一套代码：go tool mygo build -platform android 出 APK",
					})
				})
			})
		})
	})
}

func (a *app) dataPath() string {
	if a.path == "" {
		return "（无本地存储）"
	}
	return a.path
}

// ---------- sheets ----------

func (a *app) sheets() {
	mobile.ActionSheet(a.sheetOpen, mobile.ActionSheetOptions{
		Title: "这条记录", Message: "要做什么？", Cancel: "取消",
	},
		mobile.Action{Label: "复制文本", OnTap: a.copyItem},
		mobile.Action{Label: "删除", Destructive: true, OnTap: a.deleteItem},
	)
	mobile.Sheet(a.taskOpen, mobile.SheetOptions{Detents: []float32{0.32}}, func() {
		ui.Column().Style(padded, s.Gap(10)).Children(func() {
			ui.Text("新待做").Style(headln)
			ui.TextInput(a.newTask).Placeholder("要做什么？一行就够").OnSubmit(a.addTask).Label("待做内容")
			ui.PrimaryButton("添加").OnClick(a.addTask)
		})
	})
	mobile.Sheet(a.planOpen, mobile.SheetOptions{Detents: []float32{0.38}}, func() {
		ui.Column().Style(padded, s.Gap(10)).Children(func() {
			ui.Text("新计划").Style(headln)
			ui.TextInput(a.newPlan).Placeholder("要做什么？").OnSubmit(a.addPlan).Label("计划内容")
			ui.Segmented(a.newCycle, "每天", "每周", "每月")
			ui.PrimaryButton("添加").OnClick(a.addPlan)
		})
	})
}

func (a *app) itemText() string {
	if a.actionKind == 'p' {
		for _, p := range a.plans.Peek() {
			if p.ID == a.actionID {
				return p.Text
			}
		}
		return ""
	}
	for _, t := range a.tasks.Peek() {
		if t.ID == a.actionID {
			return t.Text
		}
	}
	return ""
}

func (a *app) copyItem() {
	c := ui.Current()
	c.Clipboard().SetText(a.itemText())
}

func (a *app) deleteItem() {
	if a.actionKind == 'p' {
		var keep []*plan
		for _, p := range a.plans.Peek() {
			if p.ID != a.actionID {
				keep = append(keep, p)
			}
		}
		a.plans.Set(keep)
	} else {
		var keep []*task
		for _, t := range a.tasks.Peek() {
			if t.ID != a.actionID {
				keep = append(keep, t)
			}
		}
		a.tasks.Set(keep)
	}
	a.save()
}

// ---------- load and save ----------

func load() *app {
	var sv saved
	path := ""
	if dir, err := os.UserConfigDir(); err == nil {
		path = filepath.Join(dir, "Shiyi", "data.json")
		if b, err := os.ReadFile(path); err == nil {
			json.Unmarshal(b, &sv)
		}
	}
	if len(sv.Tasks) == 0 && len(sv.Plans) == 0 {
		sv = seed()
	}
	a := &app{
		tab:       ui.NewSignal(0),
		search:    ui.NewSignal(""),
		sheetOpen: ui.NewSignal(false),
		taskOpen:  ui.NewSignal(false),
		planOpen:  ui.NewSignal(false),
		newTask:   ui.NewSignal(""),
		newPlan:   ui.NewSignal(""),
		newCycle:  ui.NewSignal(0),
		tasks:     ui.NewSignalFunc(sv.Tasks, func(x, y []*task) bool { return false }),
		plans:     ui.NewSignalFunc(sv.Plans, func(x, y []*plan) bool { return false }),
		path:      path,
	}
	for _, t := range sv.Tasks {
		a.nextID = max(a.nextID, t.ID)
	}
	for _, p := range sv.Plans {
		a.nextID = max(a.nextID, p.ID)
	}
	a.resetPlans() // un-check what yesterday left checked
	return a
}

func (a *app) save() {
	if a.path == "" {
		return
	}
	sv := saved{Tasks: a.tasks.Peek(), Plans: a.plans.Peek()}
	b, err := json.MarshalIndent(sv, "", "  ")
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(a.path), 0o755) == nil {
		if os.WriteFile(a.path+".tmp", b, 0o644) == nil {
			os.Rename(a.path+".tmp", a.path)
		}
	}
}

func seed() saved {
	now := time.Now()
	return saved{
		Tasks: []*task{
			{ID: 1, Text: "EasyTier 迁移动工（元旦）"},
			{ID: 2, Text: "繁体字头数据导出"},
			{ID: 3, Text: "查字历史交互稿"},
			{ID: 4, Text: "买猫粮（楼下橘猫）", Done: true},
		},
		Plans: []*plan{
			{ID: 5, Text: "给橘猫添粮换水", Cycle: 0},
			{ID: 6, Text: "仓颉粤拼 20 字打卡", Cycle: 0, Done: true, Period: periodKey(0, now)},
			{ID: 7, Text: "小程序数据备份", Cycle: 1},
			{ID: 8, Text: "服务器安全更新", Cycle: 1, Done: true, Period: periodKey(1, now)},
			{ID: 9, Text: "VPS 流量对账", Cycle: 2},
			{ID: 10, Text: "交房租", Cycle: 2},
		},
	}
}

// ---------- main ----------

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
