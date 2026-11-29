package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// wrappedCheck returns a check box whose text wraps, for texts that contain
// paths or long sentences; the text of a plain check box never wraps and
// widens the whole dialog instead. Clicking the text toggles the box like
// the text of a plain check box.
func wrappedCheck(text string, changed func(bool)) (*widget.Check, fyne.CanvasObject) {
	c := widget.NewCheck("", changed)
	l := newTapLabel(text, func() {
		if !c.Disabled() {
			c.SetChecked(!c.Checked)
		}
	})
	return c, container.NewBorder(nil, nil, container.NewVBox(c), nil, l)
}

// tapLabel is a word-wrapping label that reacts to clicks.
type tapLabel struct {
	widget.Label
	onTap func()
}

var (
	_ fyne.Tappable      = (*tapLabel)(nil)
	_ desktop.Cursorable = (*tapLabel)(nil)
)

func newTapLabel(text string, onTap func()) *tapLabel {
	l := &tapLabel{onTap: onTap}
	l.Text = text
	l.Wrapping = fyne.TextWrapWord
	l.ExtendBaseWidget(l)
	return l
}

// Tapped implements fyne.Tappable.
func (l *tapLabel) Tapped(*fyne.PointEvent) {
	if l.onTap != nil {
		l.onTap()
	}
}

// Cursor implements desktop.Cursorable.
func (l *tapLabel) Cursor() desktop.Cursor { return desktop.PointerCursor }
