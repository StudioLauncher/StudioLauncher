package ui

import (
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// Dialog sizes follow the window: a dialog never gets larger than the
// window, and its content scrolls when it does not fit. Without this, a
// dialog with much content (or a small window, as in virtual machines)
// would extend beyond the window and its buttons could not be reached.

// dialogMargin is the space kept free around a dialog inside the window.
const dialogMargin = 24

// resizable is implemented by all Fyne dialogs including file dialogs.
type resizable interface{ Resize(fyne.Size) }

type fittedDialog struct {
	d    resizable
	w, h float32
}

// maxTrackedDialogs bounds the list of dialogs that follow window size
// changes; only the most recent ones can still be open.
const maxTrackedDialogs = 8

var (
	fitMu      sync.Mutex
	fitWatcher sync.Once
)

// fitSize clamps the preferred size w×h to the window.
func (a *App) fitSize(w, h float32) fyne.Size {
	cs := a.win.Canvas().Size()
	if cs.Width > 2*dialogMargin {
		w = min(w, cs.Width-2*dialogMargin)
	}
	if cs.Height > 2*dialogMargin {
		h = min(h, cs.Height-2*dialogMargin)
	}
	return fyne.NewSize(w, h)
}

// fit sizes d to its preferred size w×h, limited by the window, and keeps
// following later window size changes.
func (a *App) fit(d resizable, w, h float32) {
	d.Resize(a.fitSize(w, h))
	fitMu.Lock()
	a.fitted = append(a.fitted, fittedDialog{d: d, w: w, h: h})
	if len(a.fitted) > maxTrackedDialogs {
		a.fitted = a.fitted[len(a.fitted)-maxTrackedDialogs:]
	}
	fitMu.Unlock()
	fitWatcher.Do(func() { go a.watchWindowSize() })
}

// watchWindowSize resizes the tracked dialogs when the window size changes.
// Fyne has no resize event for windows, so the size is polled; the check is
// a cheap comparison on the UI thread.
func (a *App) watchWindowSize() {
	var last fyne.Size
	for range time.Tick(400 * time.Millisecond) {
		fyne.Do(func() {
			s := a.win.Canvas().Size()
			if s == last {
				return
			}
			last = s
			fitMu.Lock()
			list := append([]fittedDialog(nil), a.fitted...)
			fitMu.Unlock()
			for _, f := range list {
				f.d.Resize(a.fitSize(f.w, f.h))
			}
		})
	}
}

// scrollText is a word-wrapped text in a vertical scroll container. It
// returns the preferred dialog height for the text at width w.
func scrollText(text string, w float32) (fyne.CanvasObject, float32) {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	l.Resize(fyne.NewSize(w-2*theme16, l.MinSize().Height))
	h := l.MinSize().Height
	return container.NewVScroll(l), h
}

// theme16 approximates the inner padding of a dialog.
const theme16 = 32

// messageDialog shows a message that may be long.
func (a *App) messageDialog(title, text string) dialog.Dialog {
	const w = 520
	content, h := scrollText(text, w)
	d := dialog.NewCustom(title, T("common.ok", "OK"), content, a.win)
	a.fit(d, w, h+140)
	return d
}

// confirmDialog asks a question that may come with a long explanation.
func (a *App) confirmDialog(title, text string, cb func(bool)) *dialog.ConfirmDialog {
	const w = 520
	content, h := scrollText(text, w)
	d := dialog.NewCustomConfirm(title, T("common.yes", "Yes"), T("common.no", "No"), content, cb, a.win)
	a.fit(d, w, h+140)
	return d
}

// customDialog shows content in a dialog with a close button. The content
// scrolls when the window is too small for it.
func (a *App) customDialog(title, dismiss string, content fyne.CanvasObject, w, h float32) dialog.Dialog {
	d := dialog.NewCustom(title, dismiss, scrollable(content), a.win)
	a.fit(d, w, h)
	return d
}

// scrollable wraps content in a vertical scroll container unless it already
// is one.
func scrollable(content fyne.CanvasObject) fyne.CanvasObject {
	if _, ok := content.(*container.Scroll); ok {
		return content
	}
	return container.NewVScroll(content)
}

// The following wrappers keep the argument order of the Fyne functions
// they replace (the window argument is the launcher window anyway).

func (a *App) showText(title, text string, _ fyne.Window) { a.messageDialog(title, text).Show() }

func (a *App) newText(title, text string, _ fyne.Window) dialog.Dialog {
	return a.messageDialog(title, text)
}

func (a *App) showQuestion(title, text string, cb func(bool), _ fyne.Window) {
	a.confirmDialog(title, text, cb).Show()
}

func (a *App) newQuestion(title, text string, cb func(bool), _ fyne.Window) *dialog.ConfirmDialog {
	return a.confirmDialog(title, text, cb)
}
