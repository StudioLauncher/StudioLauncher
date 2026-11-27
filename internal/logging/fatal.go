package logging

import (
	"bytes"
	"io"
	"strings"
	"sync"
)

// FatalHandler is called once when the GUI toolkit reports that it cannot
// create a window. The argument is the reported cause.
type FatalHandler func(cause string)

var (
	hookMu    sync.Mutex
	fatalHook FatalHandler
)

// OnGraphicsFailure registers h. It must be called before Setup.
//
// Fyne logs "window creation error" or "failed to initialise GLFW" when the
// system offers no usable OpenGL (typically virtual machines without 3D
// acceleration). Fyne then tries to quit before its event loop runs and the
// process stays alive without a window. The handler gives the application
// the chance to inform the user and exit.
func OnGraphicsFailure(h FatalHandler) {
	hookMu.Lock()
	defer hookMu.Unlock()
	fatalHook = h
}

// graphicsFailureMarkers are the messages Fyne's GLFW driver logs when
// initialisation fails.
var graphicsFailureMarkers = []string{"window creation error", "failed to initialise GLFW"}

// lineWatcher forwards log output and inspects it line by line. Fyne writes
// the reason and the cause in two consecutive lines, so the handler fires
// on the "Cause:" line following a marker, or on the marker itself when no
// cause follows within the same write sequence.
type lineWatcher struct {
	w       io.Writer
	onFatal FatalHandler

	mu      sync.Mutex
	pending bool
	fired   bool
	buf     bytes.Buffer
}

func (l *lineWatcher) Write(p []byte) (int, error) {
	n, err := l.w.Write(p)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.onFatal == nil || l.fired {
		return n, err
	}
	l.buf.Write(p)
	for {
		line, rest, ok := bytes.Cut(l.buf.Bytes(), []byte("\n"))
		if !ok {
			break
		}
		l.inspect(string(line))
		remaining := append([]byte(nil), rest...)
		l.buf.Reset()
		l.buf.Write(remaining)
		if l.fired {
			break
		}
	}
	return n, err
}

func (l *lineWatcher) inspect(line string) {
	if l.pending {
		cause := ""
		if _, c, ok := strings.Cut(line, "Cause:"); ok {
			cause = strings.TrimSpace(c)
		}
		l.fire(cause)
		return
	}
	for _, m := range graphicsFailureMarkers {
		if strings.Contains(line, m) {
			l.pending = true
			return
		}
	}
}

func (l *lineWatcher) fire(cause string) {
	l.fired = true
	h := l.onFatal
	// Run outside the lock; the handler usually terminates the process.
	go h(cause)
}
