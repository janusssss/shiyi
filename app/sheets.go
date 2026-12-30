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
	mobile.Sheet(a.taskOpen, mobile.SheetOptions{Detents: []float32{0.32}}, func() {
		ui.Column().Style(theme.Padded, s.Gap(10)).Children(func() {
			ui.Text("新待做").Style(theme.Headln)
			ui.TextInput(a.newTask).Placeholder("要做什么？一行就够").OnSubmit(a.addTask).Label("待做内容")
			ui.PrimaryButton("添加").OnClick(a.addTask)
		})
	})
	mobile.Sheet(a.planOpen, mobile.SheetOptions{Detents: []float32{0.38}}, func() {
		ui.Column().Style(theme.Padded, s.Gap(10)).Children(func() {
			ui.Text("新计划").Style(theme.Headln)
			ui.TextInput(a.newPlan).Placeholder("要做什么？").OnSubmit(a.addPlan).Label("计划内容")
			ui.Segmented(a.newCycle, "每天", "每周", "每月")
			ui.PrimaryButton("添加").OnClick(a.addPlan)
		})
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
