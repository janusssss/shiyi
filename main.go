// 拾遗 (shiyi) — 待做事项与固定计划，MyGo 原生 UI，一套 Go 代码出桌面版和
// 安卓 APK。待做一行一条；固定计划按每天/每周/每月分组，过了周期自动把
// 勾选归零。数据是 JSON，存在用户的配置目录。
//
// 布局：main.go 入口，store 数据与存取，theme 样式与图标，app
// 应用与页面。
package main

import (
	"log"
	"shiyi/app"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	a := app.NewApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:    "拾遗",
			Width:    400,
			Height:   860,
			MinWidth: 320, MinHeight: 560,
			StateKey: "shiyi",
			Content:  ui.View(a.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
