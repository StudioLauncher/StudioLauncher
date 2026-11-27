//go:build windows

package main

import "golang.org/x/sys/windows"

// showAlert displays a native message box. It does not depend on the GUI
// toolkit, so it also works when OpenGL is unavailable.
func showAlert(title, text string) {
	t, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	m, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	_, _ = windows.MessageBox(0, m, t, windows.MB_OK|windows.MB_ICONERROR)
}
