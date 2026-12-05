package ui

import (
	_ "embed"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/branding"
)

// appIcon is the logo used as window icon; Windows also shows it in the
// taskbar.
var appIcon = fyne.NewStaticResource("studiolauncher.png", branding.Icon)

// trayIcon is the logo in the notification area.
var trayIcon = fyne.NewStaticResource("studiolauncher-tray.png", branding.TrayIcon)

//go:embed icons/external-link.svg
var externalLinkSVG []byte

// externalLinkIcon is the usual symbol for a link that opens outside of the
// application: a box with an arrow pointing out of it. Themed, so that it
// follows the text colour of light and dark mode.
var externalLinkIcon = theme.NewThemedResource(fyne.NewStaticResource("external-link.svg", externalLinkSVG))

// webLink reports whether raw is an http or https address. Only those are
// opened: catalogs from other sources could carry other schemes, which the
// system would hand to arbitrary programs.
func webLink(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

// linkButton is a small button with the external link symbol that opens
// target in the default browser of the system.
func (a *App) linkButton(target string) *widget.Button {
	b := widget.NewButtonWithIcon("", externalLinkIcon, func() { a.openURL(target) })
	b.Importance = widget.LowImportance
	return b
}
