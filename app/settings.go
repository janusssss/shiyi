package app

// 设置页：关于、统计、周期说明。

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"shiyi/store"
)

func (a *App) settingsPane() {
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
							if t.Sig().Get() {
								td++
							}
						}
						ps, pd := 0, 0
						for _, p := range a.plans.Get() {
							ps++
							if p.Sig().Get() {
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
						Title:    "今天 " + store.PeriodKey(0, now),
						Subtitle: "每天计划在次日 0 点归零",
					})
					mobile.ListRow(mobile.RowOptions{
						Title:    fmt.Sprintf("本周 第 %d 周", w),
						Subtitle: "每周计划在周一 0 点归零",
					})
					mobile.ListRow(mobile.RowOptions{
						Title:    "本月 " + store.PeriodKey(2, now),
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

func (a *App) dataPath() string {
	if a.path == "" {
		return "（无本地存储）"
	}
	return a.path
}
