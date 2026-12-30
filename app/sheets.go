package app

// 弹层：条目操作（复制/删除）、新待做、新计划。

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"shiyi/store"
	"shiyi/theme"
)

func (a *App) sheets() {
	mobile.ActionSheet(a.sheetOpen, mobile.ActionSheetOptions{
		Title: "这条记录", Message: "要做什么？", Cancel: "取消",
	},
		mobile.Action{Label: "复制文本", OnTap: a.copyItem},
		mobile.Action{Label: "删除", Destructive: true, OnTap: a.deleteItem},
	)
	ui.DialogFor(a.saveErr, func(msg string, panel ui.Element) {
		ui.Text("保存失败").Style(theme.Headln)
		ui.Text(msg).Style(theme.Muted)
		ui.PrimaryButton("知道了").OnClick(func() { a.saveErr.Set("") })
	})
	ui.DialogFor(a.loadErr, func(msg string, panel ui.Element) {
		ui.Text("读取失败").Style(theme.Headln)
		ui.Text(msg).Style(theme.Muted)
		ui.PrimaryButton("知道了").OnClick(func() { a.loadErr.Set("") })
	})
	safe := ui.Current().SafeArea()
	topPanel := s.Of(s.Background(s.Palette.Background), s.Radius(0, 0, 16, 16),
		s.Width(s.Fill), s.Gap(10),
		s.Dynamic(func() s.Attr {
			// 顶部让出状态栏；桌面为 0，真机自动避开
			return s.Padding(12+safe.Get().Top, 16, 12, 16)
		}))
	ui.DialogBase(a.taskOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Justify(s.Start), s.Background(s.RGBA(0, 0, 0, 0.3)))
		panel.Style(topPanel)
		ui.Text("新待做").Style(theme.Headln)
		ui.TextInput(a.newTask).Placeholder("要做什么？一行就够").OnSubmit(a.addTask).Label("待做内容")
		ui.PrimaryButton("添加").OnClick(a.addTask)
	})
	ui.DialogBase(a.planOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Justify(s.Start), s.Background(s.RGBA(0, 0, 0, 0.3)))
		panel.Style(topPanel)
		ui.Text("新计划").Style(theme.Headln)
		ui.TextInput(a.newPlan).Placeholder("要做什么？").OnSubmit(a.addPlan).Label("计划内容")
		ui.Segmented(a.newCycle, "每天", "每周", "每月")
		ui.PrimaryButton("添加").OnClick(a.addPlan)
	})
}

func (a *App) itemText() string {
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

func (a *App) copyItem() {
	c := ui.Current()
	c.Clipboard().SetText(a.itemText())
}

func (a *App) deleteItem() {
	if a.actionKind == 'p' {
		var keep []*store.Plan
		for _, p := range a.plans.Peek() {
			if p.ID != a.actionID {
				keep = append(keep, p)
			}
		}
		a.plans.Set(keep)
	} else {
		var keep []*store.Task
		for _, t := range a.tasks.Peek() {
			if t.ID != a.actionID {
				keep = append(keep, t)
			}
		}
		a.tasks.Set(keep)
	}
	a.save()
}
