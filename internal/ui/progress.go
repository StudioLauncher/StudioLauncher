package ui

import (
	"context"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
)

// progressDialog shows a determinate or indeterminate progress bar and
// offers cancellation. All methods are safe to call from any goroutine.
type progressDialog struct {
	dlg    *dialog.CustomDialog
	label  *widget.Label
	bar    *widget.ProgressBar
	spin   *widget.ProgressBarInfinite
	ctx    context.Context
	cancel context.CancelFunc
}

func newProgressDialog(parent fyne.Window, title, message string) *progressDialog {
	return newProgress(parent, title, message, true)
}

// newBlockingProgressDialog is a progress dialog without cancel button, for
// operations that must not be interrupted halfway (restoring a backup).
func newBlockingProgressDialog(parent fyne.Window, title, message string) *progressDialog {
	return newProgress(parent, title, message, false)
}

func newProgress(parent fyne.Window, title, message string, cancellable bool) *progressDialog {
	ctx, cancel := context.WithCancel(context.Background())
	p := &progressDialog{
		label:  widget.NewLabel(message),
		bar:    widget.NewProgressBar(),
		spin:   widget.NewProgressBarInfinite(),
		ctx:    ctx,
		cancel: cancel,
	}
	p.label.Wrapping = fyne.TextWrapWord
	p.bar.Hide()
	content := container.NewVBox(p.label, p.bar, p.spin)
	if cancellable {
		p.dlg = dialog.NewCustom(title, T("common.cancel", "Cancel"), content, parent)
		p.dlg.SetOnClosed(cancel)
	} else {
		p.dlg = dialog.NewCustomWithoutButtons(title, content, parent)
	}
	p.dlg.Resize(fyne.NewSize(440, 160))
	p.dlg.Show()
	return p
}

// Context is cancelled when the user closes the dialog.
func (p *progressDialog) Context() context.Context { return p.ctx }

// Update sets the message and progress. total < 0 selects the
// indeterminate bar.
func (p *progressDialog) Update(message string, done, total int64) {
	fyne.Do(func() {
		if message != "" {
			p.label.SetText(message)
		}
		if total <= 0 {
			p.bar.Hide()
			p.spin.Show()
			p.spin.Start()
			return
		}
		p.spin.Stop()
		p.spin.Hide()
		p.bar.Show()
		p.bar.SetValue(float64(done) / float64(total))
	})
}

// ByteProgress formats a download progress message.
func byteProgress(prefix string, done, total int64) string {
	if total > 0 {
		return fmt.Sprintf("%s (%s / %s)", prefix, fsutil.HumanSize(done), fsutil.HumanSize(total))
	}
	return fmt.Sprintf("%s (%s)", prefix, fsutil.HumanSize(done))
}

// Close hides the dialog.
func (p *progressDialog) Close() {
	fyne.Do(func() {
		p.spin.Stop()
		p.dlg.Hide()
	})
}
