// Package store 是拾遗的数据模型与本地存取：task、plan、周期标记，以及
// data.json 的读写。纯数据，不含 UI。
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
)

// ---------- models ----------

// Task is a to-do: one line of text, done or not.
type Task struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
	done *ui.Signal[bool]
}

// Sig returns the row's checked state as a signal, built on first use.
func (t *Task) Sig() *ui.Signal[bool] {
	if t.done == nil {
		t.done = ui.NewSignal(t.Done)
	}
	return t.done
}

// Plan is a recurring commitment: its Done lives within one Period.
type Plan struct {
	ID     int    `json:"id"`
	Text   string `json:"text"`
	Cycle  int    `json:"cycle"` // 0 每天, 1 每周, 2 每月
	Done   bool   `json:"done"`
	Period string `json:"period"` // the cycle the Done belongs to
	done   *ui.Signal[bool]
}

// Sig returns the row's checked state as a signal, built on first use.
func (p *Plan) Sig() *ui.Signal[bool] {
	if p.done == nil {
		p.done = ui.NewSignal(p.Done)
	}
	return p.done
}

// PeriodKey names the cycle a moment is in: a day, an ISO week, or a month.
// A plan's Done counts only inside the period it was checked in.
func PeriodKey(cycle int, t time.Time) string {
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

type saved struct {
	Tasks []*Task `json:"tasks"`
	Plans []*Plan `json:"plans"`
}

// Load reads the data file, seeding a first-run copy when it is empty. The
// third return is the file's path, "" when there is no local storage.
func Load() (tasks []*Task, plans []*Plan, path string) {
	var sv saved
	if dir, err := os.UserConfigDir(); err == nil {
		path = filepath.Join(dir, "Shiyi", "data.json")
		if b, err := os.ReadFile(path); err == nil {
			json.Unmarshal(b, &sv)
		}
	}
	if len(sv.Tasks) == 0 && len(sv.Plans) == 0 {
		sv = seed()
	}
	return sv.Tasks, sv.Plans, path
}

// Save writes the data file atomically, to the temp file first.
func Save(path string, tasks []*Task, plans []*Plan) {
	if path == "" {
		return
	}
	b, err := json.MarshalIndent(saved{tasks, plans}, "", "  ")
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(path), 0o755) == nil {
		if os.WriteFile(path+".tmp", b, 0o644) == nil {
			os.Rename(path+".tmp", path)
		}
	}
}

func seed() saved {
	now := time.Now()
	return saved{
		Tasks: []*Task{
			{ID: 1, Text: "EasyTier 迁移动工（元旦）"},
			{ID: 2, Text: "繁体字头数据导出"},
			{ID: 3, Text: "查字历史交互稿"},
			{ID: 4, Text: "买猫粮（楼下橘猫）", Done: true},
		},
		Plans: []*Plan{
			{ID: 5, Text: "给橘猫添粮换水", Cycle: 0},
			{ID: 6, Text: "仓颉粤拼 20 字打卡", Cycle: 0, Done: true, Period: PeriodKey(0, now)},
			{ID: 7, Text: "小程序数据备份", Cycle: 1},
			{ID: 8, Text: "服务器安全更新", Cycle: 1, Done: true, Period: PeriodKey(1, now)},
			{ID: 9, Text: "VPS 流量对账", Cycle: 2},
			{ID: 10, Text: "交房租", Cycle: 2},
		},
	}
}
