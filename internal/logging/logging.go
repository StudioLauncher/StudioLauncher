// Package logging configures the process-wide structured logger.
//
// Logs are written to <data>/logs/studiolauncher.log. The previous files are
// kept as .1 and .2 so that a problem from the last session can still be
// inspected after a restart, while the directory never grows unbounded.
//
// The standard library logger ("log") is redirected into the same file.
// Fyne reports its errors through it; without the redirection they would be
// lost in GUI builds on Windows, which have no console.
package logging

import (
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
)

const (
	fileName = "studiolauncher.log"
	keep     = 3
)

// Path returns the current log file in dir.
func Path(dir string) string { return filepath.Join(dir, fileName) }

// Setup rotates old logs and installs a default slog logger that writes to
// the log file and, with console set and a terminal on stderr, to stderr.
// The returned closer flushes and closes the file.
func Setup(dir string, debug, console bool) (io.Closer, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	base := Path(dir)
	for i := keep - 1; i >= 1; i-- {
		from := base
		if i > 1 {
			from = base + "." + strconv.Itoa(i-1)
		}
		_ = os.Rename(from, base+"."+strconv.Itoa(i))
	}
	f, err := os.OpenFile(base, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	var w io.Writer = f
	// GUI builds on Windows have no console; writing to an invalid stderr
	// handle would fail, so stderr is only added when it is usable.
	if fi, err := os.Stderr.Stat(); console && err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		w = io.MultiWriter(f, os.Stderr)
	}
	// slog.SetDefault also redirects package log into the slog handler;
	// setting the log output afterwards sends it to the watcher instead,
	// which forwards it unchanged to the file.
	slog.SetDefault(slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})))
	log.SetOutput(&lineWatcher{w: w, onFatal: fatalHook})
	log.SetFlags(log.LstdFlags)
	return f, nil
}
