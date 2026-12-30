package main

// 待做页：搜索 + 列表 + 新建弹层入口（FAB）。

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

func (a *app) taskPane() {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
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
