package main

// 数据模型与本地存取：task、plan、周期标记，以及 data.json 的读写。

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
)

// ---------- models ----------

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
