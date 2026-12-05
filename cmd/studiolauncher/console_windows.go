//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// attachParentProcess is ATTACH_PARENT_PROCESS of AttachConsole.
const attachParentProcess = ^uint32(0)

var procAttachConsole = windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole")

// attachConsole makes standard output and error usable for a program
// started from a console window. Release builds are GUI programs, which
// Windows starts without console: output redirected to a file or pipe
// works as it is, otherwise the program attaches to the console of the
// starting process, if there is one. The console does not wait for GUI
// programs, so their output may appear after the prompt (see the
// documentation of the command line). It reports whether output is
// possible.
func attachConsole() bool {
	if usable(windows.STD_OUTPUT_HANDLE) && usable(windows.STD_ERROR_HANDLE) {
		return true
	}
	if r, _, _ := procAttachConsole.Call(uintptr(attachParentProcess)); r == 0 {
		return false
	}
	out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		return false
	}
	if !usable(windows.STD_OUTPUT_HANDLE) {
		os.Stdout = out
	}
	if !usable(windows.STD_ERROR_HANDLE) {
		os.Stderr = out
	}
	return true
}

// usable reports whether the standard handle n refers to a file, pipe or
// console.
func usable(n uint32) bool {
	h, err := windows.GetStdHandle(n)
	if err != nil || h == 0 || h == windows.InvalidHandle {
		return false
	}
	t, err := windows.GetFileType(h)
	return err == nil && t != windows.FILE_TYPE_UNKNOWN
}
