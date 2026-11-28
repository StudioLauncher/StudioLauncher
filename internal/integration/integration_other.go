//go:build !windows && !linux

package integration

func supported() bool        { return false }
func register(Options) error { return ErrUnsupported }
func unregister() error      { return ErrUnsupported }
func current() Status        { return Status{} }
