//go:build !windows

package elevate

import (
	"errors"
	"os/exec"
)

// Supported reports whether OBS can be started with administrator rights.
func Supported() bool { return false }

// IsElevated reports whether the launcher runs with administrator rights.
func IsElevated() bool { return false }

var errUnsupported = errors.New("starting with administrator rights is only available on Windows")

// Start is only available on Windows.
func Start(string, *exec.Cmd) (Process, error) { return nil, errUnsupported }

// StartWith is only available on Windows.
func StartWith(string, *exec.Cmd, Tasks) (Process, error) { return nil, errUnsupported }

// RunAs is only available on Windows.
func RunAs(string, []string, string) (Process, error) { return nil, errUnsupported }
