// Command studiolauncher is a launcher and version manager for OBS Studio.
//
// Usage:
//
//	studiolauncher [--data-dir DIR] [--debug] [--version] [--unregister [--quiet]] [--skip-restore]
//
// Without flags the data directory is resolved as described in package
// appdir. When the executable is a self-extracting backup (see package
// backup), the restore wizard is shown instead of the main window unless
// --skip-restore is given. Exit codes: 0 on normal exit, 1 on startup errors, 2 when another
// instance is already running, 3 when neither OpenGL nor the software
// renderer (Windows) can open a window.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/backup"
	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/elevate"
	"github.com/StudioLauncher/StudioLauncher/internal/instance"
	"github.com/StudioLauncher/StudioLauncher/internal/integration"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/logging"
	"github.com/StudioLauncher/StudioLauncher/internal/softgl"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
	"github.com/StudioLauncher/StudioLauncher/internal/ui"
)

func main() {
	os.Exit(run())
}

func run() int {
	dataDir := flag.String("data-dir", "", "directory for all launcher data (overrides "+appdir.EnvHome+")")
	debug := flag.Bool("debug", false, "write debug messages to the log file")
	showVersion := flag.Bool("version", false, "print the version and exit")
	unregister := flag.Bool("unregister", false, "remove start menu entries and shortcuts, then exit")
	quiet := flag.Bool("quiet", false, "with --unregister: show no message")
	skipRestore := flag.Bool("skip-restore", false, "start normally even if this file contains a backup")
	runElevated := flag.String(strings.TrimPrefix(elevate.Flag, "--"), "", "internal: start OBS with administrator rights (see package elevate)")
	flag.Parse()

	if *runElevated != "" {
		return elevate.Run(*runElevated)
	}

	if *showVersion {
		fmt.Printf("%s %s %s %s\n", buildinfo.AppName, buildinfo.Version, buildinfo.ShortCommit(), buildinfo.Date)
		return 0
	}
	if *unregister {
		return runUnregister(*quiet)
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
	// The instance lock is released before a relaunch with software
	// rendering so that the relocated copy can acquire it.
	var unlock func()
	release := func() {
		if unlock != nil {
			unlock()
			unlock = nil
		}
	}
	logging.OnGraphicsFailure(func(cause string) {
		slog.Error("graphics initialisation failed", "cause", cause, "software", softgl.Active())
		if softgl.Supported() && !softgl.Active() {
			st, err := state.Load(layout.StateFile())
			if err == nil && st.Rendering != state.RenderingHardware {
				st.SoftwareFallback = true
				if err := state.Save(layout.StateFile(), st); err != nil {
					slog.Warn("saving rendering fallback failed", "err", err)
				}
				release()
				err := relaunchSoftware(layout)
				if err == nil {
					os.Exit(0)
				}
				slog.Error("switching to software rendering failed", "err", err)
			}
		}
		showAlert("StudioLauncher", graphicsHelp(cause, logging.Path(layout.Logs())))
		os.Exit(3)
	})
	closer, err := logging.Setup(layout.Logs(), *debug)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer closer.Close()
	slog.Info("starting", "version", buildinfo.Version, "commit", buildinfo.ShortCommit(), "data", layout.Root,
		"portable", layout.Portable, "software_rendering", softgl.Active())

	// A system known to lack OpenGL switches to software rendering before
	// the window is created, which avoids a failed attempt on every start.
	if softgl.Supported() && !softgl.Active() {
		if st, err := state.Load(layout.StateFile()); err == nil && st.WantsSoftwareRendering() {
			err := relaunchSoftware(layout)
			if err == nil {
				return 0
			}
			slog.Error("switching to software rendering failed", "err", err)
		}
	}

	unlock, err = lockInstance(layout.LockFile())
	if errors.Is(err, instance.ErrLocked) {
		slog.Warn("another instance is running")
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if err != nil {
		slog.Error("acquiring instance lock failed", "err", err)
		return 1
	}
	defer release()

	svc, backendErr := launch.New(layout)
	if backendErr != nil {
		slog.Error("no OBS backend available", "err", backendErr)
	}
	if exe, ok := selfExtracting(); ok && !*skipRestore {
		slog.Info("self-extracting backup, starting restore wizard", "file", exe)
		ui.RunRestore(svc, exe)
		return 0
	}
	ui.Run(svc, backendErr)
	slog.Info("exiting")
	return 0
}

// runUnregister removes the desktop integration. It is what "Uninstall" in
// the Windows list of installed apps runs; the executable and the data
// folder are kept, which the message points out.
func runUnregister(quiet bool) int {
	exe, _ := appdir.ExecutablePath()
	err := integration.Unregister()
	if quiet {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if err != nil {
		showAlert(buildinfo.AppName, "Die Verknüpfungen konnten nicht vollständig entfernt werden.\n"+
			"The shortcuts could not be removed completely.\n\n"+err.Error())
		return 1
	}
	showInfo(buildinfo.AppName, "StudioLauncher wurde aus Startmenü und Apps-Liste entfernt. Programmdatei und Daten bleiben erhalten:\n"+
		"StudioLauncher was removed from the start menu and the list of apps. The program file and data are kept:\n\n"+exe)
	return 0
}

// selfExtracting reports whether the started executable carries a backup.
func selfExtracting() (string, bool) {
	exe, err := appdir.ExecutablePath()
	if err != nil {
		return "", false
	}
	info, err := backup.Inspect(exe)
	return exe, err == nil && info.SelfExtracting()
}

// relaunchSoftware starts a copy of the launcher that renders with Mesa.
func relaunchSoftware(layout appdir.Layout) error {
	exe, err := appdir.ExecutablePath()
	if err != nil {
		return err
	}
	src := exe
	if _, sfx := selfExtracting(); sfx {
		// A self-extracting backup can be gigabytes large; only the
		// program part is copied. The copy still learns the original file
		// and opens the restore wizard for it.
		src = filepath.Join(layout.Cache(), "launcher-from-backup.exe")
		if err := backup.ExtractLauncher(exe, src); err != nil {
			return err
		}
	}
	copyPath, err := softgl.Prepare(layout.Root, src)
	if err != nil {
		return err
	}
	slog.Info("restarting with software rendering", "copy", copyPath)
	return softgl.Relaunch(copyPath, exe)
}

// lockInstance acquires the instance lock. An instance started by another
// one (relocated copy for software rendering, restart after a restore)
// waits briefly, because the process that started it may still be shutting
// down.
func lockInstance(path string) (func(), error) {
	wait := softgl.Active() || os.Getenv(appdir.EnvRestart) == "1"
	deadline := time.Now().Add(10 * time.Second)
	for {
		unlock, err := instance.Lock(path)
		if !errors.Is(err, instance.ErrLocked) || !wait || time.Now().After(deadline) {
			return unlock, err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// graphicsHelp explains the most common cause of a failing window: a system
// without OpenGL 2.1, typically a virtual machine without 3D acceleration.
// Windows release builds switch to software rendering automatically, so on
// Windows the message usually means that this fallback failed as well. The
// text is bilingual because the translation system belongs to the GUI,
// which is exactly what could not start.
func graphicsHelp(cause, logFile string) string {
	de := "Das Programmfenster konnte nicht geöffnet werden. StudioLauncher benötigt OpenGL 2.1 oder neuer.\n" +
		"In virtuellen Maschinen bitte die 3D-Beschleunigung aktivieren.\n\n"
	en := "The window could not be opened. StudioLauncher requires OpenGL 2.1 or newer.\n" +
		"In virtual machines, enable 3D acceleration.\n\n"
	if softgl.Active() {
		de = "Das Programmfenster konnte auch mit der eingebauten Software-Darstellung nicht geöffnet werden.\n\n"
		en = "The window could not be opened, not even with the built-in software renderer.\n\n"
	}
	return de + en +
		"Ursache / Cause: " + cause + "\n" +
		"Protokoll / Log: " + logFile + "\n\n" +
		"https://studiolauncher.github.io/StudioLauncher/user-guide/troubleshooting/"
}
