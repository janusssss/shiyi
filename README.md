# 拾遗 (shiyi)

待做事项 + 固定计划 app。MyGo 框架，一套 Go 代码出桌面版和安卓 APK。

- 原生 UI（`ui` + `ui/mobile` 包，安卓走 OpenGL ES），无 webview、无 cgo
- 存储：JSON 本地文件（`~/.config/Shiyi/data.json`）
- 三页：
  - **待做**：一行一条，搜索 / 勾选 / 长按菜单删除
  - **计划**：每天 / 每周 / 每月分组，组头显示进度 n/n；过了周期自动归零（每天次日 0 点、每周一 0 点、每月 1 号 0 点）
  - **设置**：统计、周期说明

原型图：`docs/prototype.md` / `docs/prototype.png`（v0.1，备忘录版）

## 运行

```sh
go run .                                   # 桌面预览
go tool mygo build -platform android     # APK / AAB
```

源码布局：`main.go` 入口，`store` 数据与存取，`theme` 样式与图标，`app` 应用与页面。
