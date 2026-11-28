package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// dropDownMaxHeight bounds the height of the option list. Fyne's Select
// opens a list as tall as the window, which is hard to use for long lists
// such as all OBS releases.
const dropDownMaxHeight = 280

// dropDown is a selection field whose option list opens in a scrollable
// pop-up of limited height. Its API mirrors the parts of widget.Select the
// launcher uses: Options, Selected, PlaceHolder, OnChanged, SetSelected,
// ClearSelected and Refresh. As with widget.Select, SetSelected calls
// OnChanged when the value changes.
type dropDown struct {
	Options     []string
	Selected    string
	PlaceHolder string
	OnChanged   func(string)
	// Disabled options are shown greyed out and cannot be chosen.
	Disabled map[string]bool

	btn *widget.Button
	win fyne.Window
}

func newDropDown(win fyne.Window, options []string, onChanged func(string)) *dropDown {
	d := &dropDown{Options: options, OnChanged: onChanged, win: win}
	d.btn = widget.NewButtonWithIcon("", theme.MenuDropDownIcon(), d.open)
	d.btn.Alignment = widget.ButtonAlignLeading
	d.btn.IconPlacement = widget.ButtonIconTrailingText
	d.Refresh()
	return d
}

// Object returns the widget to place in a layout.
func (d *dropDown) Object() fyne.CanvasObject { return d.btn }

// SetSelected selects value and notifies OnChanged if it changed.
func (d *dropDown) SetSelected(value string) {
	changed := value != d.Selected
	d.Selected = value
	d.Refresh()
	if changed && d.OnChanged != nil {
		d.OnChanged(value)
	}
}

// ClearSelected removes the selection.
func (d *dropDown) ClearSelected() { d.SetSelected("") }

// Refresh updates the displayed text.
func (d *dropDown) Refresh() {
	text := d.Selected
	if text == "" {
		text = d.PlaceHolder
		if text == "" {
			text = T("(Select one)", "(Select one)")
		}
	}
	d.btn.SetText(text)
}

func (d *dropDown) open() {
	if len(d.Options) == 0 {
		return
	}
	var pop *widget.PopUp
	list := widget.NewList(
		func() int { return len(d.Options) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			l := o.(*widget.Label)
			l.SetText(d.Options[i])
			if d.Disabled[d.Options[i]] {
				l.Importance = widget.LowImportance
				l.TextStyle = fyne.TextStyle{Italic: true}
			} else {
				l.Importance = widget.MediumImportance
				l.TextStyle = fyne.TextStyle{}
			}
			l.Refresh()
		},
	)
	list.OnSelected = func(i widget.ListItemID) {
		if d.Disabled[d.Options[i]] {
			list.Unselect(i)
			return
		}
		pop.Hide()
		d.SetSelected(d.Options[i])
	}
	for i, o := range d.Options {
		if o == d.Selected {
			list.ScrollTo(i)
		}
	}

	row := widget.NewLabel("X").MinSize().Height + theme.Padding()
	height := float32(len(d.Options))*row + theme.Padding()*2
	if height > dropDownMaxHeight {
		height = dropDownMaxHeight
	}
	width := d.btn.Size().Width
	if width < 220 {
		width = 220
	}

	canvas := d.win.Canvas()
	pop = widget.NewPopUp(container.NewStack(list), canvas)
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(d.btn).AddXY(0, d.btn.Size().Height)
	// Open upwards when there is not enough room below the field, e.g. for
	// the version selector in the bottom bar.
	if pos.Y+height > canvas.Size().Height {
		pos.Y -= height + d.btn.Size().Height
		if pos.Y < 0 {
			pos.Y = 0
		}
	}
	pop.Resize(fyne.NewSize(width, height))
	pop.ShowAtPosition(pos)
}
