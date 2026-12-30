// Package store 是拾遗的数据模型与本地存取：task、plan、周期标记，以及
// data.json 的读写。纯数据，不含 UI。
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// ---------- models ----------

// Task is a to-do: one line of text, done or not.
type Task struct {
	ID      int       `json:"id"`
	Text    string    `json:"text"`
	Done    bool      `json:"done"`
	Created time.Time `json:"created,omitzero"` // 旧档无此字段，零值
	done    *ui.Signal[bool]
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

// SortTasks puts the undone first, earliest first, the done behind.
func SortTasks(ts []*Task) {
	slices.SortStableFunc(ts, func(a, b *Task) int {
		if a.Done != b.Done {
			if a.Done {
				return 1
			}
			return -1
		}
		return a.Created.Compare(b.Created)
	})
}

// Load reads the data file. A missing file is a fresh start, no error;
// anything else that goes wrong is returned. The tasks come back sorted:
// undone first, earliest first, the done behind them.
func Load() (tasks []*Task, plans []*Plan, path string, err error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, nil, "", fmt.Errorf("find config dir: %w", err)
	}
	path = filepath.Join(dir, "Shiyi", "data.json")
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, path, nil // 首启动，空列表开始
	}
	if err != nil {
		return nil, nil, path, fmt.Errorf("read %s: %w", path, err)
	}
	var sv saved
	if err := json.Unmarshal(b, &sv); err != nil {
		return nil, nil, path, fmt.Errorf("parse %s: %w", path, err)
	}
	// 旧档零值时间天然靠前
	SortTasks(sv.Tasks)
	return sv.Tasks, sv.Plans, path, nil
}

// Save writes the data file atomically, to the temp file first.
func Save(path string, tasks []*Task, plans []*Plan) error {
	if path == "" {
		return nil
	}
	b, err := json.MarshalIndent(saved{tasks, plans}, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal data: %w", err)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("rename %s: %w", tmp, err)
	}
	return nil
}
