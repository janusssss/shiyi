// Package theme 是拾遗的样式变量与图标。
package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

// ---------- styles ----------

var (
	Page   = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	Muted  = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	Padded = s.Of(s.Padding(12, 16), s.Width(s.Fill))
	Headln = s.Of(s.FontSize(17), s.FontWeight(s.Bold))
	RowSt  = s.Of(s.Gap(12), s.Align(s.Center), s.Padding(2, 16), s.Width(s.Fill))
	TextGr = s.Of(s.Grow(1), s.MinWidth(0))
	DoneTx = s.Of(s.TextColor(s.Palette.TextMuted), s.Strikethrough(true))
)

// ---------- icons ----------

func icon(path func(p *ui.Path, r ui.Rect)) func(p *ui.Painter, r ui.Rect, color s.Color) {
	return func(p *ui.Painter, r ui.Rect, color s.Color) {
		var l ui.Path
		path(&l, r)
		p.StrokePath(&l, 2, color)
	}
}

// Tabs are the bottom bar's three buttons.
var Tabs = []mobile.BarButton{
	{Label: "待做", Icon: icon(func(p *ui.Path, r ui.Rect) {
		p.MoveTo(r.X+4, r.Y+4).LineTo(r.X+20, r.Y+4).LineTo(r.X+20, r.Y+20).LineTo(r.X+4, r.Y+20).Close()
		p.MoveTo(r.X+8, r.Y+12).LineTo(r.X+11, r.Y+15).LineTo(r.X+17, r.Y+8)
	})},
	{Label: "计划", Icon: icon(func(p *ui.Path, r ui.Rect) {
		p.MoveTo(r.X+4, r.Y+6).LineTo(r.X+20, r.Y+6).LineTo(r.X+20, r.Y+21).LineTo(r.X+4, r.Y+21).Close()
		p.MoveTo(r.X+8, r.Y+2).LineTo(r.X+8, r.Y+7)
		p.MoveTo(r.X+16, r.Y+2).LineTo(r.X+16, r.Y+7)
		p.MoveTo(r.X+7, r.Y+13).LineTo(r.X+17, r.Y+13)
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

// PlusIcon is the floating button's cross.
func PlusIcon(p *ui.Painter, r ui.Rect, color s.Color) {
	var l ui.Path
	l.MoveTo(r.X+12, r.Y+5).LineTo(r.X+12, r.Y+19)
	l.MoveTo(r.X+5, r.Y+12).LineTo(r.X+19, r.Y+12)
	p.StrokePath(&l, 2.2, color)
}
