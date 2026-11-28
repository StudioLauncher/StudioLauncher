//go:build !windows

package softgl

import "errors"

func supported() bool { return false }

// Prepare is only available on Windows.
func Prepare(string, string) (string, error) {
	return "", errors.New("software rendering fallback is only available on Windows")
}

// Relaunch is only available on Windows.
func Relaunch(string, string) error {
	return errors.New("software rendering fallback is only available on Windows")
}
