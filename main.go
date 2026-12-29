// 拾遗 (shiyi) — a memo app in MyGo native UI: a note list with search and
// pinning, an editor that saves as you type, and a to-do list, kept as JSON
// in the user's configuration directory. One codebase for the desktop
// preview and Android (go tool mygo build -platform android).
//
//	go run .    # desktop preview
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/egoist/mygo/ui/richtext"
)

// ---------- data ----------

type note struct {
	ID      int           `json:"id"`
	Title   string        `json:"title"`
	Body    richtext.Text `json:"body"`
	Pinned  bool          `json:"pinned"`
	Updated time.Time     `json:"updated"`
	doc     *richtext.Document
}

func (n *note) document() *richtext.Document {
	if n.doc == nil {
		n.doc = richtext.NewDocument(n.Body)
	}
	return n.doc
}

type todo struct {
	ID    int    `json:"id"`
	Text  string `json:"text"`
	Group int    `json:"group"` // 0 今天, 1 下周
	Done  bool   `json:"done"`
	done  *ui.Signal[bool]
}

func (t *todo) sig() *ui.Signal[bool] {
	if t.done == nil {
		t.done = ui.NewSignal(t.Done)
	}
	return t.done
}

type saved struct {
	Notes []*note `json:"notes"`
	Todos []*todo `json:"todos"`
}

// noteItem is one row of the list, rebuilt as the notes or the search change.
type noteItem struct {
	id      int
	title   string
	sub     string
	time    string
	pinned  bool
	updated time.Time
}

// ---------- app ----------

type app struct {
	tab       *ui.Signal[int] // 0 备忘录, 1 待办, 2 设置
	open      *ui.Signal[int] // the note being edited, 0 none
	search    *ui.Signal[string]
	editTitle *ui.Signal[string]
	editStats *ui.Signal[string]
	sheet     *ui.Signal[bool] // the note actions
	todoOpen  *ui.Signal[bool] // the new-todo sheet
	newTodo   *ui.Signal[string]
	newGroup  *ui.Signal[int]
	notes     *ui.Signal[[]*note]
	todos     *ui.Signal[[]*todo]
	actionID  int // the note the action sheet acts on
	nextID    int
	path      string
}

// ---------- styles ----------

var (
	page    = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	muted   = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	padded  = s.Of(s.Padding(12, 16), s.Width(s.Fill))
	headln  = s.Of(s.FontSize(17), s.FontWeight(s.Bold))
	badge   = s.Of(s.FontSize(11), s.TextColor(s.Palette.Accent),
		s.Background(s.Palette.Accent.Alpha(0.12)), s.Radius(4), s.Padding(1, 6))
	titleIn = s.Of(s.FontSize(19), s.FontWeight(s.Bold), s.Margin(4, 16))
	bodyIn  = s.Of(s.Grow(1), s.Width(s.Fill), s.Margin(4, 16))
	statsTx = s.Of(muted, s.Padding(0, 16))
	doneTx  = s.Of(s.TextColor(s.Palette.TextMuted), s.Strikethrough(true))
)

// ---------- tabs and icons ----------

func icon(path func(p *ui.Path, r ui.Rect)) func(p *ui.Painter, r ui.Rect, color s.Color) {
	return func(p *ui.Painter, r ui.Rect, color s.Color) {
		var l ui.Path
		path(&l, r)
		p.StrokePath(&l, 2, color)
	}
}

var tabs = []mobile.BarButton{
	{Label: "备忘录", Icon: icon(func(p *ui.Path, r ui.Rect) {
		p.MoveTo(r.X+6, r.Y+3).LineTo(r.X+18, r.Y+3).LineTo(r.X+18, r.Y+21).LineTo(r.X+6, r.Y+21).Close()
		p.MoveTo(r.X+9, r.Y+9).LineTo(r.X+15, r.Y+9)
		p.MoveTo(r.X+9, r.Y+13).LineTo(r.X+15, r.Y+13)
	})},
	{Label: "待办", Icon: icon(func(p *ui.Path, r ui.Rect) {
		p.MoveTo(r.X+4, r.Y+4).LineTo(r.X+20, r.Y+4).LineTo(r.X+20, r.Y+20).LineTo(r.X+4, r.Y+20).Close()
		p.MoveTo(r.X+8, r.Y+12).LineTo(r.X+11, r.Y+15).LineTo(r.X+17, r.Y+8)
	})},
	{Label: "设置", Icon: icon(func(p *ui.Path, r ui.Rect) {
		p.MoveTo(r.X+3, r.Y+6).LineTo(r.X+21, r.Y+6)
		p.MoveTo(r.X+3, r.Y+12).LineTo(r.X+21, r.Y+12)
		p.MoveTo(r.X+3, r.Y+18).LineTo(r.X+21, r.Y+18)
		p.Circle(r.X+8, r.Y+6, 2.4)
		p.Circle(r.X+15, r.Y+12, 2.4)
		p.Circle(r.X+6, r.Y+18, 2.4)
	})},
}

