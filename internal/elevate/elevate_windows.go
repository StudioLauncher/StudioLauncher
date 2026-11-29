//go:build windows

package elevate

import (
	"errors"
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Supported reports whether OBS can be started with administrator rights.
func Supported() bool { return true }

// IsElevated reports whether the launcher itself runs with administrator
// rights; then OBS inherits them without a UAC prompt.
func IsElevated() bool { return windows.GetCurrentProcessToken().IsElevated() }

// shellExecuteInfo is SHELLEXECUTEINFOW. x/sys does not provide
// ShellExecuteEx, which is needed for the process handle.
type shellExecuteInfo struct {
	cbSize       uint32
	fMask        uint32
	hwnd         windows.Handle
	lpVerb       *uint16
	lpFile       *uint16
	lpParameters *uint16
	lpDirectory  *uint16
	nShow        int32
	hInstApp     windows.Handle
	lpIDList     uintptr
	lpClass      *uint16
	hkeyClass    windows.Handle
	dwHotKey     uint32
	hIcon        windows.Handle
	hProcess     windows.Handle
}

const (
	seeMaskNoCloseProcess = 0x00000040
	seeMaskNoAsync        = 0x00000100
	swShowNormal          = 1
)

var procShellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

type process struct{ h windows.Handle }

func (p process) Wait() error {
	defer windows.CloseHandle(p.h) //nolint:errcheck // nothing to do on failure
	if _, err := windows.WaitForSingleObject(p.h, windows.INFINITE); err != nil {
		return err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(p.h, &code); err != nil {
		return err
	}
	if code != 0 {
		return &ExitError{Code: int(code)}
	}
	return nil
}

// Start shows the UAC prompt and starts cmd with administrator rights
// through the helper mode of the launcher executable self.
func Start(self string, cmd *exec.Cmd) (Process, error) {
	arg, err := encode(cmd)
	if err != nil {
		return nil, err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(self)
	if err != nil {
		return nil, err
	}
	params, err := windows.UTF16PtrFromString(Flag + "=" + arg)
	if err != nil {
		return nil, err
	}
	var dir *uint16
	if cmd.Dir != "" {
		if dir, err = windows.UTF16PtrFromString(cmd.Dir); err != nil {
			return nil, err
		}
	}
	info := shellExecuteInfo{
		fMask: seeMaskNoCloseProcess | seeMaskNoAsync, lpVerb: verb, lpFile: file,
		lpParameters: params, lpDirectory: dir, nShow: swShowNormal,
	}
	info.cbSize = uint32(unsafe.Sizeof(info))                                 //nolint:gosec // G103: size of a Windows API structure
	ok, _, callErr := procShellExecuteEx.Call(uintptr(unsafe.Pointer(&info))) //nolint:gosec // G103: pointer to the structure for the API call
	if ok == 0 {
		if errors.Is(callErr, windows.ERROR_CANCELLED) {
			return nil, ErrCancelled
		}
		return nil, callErr
	}
	if info.hProcess == 0 {
		return nil, errors.New("no process handle for the elevated helper")
	}
	return process{h: info.hProcess}, nil
}
