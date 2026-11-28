//go:build !windows && !linux

package obsruntime

// Default returns ErrUnsupported: OBS offers no portable or sandboxed
// distribution on this platform that the launcher could manage.
func Default(Config) (Backend, error) { return nil, ErrUnsupported }
