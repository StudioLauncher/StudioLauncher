// Command studiolauncher is a launcher and version manager for OBS Studio.
//
// Usage:
//
//	studiolauncher [--data-dir DIR] [--debug] [--version]
//
// Without flags the data directory is resolved as described in package
// appdir. Exit codes: 0 on normal exit, 1 on startup errors, 2 when another
// instance is already running.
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
