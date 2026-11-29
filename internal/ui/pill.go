package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// pill is a small, rounded, grey label with an icon, similar to a status
// badge. It reacts to clicks and shows a hand cursor and a lighter
// background while the pointer is over it.
type pill struct {
	widget.BaseWidget
	icon    fyne.Resource
	text    string
	onTap   func()
	hovered bool
}

var (
	_ fyne.Tappable      = (*pill)(nil)
	_ desktop.Hoverable  = (*pill)(nil)
	_ desktop.Cursorable = (*pill)(nil)
)

func newPill(icon fyne.Resource, text string, onTap func()) *pill {
	p := &pill{icon: icon, text: text, onTap: onTap}
	p.ExtendBaseWidget(p)
	return p
}

// Tapped implements fyne.Tappable.
func (p *pill) Tapped(*fyne.PointEvent) {
	if p.onTap != nil {
		p.onTap()
	}
}

// Cursor implements desktop.Cursorable.
func (p *pill) Cursor() desktop.Cursor { return desktop.PointerCursor }

// MouseIn implements desktop.Hoverable.
func (p *pill) MouseIn(*desktop.MouseEvent) { p.hovered = true; p.Refresh() }

// MouseMoved implements desktop.Hoverable.
func (p *pill) MouseMoved(*desktop.MouseEvent) {}

// MouseOut implements desktop.Hoverable.
func (p *pill) MouseOut() { p.hovered = false; p.Refresh() }

// CreateRenderer implements fyne.Widget.
func (p *pill) CreateRenderer() fyne.WidgetRenderer {
	r := &pillRenderer{
		p:    p,
		bg:   canvas.NewRectangle(theme.Color(theme.ColorNameHover)),
		icon: canvas.NewImageFromResource(theme.NewThemedResource(p.icon)),
		text: canvas.NewText(p.text, theme.Color(theme.ColorNameForeground)),
	}
	r.icon.FillMode = canvas.ImageFillContain
	r.text.TextSize = theme.CaptionTextSize()
	r.Refresh()
	return r
}

type pillRenderer struct {
	p    *pill
	bg   *canvas.Rectangle
	icon *canvas.Image
	text *canvas.Text
}

// The pill uses the caption text size with half of the inner padding
// around it; the icon has the height of the text.
func (r *pillRenderer) metrics() (pad, iconSize float32, textSize fyne.Size) {
	pad = theme.InnerPadding() / 2
	textSize = r.text.MinSize()
	return pad, textSize.Height, textSize
}

func (r *pillRenderer) MinSize() fyne.Size {
	pad, iconSize, ts := r.metrics()
	return fyne.NewSize(pad*3+iconSize+pad/2+ts.Width, ts.Height+pad)
}

func (r *pillRenderer) Layout(size fyne.Size) {
	pad, iconSize, ts := r.metrics()
	minH := ts.Height + pad
	y := (size.Height - minH) / 2
	r.bg.Move(fyne.NewPos(0, y))
	r.bg.Resize(fyne.NewSize(size.Width, minH))
	r.bg.CornerRadius = minH / 2
	r.icon.Move(fyne.NewPos(pad*1.5, y+pad/2))
	r.icon.Resize(fyne.NewSquareSize(iconSize))
	r.text.Move(fyne.NewPos(pad*1.5+iconSize+pad/2, y+pad/2))
	r.text.Resize(ts)
}

func (r *pillRenderer) Refresh() {
	r.text.Text = r.p.text
	r.text.Color = theme.Color(theme.ColorNameForeground)
	r.icon.Resource = theme.NewThemedResource(r.p.icon)
	if r.p.hovered {
		r.bg.FillColor = theme.Color(theme.ColorNamePressed)
	} else {
		r.bg.FillColor = theme.Color(theme.ColorNameHover)
	}
	r.bg.Refresh()
	r.icon.Refresh()
	r.text.Refresh()
	r.Layout(r.p.Size())
}

func (r *pillRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.icon, r.text}
}

func (r *pillRenderer) Destroy() {}
