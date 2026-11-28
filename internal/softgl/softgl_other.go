//go:build !windows

package softgl

import "errors"

// errUnsupported is returned by the Windows-only functions.
var errUnsupported = errors.New("software rendering fallback is only available on Windows")

func supported() bool { return false }

// Prepare is only available on Windows.
func Prepare(string, string) (string, error) { return "", errUnsupported }

// Relaunch is only available on Windows.
func Relaunch(string, string) error { return errUnsupported }
