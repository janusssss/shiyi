package app

// 待做页：搜索 + 列表 + 新建弹层入口（FAB）。

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"shiyi/store"
	"shiyi/theme"
)

func (a *App) taskPane() {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Padding(8, 12)).Children(func() {
				ui.TextInput(a.search).Search().Placeholder("搜索待做…").Label("搜索待做")
			})
			items := ui.NewMemoFunc(a.taskItems, func(x, y []*store.Task) bool { return slices.Equal(x, y) })
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
						ui.Text("没有匹配的待做").Style(s.Of(theme.Muted, s.Padding(20, 16)))
					})
					ui.For(items, func(t *store.Task) int { return t.ID }, a.taskRow)
				})
			})
		})
		mobile.FloatingButton("新待做", theme.PlusIcon).
			Style(s.Position(s.Absolute), s.Right(16), s.Bottom(20)).OnClick(func() { a.taskOpen.Set(true) })
	})
}

func (a *App) taskItems() []*store.Task {
	q := strings.ToLower(strings.TrimSpace(a.search.Get()))
	var out []*store.Task
	for _, t := range a.tasks.Get() {
		if q == "" || strings.Contains(strings.ToLower(t.Text), q) {
			out = append(out, t)
		}
	}
	return out
}

func (a *App) taskRow(t *store.Task) {
	ui.Row().Style(theme.RowSt).Children(func() {
		ui.Checkbox(t.Sig(), "")
		ui.Text(t.Text).Style(s.Dynamic(func() s.Attr {
			if t.Sig().Get() {
				return s.Of(theme.TextGr, theme.DoneTx)
			}
			return theme.TextGr
		}))
		ui.Button("⋯").Label("更多操作").OnClick(func() {
			a.actionID, a.actionKind = t.ID, 't'
			a.sheetOpen.Set(true)
		})
	})
	ui.Watch(t.Sig().Get, func(cur, _ bool) { // apply(v, prev)：第一参数才是新值
		was := t.Done
		t.Done = cur
		// 勾选即时沉底：重排后序有变才通知。Watch 注册即首跑，
		// 首跑时序已对，不触发，循环断在这里。
		ts := a.tasks.Peek()
		before := slices.Clone(ts)
		store.SortTasks(ts)
		if !slices.Equal(ts, before) {
			a.tasks.Set(ts)
		}
		if cur != was { // 值真变了才写盘，首跑不写
			a.save()
		}
	})
}

func (a *App) addTask() {
	txt := strings.TrimSpace(a.newTask.Peek())
	if txt == "" {
		return
	}
	a.nextID++
	t := &store.Task{ID: a.nextID, Text: txt, Created: time.Now()}
	t.Sig()
	a.tasks.Set(append([]*store.Task{t}, a.tasks.Peek()...))
	a.newTask.Set("")
	a.taskOpen.Set(false)
	a.save()
}