func plusIcon(p *ui.Painter, r ui.Rect, color s.Color) {
	var l ui.Path
	l.MoveTo(r.X+12, r.Y+5).LineTo(r.X+12, r.Y+19)
	l.MoveTo(r.X+5, r.Y+12).LineTo(r.X+19, r.Y+12)
	p.StrokePath(&l, 2.2, color)
}

// ---------- the root view ----------

func (a *app) view() {
	ui.Column().Style(page).Children(func() {
		ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Show(func() bool { return a.open.Get() > 0 }, a.editorPane)
			ui.Show(func() bool { return a.open.Get() == 0 }, func() {
				a.pane(0, a.notesPane)
				a.pane(1, a.todoPane)
				a.pane(2, a.settingsPane)
			})
		})
		ui.Show(func() bool { return a.open.Get() == 0 }, func() {
			mobile.BottomBar(a.tab, tabs...)
		})
		a.sheets()
	})
}

// pane shows v when its tab is on, and keeps its state otherwise.
func (a *app) pane(i int, v func()) {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Hidden(func() bool { return a.tab.Get() != i }).Children(v)
}

// ---------- the notes list ----------

func (a *app) notesPane() {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			mobile.TopBar(mobile.TopBarOptions{
				Title: "拾遗",
				Trailing: func() {
					ui.Button("新建").Label("新建备忘录").OnClick(func() { a.startEdit(a.newNote()) })
				},
			})
			ui.Box().Style(s.Padding(8, 12)).Children(func() {
				ui.TextInput(a.search).Search().Placeholder("搜索备忘录…").Label("搜索备忘录")
			})
			items := ui.NewMemoFunc(a.listItems, func(x, y []noteItem) bool { return slices.Equal(x, y) })
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
						ui.Text("没有匹配的备忘").Style(s.Of(muted, s.Padding(20, 16)))
					})
					ui.For(items, func(it noteItem) int { return it.id }, a.noteRow)
				})
			})
		})
		mobile.FloatingButton("新建备忘录", plusIcon).
			Style(s.Position(s.Absolute), s.Right(16), s.Bottom(20))
	})
}

func (a *app) listItems() []noteItem {
	q := strings.ToLower(strings.TrimSpace(a.search.Get()))
	var out []noteItem
	for _, n := range a.notes.Get() {
		if q != "" {
			hay := strings.ToLower(n.Title + "\n" + n.document().Text().PlainText())
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, noteItem{
			id: n.ID, title: n.Title, sub: previewOf(n),
			time: n.Updated.Format("01-02 15:04"), pinned: n.Pinned, updated: n.Updated,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].pinned != out[j].pinned {
			return out[i].pinned
		}
		return out[i].updated.After(out[j].updated)
	})
	return out
}

func previewOf(n *note) string {
	t := strings.Join(strings.Fields(n.document().Text().PlainText()), " ")
	if t == "" {
		return "（空）"
	}
	if r := []rune(t); len(r) > 42 {
		return string(r[:42]) + "…"
	}
	return t
}

func (a *app) noteRow(it noteItem) {
	title := it.title
	if title == "" {
		title = "（无标题）"
	}
	mobile.ListRow(mobile.RowOptions{
		Title:      title,
		Subtitle:   it.sub,
		Disclosure: true,
		Leading: func() {
			if it.pinned {
				ui.Text("置顶").Style(badge)
			}
		},
		Trailing: func() {
			ui.Text(it.time).Style(muted)
			ui.Button("⋯").Label("更多操作").Style(s.Margin(0, 0, 0, 8)).OnClick(func() {
				a.actionID = it.id
				a.sheet.Set(true)
			})
		},
	}).OnClick(func() { a.startEdit(a.noteByID(it.id)) })
}

// ---------- the editor ----------

func (a *app) editorPane() {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Dynamic(func() {
			n := a.noteByID(a.open.Get())
			if n == nil {
				return
			}
			ui.Untrack(func() struct{} { a.editorView(n); return struct{}{} })
		})
	})
}

func (a *app) editorView(n *note) {
	ui.Column().Style(page).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{
			Title:   "编辑",
			Leading: func() { ui.Button("‹ 返回").Label("返回列表").OnClick(func() { a.open.Set(0) }) },
			Trailing: func() {
				ui.Button("完成").OnClick(func() { a.open.Set(0) })
			},
		})
		ui.TextInput(a.editTitle).Placeholder("标题").Label("标题").Style(titleIn)
		ui.Watch(a.editTitle.Get, func(_, cur string) {
			n.Title = cur
			a.touch(n)
		})
		richtext.Editor(n.document(), richtext.EditorOptions{
			Label:       "正文",
			Placeholder: "写点什么…",
			OnChange: func() {
				n.Body = n.document().Text()
				a.touch(n)
			},
		}).Style(bodyIn)
		ui.Text(func() string { return a.editStats.Get() }).Style(statsTx)
	})
}

