//go:build windows

package fsutil

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// createNoWindow prevents a console window from flashing up when the GUI
// application spawns cmd.exe.
const createNoWindow = 0x08000000

// LinkDir creates a directory junction at link that points to target.
//
// Junctions are used instead of symbolic links because creating symbolic
// links requires administrator rights or Developer Mode on Windows, while
// junctions can be created by every user. The standard library offers no
// API for junctions, so the built-in "mklink /J" command is used. The
// command line is passed verbatim to keep quoting under control; Windows
// paths cannot contain double quotes, so quoting both paths is sufficient.
func LinkDir(target, link string) error {
	if strings.ContainsRune(target+link, '"') {
		return fmt.Errorf("invalid path for junction: %q -> %q", link, target)
	}
	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine:       fmt.Sprintf(`cmd.exe /d /c mklink /J "%s" "%s"`, link, target),
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("create junction %s -> %s: %w: %s", link, target, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// UnlinkDir removes a junction or directory symbolic link without touching
// its target. It refuses to delete real directories.
func UnlinkDir(link string) error {
	fi, err := os.Lstat(link)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !IsLink(fi) {
		return fmt.Errorf("%s is not a link; refusing to remove", link)
	}
	return os.Remove(link)
}
