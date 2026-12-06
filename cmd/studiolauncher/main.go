// Command studiolauncher is a launcher and version manager for OBS Studio.
//
// Usage:
//
//	studiolauncher [options]
//
// Without options the launcher window opens. The data directory is
// resolved as described in package appdir; when none exists yet, the user
// chooses between this computer and a portable folder next to the program
// file, unless --local, --portable or --data-dir is given. When the
// executable is a self-extracting backup (see package backup), the restore
// wizard is shown instead of the main window unless --skip-restore or an
// option that prepares or starts a launch profile is given.
//
// The options, the work without window (--headless) and the exit codes
// are implemented in package cli; "studiolauncher --help" lists them.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/backup"
	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/cli"
	"github.com/StudioLauncher/StudioLauncher/internal/elevate"
	"github.com/StudioLauncher/StudioLauncher/internal/instance"
	"github.com/StudioLauncher/StudioLauncher/internal/integration"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/legal"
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
	o, err := cli.Parse(os.Args[1:])
	// Windows builds are GUI programs without console; output is only
	// possible after attaching to the console they were started from.
	console := true
	if err != nil || o.Console() {
		console = attachConsole()
	}
	if err != nil {
		report(fmt.Errorf("%w\nRun studiolauncher --help for the list of options", err), console)
		return cli.ExitUsage
	}

	if o.RunElevated != "" {
		return elevate.Run(o.RunElevated)
	}
	if o.Help {
		cli.Usage(os.Stdout)
		return cli.ExitOK
	}
	if o.Version {
		fmt.Println(strings.Join(slices.DeleteFunc([]string{buildinfo.AppName, buildinfo.Version, buildinfo.ShortCommit(), buildinfo.Date},
			func(s string) bool { return s == "" }), " "))
		return cli.ExitOK
	}
	if o.Licenses {
		if n := legal.Notices(); n != "" {
			fmt.Print(n)
		} else {
			fmt.Println("This build contains no third-party notices; release builds include them. See " + legal.DocsURL)
		}
		return cli.ExitOK
	}
	if o.Unregister {
		return runUnregister(o.Quiet)
	}

	fail := func(err error) int {
		report(err, console && o.Console())
		return cli.ExitStartup
	}
	layout, err := o.Layout()
	if err != nil {
		return fail(err)
	}
	if o.List != "" {
		return runList(layout, o)
	}
	if o.Location != "" {
		if err := layout.Writable(); err != nil {
			return fail(fmt.Errorf("the data folder %s cannot be used: %w", layout.Root, err))
		}
	}
	// A data folder chosen on the command line that holds no data yet is
	// created by this start, like a folder chosen in the first start dialog.
	fresh := !layout.FirstStart && !layout.HasData()

	sfxPath, sfx := selfExtracting()
	sfx = sfx && !o.SkipRestore && !o.Automation()
	if sfx {
		// The restore wizard installs StudioLauncher on this computer and
		// restores into its per-user data folder, unless a folder was
		// given explicitly.
		if o.DataDir == "" && o.Location == "" && os.Getenv(appdir.EnvHome) == "" {
			if local, err := appdir.LocalLayout(); err == nil {
				layout = local
			}
		}
		layout.FirstStart = false
	}
	s := &session{layout: layout, debug: o.Debug, console: !o.Headless || o.Debug}
	defer s.close()

	if layout.FirstStart && o.Headless {
		report(errors.New("StudioLauncher has no data folder yet; choose one with --local, --portable or --data-dir"), console)
		return cli.ExitUsage
	}
	if !o.Headless {
		logging.OnGraphicsFailure(s.graphicsFailure)
	}

	if layout.FirstStart {
		// Nothing is written to a data folder before the user has chosen
		// one; the log goes to the temporary folder until then.
		closer, err := logging.Setup(setupDir(), o.Debug, true)
		if err != nil {
			return fail(err)
		}
		s.logCloser = closer
		slog.Info("starting for the first time", "version", buildinfo.Version, "commit", buildinfo.ShortCommit(),
			"software_rendering", softgl.Active())
		ui.RunFirstStart(s.open, startup(o))
		slog.Info("exiting")
		return cli.ExitOK
	}

	if err := layout.Ensure(); err != nil {
		return fail(err)
	}
	if err := s.setupLogging(); err != nil {
		return fail(err)
	}

	// A system known to lack OpenGL switches to software rendering before
	// the window is created, which avoids a failed attempt on every start.
	if !o.Headless && softgl.Supported() && !softgl.Active() {
		if st, err := state.Load(layout.StateFile()); err == nil && st.WantsSoftwareRendering() {
			err := relaunchSoftware(layout.Root)
			if err == nil {
				return cli.ExitOK
			}
			slog.Error("switching to software rendering failed", "err", err)
		}
	}

	svc, backendErr, err := s.lockAndLoad()
	if errors.Is(err, instance.ErrLocked) {
		// A second start from the desktop ends silently, the window of
		// the running launcher is already there. Options of the command
		// line could not be carried out, which is reported.
		err := fmt.Errorf("another StudioLauncher uses the data folder %s; the options were not carried out", layout.Root)
		if o.Automation() {
			report(err, console && o.Console())
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		return cli.ExitLocked
	}
	if err != nil {
		return fail(err)
	}
	if o.Headless {
		return cli.Headless(svc, backendErr, o, cli.Env{
			Out: os.Stdout, Err: os.Stderr,
			ApplySettings:  ui.ApplySettings,
			DefaultProfile: ui.DefaultProfileName(),
		})
	}
	if sfx {
		slog.Info("self-extracting backup, starting restore wizard", "file", sfxPath)
		ui.RunRestore(svc, sfxPath)
		return cli.ExitOK
	}
	ui.Run(svc, backendErr, fresh, startup(o))
	slog.Info("exiting")
	return cli.ExitOK
}

