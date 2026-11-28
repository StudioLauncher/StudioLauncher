// Command studiolauncher is a launcher and version manager for OBS Studio.
//
// Usage:
//
//	studiolauncher [--data-dir DIR] [--debug] [--version]
//
// Without flags the data directory is resolved as described in package
// appdir. Exit codes: 0 on normal exit, 1 on startup errors, 2 when another
// instance is already running, 3 when no usable OpenGL is available.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/instance"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/logging"
	"github.com/StudioLauncher/StudioLauncher/internal/ui"
)

func main() {
	os.Exit(run())
}

func run() int {
	dataDir := flag.String("data-dir", "", "directory for all launcher data (overrides "+appdir.EnvHome+")")
	debug := flag.Bool("debug", false, "write debug messages to the log file")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("%s %s %s %s\n", buildinfo.AppName, buildinfo.Version, buildinfo.ShortCommit(), buildinfo.Date)
		return 0
	}

	layout, err := appdir.Resolve(*dataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := layout.Ensure(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	logging.OnGraphicsFailure(func(cause string) {
		slog.Error("graphics initialisation failed", "cause", cause)
		showAlert("StudioLauncher", graphicsHelp(cause, logging.Path(layout.Logs())))
		os.Exit(3)
	})
	closer, err := logging.Setup(layout.Logs(), *debug)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer closer.Close()
	slog.Info("starting", "version", buildinfo.Version, "commit", buildinfo.ShortCommit(), "data", layout.Root, "portable", layout.Portable)

	unlock, err := instance.Lock(layout.LockFile())
	if errors.Is(err, instance.ErrLocked) {
		slog.Warn("another instance is running")
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if err != nil {
		slog.Error("acquiring instance lock failed", "err", err)
		return 1
	}
	defer unlock()

	svc, backendErr := launch.New(layout)
	if backendErr != nil {
		slog.Error("no OBS backend available", "err", backendErr)
	}
	ui.Run(svc, backendErr)
	slog.Info("exiting")
	return 0
}

// graphicsHelp explains the most common cause of a failing window: a system
// without OpenGL 2.1, typically a virtual machine without 3D acceleration.
// The text is bilingual because the translation system belongs to the GUI,
// which is exactly what could not start.
func graphicsHelp(cause, logFile string) string {
	return "Das Programmfenster konnte nicht geöffnet werden. StudioLauncher benötigt OpenGL 2.1 oder neuer.\n" +
		"In virtuellen Maschinen bitte die 3D-Beschleunigung aktivieren oder eine Software-OpenGL (Mesa) verwenden.\n\n" +
		"The window could not be opened. StudioLauncher requires OpenGL 2.1 or newer.\n" +
		"In virtual machines, enable 3D acceleration or use a software OpenGL implementation (Mesa).\n\n" +
		"Ursache / Cause: " + cause + "\n" +
		"Protokoll / Log: " + logFile + "\n\n" +
		"https://studiolauncher.github.io/StudioLauncher/user-guide/troubleshooting/"
}
