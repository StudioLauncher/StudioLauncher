package ui

import (
	"fyne.io/fyne/v2"

	"github.com/StudioLauncher/StudioLauncher/internal/branding"
)

// appIcon is the logo used as window icon; Windows also shows it in the
// taskbar.
var appIcon = fyne.NewStaticResource("studiolauncher.png", branding.Icon)

// trayIcon is the logo in the notification area.
var trayIcon = fyne.NewStaticResource("studiolauncher-tray.png", branding.TrayIcon)