func (a *app) startEdit(n *note) {
	if n == nil {
		return
	}
	a.editTitle.Set(n.Title)
	a.editStats.Set(stats(n))
	a.open.Set(n.ID)
}

func (a *app) newNote() *note {
	a.nextID++
	n := &note{ID: a.nextID, Updated: time.Now(), Body: richtext.TextOf(richtext.Paragraph{})}
	n.document()
	a.notes.Set(append([]*note{n}, a.notes.Peek()...))
	return n
}

func (a *app) touch(n *note) {
	n.Updated = time.Now()
	a.notes.Set(a.notes.Peek())
	if a.open.Peek() == n.ID {
		a.editStats.Set(stats(n))
	}
	a.save()
}

func stats(n *note) string {
	words := len(strings.Fields(n.document().Text().PlainText()))
	return fmt.Sprintf("%d 字 · %s", words, n.Updated.Format("2006-01-02 15:04"))
}

func (a *app) noteByID(id int) *note {
	for _, n := range a.notes.Peek() {
		if n.ID == id {
			return n
		}
	}
	return nil
}

// ---------- the to-dos ----------

func (a *app) todoPane() {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			mobile.TopBar(mobile.TopBarOptions{Title: "待办"})
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Column().Style(s.Of(s.Padding(12, 0), s.Width(s.Fill)), s.Gap(10)).Children(func() {
					a.todoGroup("今天", 0)
					a.todoGroup("下周", 1)
				})
			})
		})
		mobile.FloatingButton("新待办", plusIcon).
			Style(s.Position(s.Absolute), s.Right(16), s.Bottom(20)).OnClick(func() { a.todoOpen.Set(true) })
	})
}

func (a *app) todoGroup(label string, group int) {
	ui.Dynamic(func() {
		var rows []*todo
		for _, t := range a.todos.Get() {
			if t.Group == group {
				rows = append(rows, t)
			}
		}
		ui.Untrack(func() struct{} {
			mobile.Section(label, func() {
				if len(rows) == 0 {
					ui.Text("—").Style(muted)
					return
				}
				for _, t := range rows {
					a.todoRow(t)
				}
			})
			return struct{}{}
		})
	})
}

func (a *app) todoRow(t *todo) {
	ui.Row().Style(s.Of(s.Gap(12), s.Align(s.Center), s.Padding(2, 16), s.Width(s.Fill))).Children(func() {
		ui.Checkbox(t.sig(), "")
		ui.Text(t.Text).Style(s.Dynamic(func() s.Attr {
			if t.sig().Get() {
				return doneTx
			}
			return s.Attr{}
		}))
	})
	ui.Watch(t.sig().Get, func(_, cur bool) {
		t.Done = cur
		a.save()
	})
}

func (a *app) addTodo() {
	txt := strings.TrimSpace(a.newTodo.Peek())
	if txt == "" {
		return
	}
	a.nextID++
	t := &todo{ID: a.nextID, Text: txt, Group: a.newGroup.Peek()}
	t.sig()
	a.todos.Set(append(a.todos.Peek(), t))
	a.newTodo.Set("")
	a.todoOpen.Set(false)
	a.save()
}

// ---------- settings ----------