// report shows an error where the user sees it: on the terminal, or in a
// message box when the program has no console (Windows, started from the
// desktop or a shortcut).
func report(err error, console bool) {
	if console || runtime.GOOS != "windows" {
		fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		return
	}
	showAlert(buildinfo.AppName, err.Error())
}

// startup converts the options into what the window does after it opened.
func startup(o cli.Options) ui.Startup {
	var st ui.Startup
	if len(o.Settings) > 0 || o.OBSVersion != "" {
		st.Settings = func(s *state.State) {
			for _, repo := range o.ApplySettings(s) {
				slog.Info("custom OBS source added from the command line", "source", repo)
			}
		}
	}
	if o.ChangesProfile() {
		req := o.SetupRequest()
		st.Setup = &req
		st.Start = o.Start
	}
	return st
}

// runList prints a list of --list. On the first start, when no data
// folder exists yet, the lists are read from a temporary folder, so that
// nothing is written to the locations the user chooses between.
func runList(layout appdir.Layout, o cli.Options) int {
	if layout.FirstStart {
		layout = appdir.Layout{Root: setupDir()}
	}
	// Log messages are only of interest when debugging.
	level := slog.LevelError
	if o.Debug {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))
	svc, backendErr := launch.New(layout)
	if svc.Runtimes != nil {
		if st, err := state.Load(layout.StateFile()); err == nil {
			ui.ApplySettings(svc, st)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := cli.List(ctx, os.Stdout, svc, backendErr, o); err != nil {
		fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		return cli.ExitFailed
	}
	return cli.ExitOK
}

// session holds the data directory of this process together with its log
// file and instance lock. On the first start the directory is only opened
// after the user has chosen it.
type session struct {
	layout appdir.Layout
	debug  bool
	// console also writes the log to the terminal.
	console   bool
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
	closer, err := logging.Setup(s.layout.Logs(), s.debug, s.console)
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
