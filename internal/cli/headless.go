package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
	"github.com/StudioLauncher/StudioLauncher/internal/vcredist"
)

// Env connects the command line with the parts of the launcher that this
// package does not import.
type Env struct {
	// Out receives results, Err progress, notes and errors.
	Out, Err io.Writer
	// ApplySettings passes the settings to the service: administrator
	// rights, virtual camera, StudioLauncher module with its translated
	// menu text and the repositories of custom builds.
	ApplySettings func(*launch.Service, state.State)
	// DefaultProfile is the name of the launch profile created when none
	// exists and none is named, as in the window.
	DefaultProfile string
}

// Headless prepares the launch profile of the options without window and,
// with --start, starts OBS and waits until it is closed, so that the
// temporary changes for the session are undone afterwards. It returns the
// exit code of the program. svc must hold the instance lock of its data
// folder.
func Headless(svc *launch.Service, backendErr error, o Options, env Env) int {
	h := &headless{svc: svc, o: o, env: env, p: &progress{w: env.Err, quiet: o.Quiet}}
	return h.run(backendErr)
}

type headless struct {
	svc *launch.Service
	o   Options
	env Env
	p   *progress
	// noted are the notes printed so far; the start repeats some notes of
	// the preparation.
	noted map[string]bool
}

func (h *headless) errorf(format string, args ...any) int {
	msg := fmt.Sprintf(format, args...)
	slog.Error("command line", "err", msg)
	fmt.Fprintln(h.env.Err, "Error: "+msg)
	return ExitFailed
}

func (h *headless) note(msg string) {
	if h.noted[msg] {
		return
	}
	if h.noted == nil {
		h.noted = map[string]bool{}
	}
	h.noted[msg] = true
	slog.Info("command line", "note", msg)
	fmt.Fprintln(h.env.Err, "Note: "+msg)
}

func (h *headless) info(format string, args ...any) {
	if !h.o.Quiet {
		fmt.Fprintf(h.env.Out, format+"\n", args...)
	}
}

func (h *headless) run(backendErr error) int {
	svc := h.svc
	if backendErr != nil || svc.Runtimes == nil {
		if backendErr == nil {
			backendErr = errors.New("OBS cannot be managed on this system")
		}
		return h.errorf("%v", backendErr)
	}
	st, err := state.Load(svc.Layout.StateFile())
	if err != nil {
		h.note(fmt.Sprintf("the settings could not be read (%v); the defaults are used", err))
		st = state.State{LastProfile: map[string]string{}}
	}
	for _, repo := range h.o.ApplySettings(&st) {
		h.note("added " + repo + " to the OBS sources")
	}
	// Saving also marks a new data folder as used.
	if err := state.Save(svc.Layout.StateFile(), st); err != nil {
		return h.errorf("save settings: %v", err)
	}
	if h.env.ApplySettings != nil {
		h.env.ApplySettings(svc, st)
	}
	svc.CleanupStale()

	// Ctrl+C or a termination request (for example by a service manager)
	// cancels downloads. Once OBS runs, the first one only announces that
	// the launcher waits for OBS, see wait.
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sig)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	watching := make(chan struct{})
	stopWatch := sync.OnceFunc(func() { close(watching) })
	defer stopWatch()
	go func() {
		select {
		case <-sig:
			cancel()
		case <-watching:
		}
	}()

	if err := svc.RefreshCatalog(ctx, st.ExtraCatalogs, !st.OfflineCatalog); err != nil {
		h.note(fmt.Sprintf("not every plugin catalog could be loaded: %v", err))
	}
	sp, err := svc.Spaces.Default()
	if err != nil {
		return h.errorf("open the user space: %v", err)
	}
	r, err := svc.Setup(ctx, &sp, h.o.SetupRequest(), launch.SetupOptions{
		LastProfile:        st.LastProfile[sp.ID],
		DefaultProfile:     h.env.DefaultProfile,
		SelectedVersion:    st.SelectedVersion,
		IncludePrereleases: st.IncludePrereleases,
		InstallPlugins:     !h.o.Start,
	}, h.p.setup)
	for _, n := range r.Notices {
		h.note(n.String())
	}
	if ctx.Err() != nil {
		fmt.Fprintln(h.env.Err, "Interrupted.")
		return ExitInterrupted
	}
	if err != nil {
		msg := err.Error()
		if strings.HasPrefix(msg, "unknown plugins:") {
			msg += " (see --list plugins)"
		}
		return h.errorf("%s", msg)
	}
	if st.LastProfile == nil {
		st.LastProfile = map[string]string{}
	}
	st.LastProfile[sp.ID] = r.Profile.ID
	st.SelectedVersion = r.OBS.Version.String()
	if err := state.Save(svc.Layout.StateFile(), st); err != nil {
		return h.errorf("save settings: %v", err)
	}
	created := ""
	if r.Created {
		created = " (created)"
	}
	h.info("Launch profile %q%s: OBS %s, %s.", r.Profile.Name, created, r.OBS.Version.Display(), pluginSummary(r.Profile.Plugins))
	if !h.o.Start {
		return ExitOK
	}

	if code := h.ensureRuntime(ctx); code != ExitOK {
		return code
	}
	sess, err := svc.Start(ctx, &sp, r.Profile, r.OBS, func(name string, done, total int64) {
		h.p.report("Downloading plugin "+name, done, total, true)
	})
	stopWatch()
	if err != nil {
		if ctx.Err() != nil {
			fmt.Fprintln(h.env.Err, "Interrupted.")
			return ExitInterrupted
		}
		return h.errorf("OBS could not be started: %v", err)
	}
	for _, n := range sess.Warnings {
		h.note(n.String())
	}
	h.info("OBS is running. StudioLauncher waits until it is closed.")
	return h.wait(sess, sig)
}

