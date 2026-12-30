package main

// 计划页：每天/每周/每月分组；跨周期自动归零（打开时重置 + 每分钟探测）。

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

func (a *app) planPane() {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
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