func (a *app) settingsPane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{Title: "设置"})
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Of(s.Padding(12, 0), s.Width(s.Fill)), s.Gap(10)).Children(func() {
				mobile.Section("关于", func() {
					mobile.ListRow(mobile.RowOptions{Title: "拾遗", Subtitle: "v0.1 · MyGo 原生 UI"})
					mobile.ListRow(mobile.RowOptions{Title: "数据文件", Subtitle: a.dataPath()})
				})
				mobile.Section("统计", func() {
					ui.Dynamic(func() {
						ns := len(a.notes.Get())
						ts, done := 0, 0
						for _, t := range a.todos.Get() {
							ts++
							if t.Done {
								done++
							}
						}
						ui.Untrack(func() struct{} {
							mobile.ListRow(mobile.RowOptions{
								Title: fmt.Sprintf("%d 条备忘 · %d 项待办，完成 %d", ns, ts, done),
							})
							return struct{}{}
						})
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

func (a *app) dataPath() string {
	if a.path == "" {
		return "（无本地存储）"
	}
	return a.path
}

// ---------- sheets ----------

func (a *app) sheets() {
	mobile.ActionSheet(a.sheet, mobile.ActionSheetOptions{
		Title: "备忘录", Message: "要对这条备忘做什么？", Cancel: "取消",
	},
		mobile.Action{Label: "置顶 / 取消置顶", OnTap: a.togglePin},
		mobile.Action{Label: "复制全文", OnTap: a.copyNote},
		mobile.Action{Label: "删除", Destructive: true, OnTap: a.deleteNote},
	)
	mobile.Sheet(a.todoOpen, mobile.SheetOptions{Detents: []float32{0.38}}, func() {
		ui.Column().Style(padded, s.Gap(10)).Children(func() {
			ui.Text("新待办").Style(headln)
			ui.TextInput(a.newTodo).Placeholder("要做什么？").OnSubmit(a.addTodo).Label("待办内容")
			ui.Segmented(a.newGroup, "今天", "下周")
			ui.PrimaryButton("添加").OnClick(a.addTodo)
		})
	})
}

func (a *app) togglePin() {
	if n := a.noteByID(a.actionID); n != nil {
		n.Pinned = !n.Pinned
		a.notes.Set(a.notes.Peek())
		a.save()
	}
}

func (a *app) copyNote() {
	n := a.noteByID(a.actionID)
	if n == nil {
		return
	}
	c := ui.Current()
	c.Clipboard().SetText(n.Title + "\n\n" + n.document().Text().PlainText())
}

func (a *app) deleteNote() {
	id := a.actionID
	var keep []*note
	for _, n := range a.notes.Peek() {
		if n.ID != id {
			keep = append(keep, n)
		}
	}
	a.notes.Set(keep)
	if a.open.Peek() == id {
		a.open.Set(0)
	}
	a.save()
}

// ---------- load and save ----------

func load() *app {
	var sv saved
	path := ""
	if dir, err := os.UserConfigDir(); err == nil {
		path = filepath.Join(dir, "Shiyi", "notes.json")
		if b, err := os.ReadFile(path); err == nil {
			json.Unmarshal(b, &sv)
		}
	}
	if len(sv.Notes) == 0 && len(sv.Todos) == 0 {
		sv = seed()
	}
	a := &app{
		tab:       ui.NewSignal(0),
		open:      ui.NewSignal(0),
		search:    ui.NewSignal(""),
		editTitle: ui.NewSignal(""),
		editStats: ui.NewSignal(""),
		sheet:     ui.NewSignal(false),
		todoOpen:  ui.NewSignal(false),
		newTodo:   ui.NewSignal(""),
		newGroup:  ui.NewSignal(0),
		notes:     ui.NewSignalFunc(sv.Notes, func(x, y []*note) bool { return false }),
		todos:     ui.NewSignalFunc(sv.Todos, func(x, y []*todo) bool { return false }),
		path:      path,
	}
	for _, n := range sv.Notes {
		a.nextID = max(a.nextID, n.ID)
	}
	for _, t := range sv.Todos {
		a.nextID = max(a.nextID, t.ID)
	}
	return a
}

func (a *app) save() {
	if a.path == "" {
		return
	}
	sv := saved{Notes: a.notes.Peek(), Todos: a.todos.Peek()}
	for _, n := range sv.Notes {
		if n.doc != nil {
			n.Body = n.doc.Text()
		}
	}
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
	body := func(lines ...string) richtext.Text {
		var ps []richtext.Paragraph
		for _, l := range lines {
			ps = append(ps, richtext.Paragraph{Runs: []richtext.Run{{Text: l}}})
		}
		return richtext.TextOf(ps...)
	}
	now := time.Now()
	return saved{
		Notes: []*note{
			{ID: 1, Pinned: true, Updated: now.Add(-2 * time.Hour),
				Title: "仓颉小程序迭代",
				Body:  body("过审上线了。元旦假期：", "1. 繁体字头", "2. 查字历史", "3. 分享到群里")},
			{ID: 2, Updated: now.Add(-26 * time.Hour),
				Title: "EasyTier 迁移动工",
				Body:  body("四机 10.126.26.1-4，VPS 当总机。方案存档 ~/easytier-migration.md")},
			{ID: 3, Updated: now.Add(-3 * 24 * time.Hour),
				Title: "STUN 探测脚本",
				Body:  body("DoH 绕 fake-ip 判定 NAT 类型，脚本在 ~/stun-check.py")},
		},
		Todos: []*todo{
			{ID: 4, Text: "EasyTier 迁移动工", Group: 0},
			{ID: 5, Text: "买猫粮（楼下橘猫）", Group: 0, Done: true},
			{ID: 6, Text: "繁体字头数据导出", Group: 1},
			{ID: 7, Text: "查字历史交互稿", Group: 1},
		},
	}
}

// ---------- main ----------

func main() {
	a := load()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:    "拾遗",
			Width:    400,
			Height:   860,
			MinWidth: 320, MinHeight: 560,
			StateKey: "shiyi",
			Content:  ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
