package app

// 计划页：每天/每周/每月分组；跨周期自动归零（打开时重置 + 每分钟探测）。

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"shiyi/store"
	"shiyi/theme"
)

func (a *App) planPane() {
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
		mobile.FloatingButton("新计划", theme.PlusIcon).
			Style(s.Position(s.Absolute), s.Right(16), s.Bottom(20)).OnClick(func() { a.planOpen.Set(true) })
	})
}

func (a *App) planGroup(label string, cycle int) {
	ui.Dynamic(func() {
		var rows []*store.Plan
		for _, p := range a.plans.Get() {
			if p.Cycle == cycle {
				rows = append(rows, p)
			}
		}
		done := 0
		for _, p := range rows {
			if p.Sig().Get() {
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
					ui.Text("—").Style(theme.Muted)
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

func (a *App) planRow(p *store.Plan) {
	ui.Row().Style(theme.RowSt).Children(func() {
		ui.Checkbox(p.Sig(), "")
		ui.Text(p.Text).Style(s.Dynamic(func() s.Attr {
			if p.Sig().Get() {
				return s.Of(theme.TextGr, theme.DoneTx)
			}
			return theme.TextGr
		}))
		ui.Button("⋯").Label("更多操作").OnClick(func() {
			a.actionID, a.actionKind = p.ID, 'p'
			a.sheetOpen.Set(true)
		})
	})
	ui.Watch(p.Sig().Get, func(cur, _ bool) { // apply(v, prev)：第一参数才是新值
		was := p.Done
		p.Done = cur
		p.Period = store.PeriodKey(p.Cycle, time.Now())
		if cur != was { // 值真变了才写盘，首跑不写
			a.save()
		}
	})
}

func (a *App) addPlan() {
	txt := strings.TrimSpace(a.newPlan.Peek())
	if txt == "" {
		return
	}
	a.nextID++
	p := &store.Plan{ID: a.nextID, Text: txt, Cycle: a.newCycle.Peek()}
	p.Sig()
	a.plans.Set(append([]*store.Plan{p}, a.plans.Peek()...))
	a.newPlan.Set("")
	a.planOpen.Set(false)
	a.save()
}

// resetPlans un-checks plans whose Done belongs to a period that is over.
// Run on load, when a period turns over while the app runs, and never
// anywhere else.
func (a *App) resetPlans() {
	now := time.Now()
	changed := false
	for _, p := range a.plans.Peek() {
		k := store.PeriodKey(p.Cycle, now)
		if p.Done && p.Period != k {
			p.Done = false
			p.Period = k
			p.Sig().Set(false)
			changed = true
		}
	}
	if changed {
		a.save()
	}
}

// watchCycles turns the day, the ISO week or the month while the app runs,
// and resets the plans of the cycle that just ended.
func (a *App) watchCycles() {
	now := time.Now()
	last := [3]string{store.PeriodKey(0, now), store.PeriodKey(1, now), store.PeriodKey(2, now)}
	for {
		time.Sleep(time.Minute)
		now = time.Now()
		changed := false
		for i := 0; i < 3; i++ {
			if k := store.PeriodKey(i, now); k != last[i] {
				last[i] = k
				changed = true
			}
		}
		if changed {
			a.ctx.Post(func() { a.resetPlans() })
		}
	}
}
