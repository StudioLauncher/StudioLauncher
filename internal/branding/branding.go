// Package branding holds the StudioLauncher logo in the forms the launcher
// uses at run time.
//
// icon.png is the source of all icon files. tools/icongen derives the
// scaled copies (tray.png, studiolauncher.ico and the images of the
// documentation) from it; tools/winres embeds studiolauncher.ico into the
// Windows executable as program icon.
package branding

import _ "embed"

// Icon is the logo as 256×256 PNG with transparent background. It is the
// icon of the launcher windows and of the Linux desktop entry.
//
//go:embed icon.png
var Icon []byte

// TrayIcon is the logo as 64×64 PNG for the notification area, where it
// is shown at 16 to 32 pixels; scaling down from 64 pixels gives sharper
// results than from 256.
//
//go:embed tray.png
var TrayIcon []byte
