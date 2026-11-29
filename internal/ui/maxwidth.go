package ui

import "fyne.io/fyne/v2"

// maxWidth centres its single object horizontally and limits its width, so
// that forms and texts stay readable in a wide window while wrapped text
// still gets the full width in a narrow one. The height follows the
// object, which makes it suitable as content of a vertical scroll
// container.
type maxWidth struct{ width float32 }

func newMaxWidth(width float32, o fyne.CanvasObject) fyne.CanvasObject {
	return &fyne.Container{Layout: maxWidth{width: width}, Objects: []fyne.CanvasObject{o}}
}

func (m maxWidth) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.Size{}
	}
	min := objects[0].MinSize()
	if min.Width > m.width {
		min.Width = m.width
	}
	return min
}

func (m maxWidth) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	w := size.Width
	if w > m.width {
		w = m.width
	}
	o := objects[0]
	// Wrapped text computes its height for the width it gets, so the
	// width is applied before the height is read.
	o.Resize(fyne.NewSize(w, o.Size().Height))
	h := o.MinSize().Height
	if size.Height > h {
		h = size.Height
	}
	o.Resize(fyne.NewSize(w, h))
	o.Move(fyne.NewPos((size.Width-w)/2, 0))
}
