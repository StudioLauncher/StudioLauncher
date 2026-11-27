package logging

import (
	"bytes"
	"log"
	"testing"
	"time"
)

func TestLineWatcherDetectsWindowFailure(t *testing.T) {
	var out bytes.Buffer
	got := make(chan string, 1)
	lw := &lineWatcher{w: &out, onFatal: func(c string) { got <- c }}
	l := log.New(lw, "", log.LstdFlags)

	l.Println("Fyne error: ", "window creation error")
	l.Println("  Cause:", "VersionUnavailable: WGL: OpenGL 2.1 is required")
	l.Println("unrelated line")

	select {
	case c := <-got:
		if c != "VersionUnavailable: WGL: OpenGL 2.1 is required" {
			t.Fatalf("cause = %q", c)
		}
	case <-time.After(time.Second):
		t.Fatal("handler not called")
	}
	if !bytes.Contains(out.Bytes(), []byte("window creation error")) {
		t.Fatal("log output was not forwarded")
	}
}

func TestLineWatcherIgnoresOtherErrors(t *testing.T) {
	called := make(chan struct{}, 1)
	lw := &lineWatcher{w: &bytes.Buffer{}, onFatal: func(string) { called <- struct{}{} }}
	l := log.New(lw, "", 0)
	l.Println("Fyne error: ", "Failed to set dark mode")
	l.Println("  Cause:", "x")
	select {
	case <-called:
		t.Fatal("handler called for a non-fatal error")
	case <-time.After(100 * time.Millisecond):
	}
}
