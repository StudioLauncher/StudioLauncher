// Command studiolauncher is a launcher and version manager for OBS Studio.
//
// Usage:
//
//	studiolauncher [--data-dir DIR] [--debug] [--version] [--unregister [--quiet]] [--skip-restore]
//
// Without flags the data directory is resolved as described in package
// appdir; when none exists yet, the user chooses between this computer and
// a portable folder next to the program file. When the executable is a self-extracting backup (see package
// backup), the restore wizard is shown instead of the main window unless
// --skip-restore is given. Exit codes: 0 on normal exit, 1 on startup errors, 2 when another
// instance is already running, 3 when neither OpenGL nor the software
// renderer (Windows) can open a window.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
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
	"github.com/StudioLauncher/StudioLauncher/internal/virtualcam"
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
	sfxPath, sfx := selfExtracting()
	sfx = sfx && !*skipRestore
	if sfx {
		// The restore wizard installs StudioLauncher on this computer and
		// restores into its per-user data folder, unless a folder was
		// given explicitly.
		if *dataDir == "" && os.Getenv(appdir.EnvHome) == "" {
			if local, err := appdir.LocalLayout(); err == nil {
				layout = local
			}
		}
		layout.FirstStart = false
	}
	s := &session{layout: layout, debug: *debug}
	defer s.close()
	logging.OnGraphicsFailure(s.graphicsFailure)

	if layout.FirstStart {
		// Nothing is written to a data folder before the user has chosen
		// one; the log goes to the temporary folder until then.
		closer, err := logging.Setup(setupDir(), *debug)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		s.logCloser = closer
		slog.Info("starting for the first time", "version", buildinfo.Version, "commit", buildinfo.ShortCommit(),
			"software_rendering", softgl.Active())
		ui.RunFirstStart(s.open)
		slog.Info("exiting")
		return 0
	}

	if err := layout.Ensure(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := s.setupLogging(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	// A system known to lack OpenGL switches to software rendering before
	// the window is created, which avoids a failed attempt on every start.
	if softgl.Supported() && !softgl.Active() {
		if st, err := state.Load(layout.StateFile()); err == nil && st.WantsSoftwareRendering() {
			err := relaunchSoftware(layout.Root)
			if err == nil {
				return 0
			}
			slog.Error("switching to software rendering failed", "err", err)
		}
	}

	svc, backendErr, err := s.lockAndLoad()
	if errors.Is(err, instance.ErrLocked) {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if err != nil {
		return 1
	}
	if sfx {
		slog.Info("self-extracting backup, starting restore wizard", "file", sfxPath)
		ui.RunRestore(svc, sfxPath)
		return 0
	}
	ui.Run(svc, backendErr)
	slog.Info("exiting")
	return 0
}

// session holds the data directory of this process together with its log
// file and instance lock. On the first start the directory is only opened
// after the user has chosen it.
type session struct {
	layout    appdir.Layout
	debug     bool
	logCloser io.Closer
	unlock    func()
}

// open makes l the data directory of this process. It is the ui.Opener of
// the first start.
func (s *session) open(l appdir.Layout) (*launch.Service, error, error) {
	l.FirstStart = false
	if err := l.Ensure(); err != nil {
		return nil, nil, err
	}
	s.layout = l
	if err := s.setupLogging(); err != nil {
		return nil, nil, err
	}
	// The log of the choice is no longer needed. The folder itself may
	// hold the running software rendering copy and is left to the system.
	if old, err := filepath.Glob(logging.Path(setupDir()) + "*"); err == nil {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	return s.lockAndLoad()
}

// setupLogging moves logging into the data directory.
func (s *session) setupLogging() error {
	closer, err := logging.Setup(s.layout.Logs(), s.debug)
	if err != nil {
		return err
	}
	if s.logCloser != nil {
		_ = s.logCloser.Close()
	}
	s.logCloser = closer
	slog.Info("starting", "version", buildinfo.Version, "commit", buildinfo.ShortCommit(), "data", s.layout.Root,
		"portable", s.layout.Portable, "software_rendering", softgl.Active())
	return nil
}

// lockAndLoad takes the instance lock of the data directory and creates
// the service. A non-nil backendErr means that OBS cannot be managed on
// this system; the service is usable for everything else.
func (s *session) lockAndLoad() (*launch.Service, error, error) {
	unlock, err := lockInstance(s.layout.LockFile())
	if errors.Is(err, instance.ErrLocked) {
		slog.Warn("another instance is running")
		return nil, nil, err
	}
	if err != nil {
		slog.Error("acquiring instance lock failed", "err", err)
		return nil, nil, err
	}
	s.unlock = unlock
	svc, backendErr := launch.New(s.layout)
	if backendErr != nil {
		slog.Error("no OBS backend available", "err", backendErr)
	}
	return svc, backendErr, nil
}

// release gives up the instance lock, before a relaunch with software
// rendering, so that the relocated copy can acquire it.
func (s *session) release() {
	if s.unlock != nil {
		s.unlock()
		s.unlock = nil
	}
}

func (s *session) close() {
	s.release()
	if s.logCloser != nil {
		_ = s.logCloser.Close()
	}
}

// graphicsFailure switches to software rendering where possible and
// explains the problem otherwise. On the first start the decision is not
// recorded and the copy is placed in the temporary folder, because no data
// folder has been chosen yet.
func (s *session) graphicsFailure(cause string) {
	slog.Error("graphics initialisation failed", "cause", cause, "software", softgl.Active())
	logDir := s.layout.Logs()
	if s.layout.FirstStart {
		logDir = setupDir()
	}
	if softgl.Supported() && !softgl.Active() {
		root := setupDir()
		st := state.State{}
		if !s.layout.FirstStart {
			root = s.layout.Root
			st, _ = state.Load(s.layout.StateFile())
		}
		if st.Rendering != state.RenderingHardware {
			if !s.layout.FirstStart {
				st.SoftwareFallback = true
				if err := state.Save(s.layout.StateFile(), st); err != nil {
					slog.Warn("saving rendering fallback failed", "err", err)
				}
			}
			s.release()
			err := relaunchSoftware(root)
			if err == nil {
				os.Exit(0)
			}
			slog.Error("switching to software rendering failed", "err", err)
		}
	}
	showAlert("StudioLauncher", graphicsHelp(cause, logging.Path(logDir)))
	os.Exit(3)
}

// setupDir holds the log file and, if needed, the software rendering copy
// on the first start, before a data folder has been chosen.
func setupDir() string { return filepath.Join(os.TempDir(), "StudioLauncher-setup") }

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
	removeVirtualCam()
	showInfo(buildinfo.AppName, "StudioLauncher wurde aus Startmenü und Apps-Liste entfernt. Programmdatei und Daten bleiben erhalten:\n"+
		"StudioLauncher was removed from the start menu and the list of apps. The program file and data are kept:\n\n"+exe)
	return 0
}

// removeVirtualCam removes the virtual camera that StudioLauncher set up
// (Windows) when StudioLauncher is removed from the list of apps, because
// it lives outside the data folder. Windows asks for administrator rights.
func removeVirtualCam() {
	if runtime.GOOS != "windows" {
		return
	}
	if st := virtualcam.Check("", ""); st != virtualcam.Ready && st != virtualcam.Outdated {
		return
	}
	self, err := appdir.ExecutablePath()
	if err != nil {
		return
	}
	proc, err := elevate.StartWith(self, nil, elevate.Tasks{RemoveVirtualCam: true})
	if err == nil {
		err = proc.Wait()
	}
	if err != nil {
		showAlert(buildinfo.AppName, "Die virtuelle Kamera konnte nicht entfernt werden.\n"+
			"The virtual camera could not be removed.\n\n"+err.Error())
	}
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

// relaunchSoftware starts a copy of the launcher, placed below root, that
// renders with Mesa.
func relaunchSoftware(root string) error {
	exe, err := appdir.ExecutablePath()
	if err != nil {
		return err
	}
	src := exe
	if _, sfx := selfExtracting(); sfx {
		// A self-extracting backup can be gigabytes large; only the
		// program part is copied. The copy still learns the original file
		// and opens the restore wizard for it.
		src = filepath.Join(root, "cache", "launcher-from-backup.exe")
		if err := os.MkdirAll(filepath.Dir(src), 0o755); err != nil {
			return err
		}
		if err := backup.ExtractLauncher(exe, src); err != nil {
			return err
		}
	}
	copyPath, err := softgl.Prepare(root, src)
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