// wait blocks until the OBS session has ended and cleaned up. The first
// interruption is only reported: OBS usually receives it as well and
// closes, and the launcher must outlive it to undo the session changes. A
// second interruption ends the launcher at once; the next start cleans up.
func (h *headless) wait(sess *launch.Session, sig <-chan os.Signal) int {
	interrupted := false
	for {
		select {
		case <-sess.Done():
			if err := sess.Wait(); err != nil {
				h.note(fmt.Sprintf("the session was not cleaned up completely: %v", err))
			}
			if len(sess.NotLoaded) > 0 {
				h.note("OBS did not load these custom plugins: " + strings.Join(sess.NotLoaded, ", "))
			}
			if sess.ExitCode != 0 {
				fmt.Fprintf(h.env.Err, "OBS ended with exit code %d.\n", sess.ExitCode)
				return ExitOBSError
			}
			h.info("OBS was closed.")
			return ExitOK
		case <-sig:
			if interrupted {
				fmt.Fprintln(h.env.Err, "Interrupted; the next start of StudioLauncher cleans up.")
				return ExitInterrupted
			}
			interrupted = true
			fmt.Fprintln(h.env.Err, "Waiting for OBS to close; interrupt again to quit at once.")
		}
	}
}

// runtimeMissing reports whether the Visual C++ runtime is missing; tests
// replace it so that they never install it.
var runtimeMissing = vcredist.Missing

// ensureRuntime installs the Visual C++ runtime that OBS needs on Windows
// when it is missing. Windows asks for administrator rights unless the
// launcher has them.
func (h *headless) ensureRuntime(ctx context.Context) int {
	if !runtimeMissing() {
		return ExitOK
	}
	h.info("Installing the Microsoft Visual C++ Redistributable, which OBS needs.")
	dest := filepath.Join(h.svc.Layout.Cache(), "vc_redist.x64.exe")
	code, err := vcredist.Install(ctx, dest, func(done, total int64) {
		h.p.report("Downloading the Visual C++ Redistributable", done, total, true)
	}, nil)
	slog.Info("Visual C++ Redistributable installation", "exit_code", code, "err", err)
	switch {
	case err != nil:
		return h.errorf("the Visual C++ Redistributable could not be installed (%v); install it from %s", err, vcredist.URL)
	case !vcredist.Succeeded(code):
		return h.errorf("the installer of the Visual C++ Redistributable ended with code %d; install it from %s", code, vcredist.URL)
	case vcredist.RestartRequired(code):
		h.note("the Visual C++ Redistributable asks for a restart of Windows; if OBS does not start, restart the computer")
	case vcredist.Missing():
		return h.errorf("the Visual C++ Redistributable is still missing after the installation; install it from %s", vcredist.URL)
	}
	return ExitOK
}

func pluginSummary(ids []string) string {
	switch len(ids) {
	case 0:
		return "no plugins"
	case 1:
		return "plugin " + ids[0]
	}
	return "plugins " + strings.Join(ids, ", ")
}

// progress prints download and installation progress in steps of ten
// percent, so that the output stays readable in log files.
type progress struct {
	w     io.Writer
	quiet bool
	what  string
	step  int64
}

// setup is the launch.SetupProgress of Headless.
func (p *progress) setup(stage, name string, done, total int64) {
	switch stage {
	case "download":
		p.report("Downloading OBS "+name, done, total, true)
	case "extract":
		p.report("Unpacking OBS "+name, done, total, false)
	case "flatpak":
		p.report("Installing OBS "+name+" from Flathub (the first installation takes several minutes)", done, total, false)
	case "plugin":
		p.report("Downloading plugin "+name, done, total, true)
	}
}

// report prints what with the progress when it reached a new step. bytes
// marks done and total as byte counts.
func (p *progress) report(what string, done, total int64, bytes bool) {
	if p.quiet || p.w == nil {
		return
	}
	if what != p.what {
		p.what, p.step = what, -1
	}
	if total <= 0 {
		if p.step < 0 {
			p.step = 0
			fmt.Fprintln(p.w, what+" ...")
		}
		return
	}
	step := min(done*10/total, 10)
	if step == p.step {
		return
	}
	p.step = step
	if bytes {
		fmt.Fprintf(p.w, "%s: %3d %% (%s of %s)\n", what, step*10, fsutil.HumanSize(done), fsutil.HumanSize(total))
		return
	}
	fmt.Fprintf(p.w, "%s: %3d %%\n", what, step*10)
}
