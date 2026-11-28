package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// launcherTheme is a dark theme for a studio environment. Its slate and
// blue palette is chosen to feel at home next to OBS Studio's dark themes
// without reproducing them. Fonts and icons are Fyne's built-in resources;
// the application ships no own artwork yet.
type launcherTheme struct{}

var _ fyne.Theme = launcherTheme{}

func rgb(r, g, b uint8) color.Color { return color.NRGBA{R: r, G: g, B: b, A: 0xff} }

var palette = map[fyne.ThemeColorName]color.Color{
	theme.ColorNameBackground:          rgb(0x1e, 0x20, 0x27),
	theme.ColorNameHeaderBackground:    rgb(0x25, 0x28, 0x31),
	theme.ColorNameMenuBackground:      rgb(0x25, 0x28, 0x31),
	theme.ColorNameOverlayBackground:   rgb(0x25, 0x28, 0x31),
	theme.ColorNameInputBackground:     rgb(0x2a, 0x2d, 0x37),
	theme.ColorNameInputBorder:         rgb(0x3b, 0x40, 0x4d),
	theme.ColorNameButton:              rgb(0x33, 0x37, 0x43),
	theme.ColorNameHover:               rgb(0x3d, 0x42, 0x50),
	theme.ColorNamePressed:             rgb(0x47, 0x4d, 0x5d),
	theme.ColorNameSeparator:           rgb(0x34, 0x38, 0x44),
	theme.ColorNameForeground:          rgb(0xe4, 0xe6, 0xec),
	theme.ColorNameDisabled:            rgb(0x7a, 0x7f, 0x8c),
	theme.ColorNamePlaceHolder:         rgb(0x8a, 0x8f, 0x9c),
	theme.ColorNamePrimary:             rgb(0x4c, 0x6e, 0xd9),
	theme.ColorNameForegroundOnPrimary: rgb(0xff, 0xff, 0xff),
	theme.ColorNameFocus:               rgb(0x4c, 0x6e, 0xd9),
	theme.ColorNameSelection:           rgb(0x34, 0x45, 0x78),
	theme.ColorNameScrollBar:           rgb(0x4a, 0x4f, 0x5c),
	theme.ColorNameSuccess:             rgb(0x3f, 0xa3, 0x6b),
	theme.ColorNameWarning:             rgb(0xd9, 0x9a, 0x2b),
	theme.ColorNameError:               rgb(0xd9, 0x4c, 0x4c),
}

// Color implements fyne.Theme. The launcher always uses its dark palette;
// the system variant is ignored on purpose so the look is identical on all
// machines a guest might use.
func (launcherTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	if c, ok := palette[n]; ok {
		return c
	}
	return theme.DefaultTheme().Color(n, theme.VariantDark)
}

// Font implements fyne.Theme.
func (launcherTheme) Font(s fyne.TextStyle) fyne.Resource { return theme.DefaultTheme().Font(s) }

// Icon implements fyne.Theme.
func (launcherTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }

// Size implements fyne.Theme.
func (launcherTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 3
	}
	return theme.DefaultTheme().Size(n)
}
