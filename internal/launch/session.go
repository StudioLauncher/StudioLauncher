package launch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/download"
	"github.com/StudioLauncher/StudioLauncher/internal/elevate"
	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/obsplugin"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
	"github.com/StudioLauncher/StudioLauncher/internal/virtualcam"
)

// Session is a running OBS process started from a launch profile.
type Session struct {
	// Warnings lists non-fatal problems, e.g. plugins that are not
	// available for the selected OBS version and were skipped.
	Warnings []Notice
	// NotLoaded lists the names of custom plugins that OBS did not load in
	// this session. It is valid after the session has ended.
	NotLoaded []string
	// ExitCode is the exit code of OBS. It is valid after the session has
	// ended; OBS reports crashes with a code other than 0.
	ExitCode int

	done   chan struct{}
	err    error
	runDir string
}

// Wait blocks until OBS has exited and the session has been cleaned up.
func (s *Session) Wait() error {
	<-s.done
	return s.err
}

// Done returns a channel that is closed when the session has ended.
func (s *Session) Done() <-chan struct{} { return s.done }

// PluginProgress reports plugin downloads before a launch.
type PluginProgress func(pluginName string, done, total int64)

// resolvePlugins makes sure every plugin of the profile is available for
// inst and returns what the backend needs.
//
// For plugins from the store the release is chosen as follows: a release
// pinned in the profile is used even if the catalog does not list it as
// compatible (the user chose it deliberately; a warning is returned).
// Otherwise the newest compatible release from the catalog is installed,
// falling back to an already installed compatible release when the
// download fails. Plugins installed system wide by other software are added
// unless the profile disables them.
func (s *Service) resolvePlugins(ctx context.Context, prof space.Profile, inst obsruntime.Installed, p PluginProgress) (req obsruntime.LaunchRequest, warnings []Notice, err error) {
	platform := s.Runtimes.Backend.PluginPlatform()
	cat := s.Catalog()
	selected := map[string]bool{}
	var custom []string
	for _, id := range prof.Plugins {
		if strings.HasPrefix(id, plugin.LocalIDPrefix) {
			continue
		}
		if strings.HasPrefix(id, plugin.CustomIDPrefix) {
			custom = append(custom, strings.TrimPrefix(id, plugin.CustomIDPrefix))
			continue
		}
		selected[id] = true
		entry, inCatalog := cat.Find(id)
		if inCatalog && !entry.Supports(platform) {
			// The profile may come from another system; the plugin stays
			// in it for use there.
			warnings = append(warnings, notice("notice.plugin.othersystem",
				"{{.Plugin}} is only available for {{.Systems}} and is not loaded on this system.",
				map[string]any{"Plugin": entry.Name, "Systems": entry.SystemNames()}))
			continue
		}

		if platform == plugin.PlatformFlatpak {
			if !inCatalog {
				warnings = append(warnings, notice("notice.plugin.unlisted", "The plugin {{.Plugin}} is no longer listed in the catalog and was skipped.", map[string]any{"Plugin": id}))
				continue
			}
			fp, warn, err := s.deployExtension(ctx, entry, prof.PluginVersions[id], inst, p)
			warnings = append(warnings, warn...)
			if err != nil {
				return req, warnings, err
			}
			if fp != nil {
				req.FlatpakPlugins = append(req.FlatpakPlugins, *fp)
			}
			continue
		}

		got, warn, err := s.resolveStorePlugin(ctx, id, entry, inCatalog, prof.PluginVersions[id], platform, inst, p)
		warnings = append(warnings, warn...)
		if err != nil {
			return req, warnings, err
		}
		if got != nil {
			req.Plugins = append(req.Plugins, *got)
		}
	}

	modules := map[string]bool{}
	for _, pl := range req.Plugins {
		modules[pl.Module] = true
	}
	for _, m := range req.FlatpakPlugins {
		modules[m.Module] = true
	}
	if platform != plugin.PlatformFlatpak {
		for _, lp := range s.LocalPlugins() {
			if !prof.LocalEnabled(lp.ID) {
				continue
			}
			if modules[lp.Module] {
				warnings = append(warnings, notice("notice.plugin.localdup", "{{.Plugin}} is installed on this computer and selected from the catalog; the catalog version is used.", map[string]any{"Plugin": lp.Name}))
				continue
			}
			modules[lp.Module] = true
			req.Plugins = append(req.Plugins, lp)
		}
	}
	for _, id := range custom {
		c, err := s.Custom.Get(id)
		if err != nil {
			warnings = append(warnings, notice("notice.custom.missing", "A custom plugin of the profile no longer exists and was skipped.", nil))
			continue
		}
		mods, err := c.Modules(platform)
		if err != nil || len(mods) == 0 {
			warnings = append(warnings, notice("notice.custom.empty", "The custom plugin {{.Plugin}} contains no plugin file and was skipped. Place the plugin files in its folder.", map[string]any{"Plugin": c.Name}))
			continue
		}
		if known, loaded := c.Result(inst.Version); known && !loaded {
			warnings = append(warnings, notice("notice.custom.failed", "OBS {{.OBS}} did not load the custom plugin {{.Plugin}} last time. It is loaded again; check the OBS log if it is still missing.", map[string]any{"Plugin": c.Name, "OBS": inst.Version.Display()}))
		}
		for _, m := range mods {
			if modules[m.Module] {
				warnings = append(warnings, notice("notice.custom.dup", "The custom plugin {{.Plugin}} provides the module {{.Module}}, which another selected plugin already provides. The custom plugin is skipped.", map[string]any{"Plugin": c.Name, "Module": m.Module}))
				continue
			}
			modules[m.Module] = true
			req.Plugins = append(req.Plugins, m)
		}
	}

	if platform == plugin.PlatformFlatpak {
		for _, e := range cat.Plugins {
			if !selected[e.ID] && e.Module != "" && e.Supports(platform) {
				req.FlatpakDisabled = append(req.FlatpakDisabled, e.Module)
			}
		}
	}
	return req, warnings, nil
}

// deployExtension installs the Flatpak extension of entry into inst and
// switches it to the build of the version the profile selects: the version
// pinned in the profile, otherwise the newest release the catalog lists
// for the OBS version. If the catalog lists no compatible release, an
// installed build is kept as it is. It returns nil when the plugin has to
// be skipped.
func (s *Service) deployExtension(ctx context.Context, entry plugin.Entry, pinned string, inst obsruntime.Installed, p PluginProgress) (*obsruntime.FlatpakPlugin, []Notice, error) {
	var warnings []Notice
	ref := entry.FlatpakRef()
	noBuild := func() []Notice {
		return append(warnings, notice("notice.plugin.noflatpak", "{{.Plugin}} is not available as Flatpak extension for OBS {{.OBS}}.", map[string]any{"Plugin": entry.Name, "OBS": inst.Version.Display()}))
	}
	if ref == "" {
		return nil, noBuild(), nil
	}
	r := obsruntime.ExtensionRequest{Ref: ref}
	switch best, ok := entry.Best(plugin.PlatformFlatpak, inst.Version); {
	case pinned != "":
		r.Version, r.Pinned, r.Commits = pinned, true, entry.FlatpakCommits(pinned)
	case ok:
		r.Version, r.Commits = best.Release.Version, entry.FlatpakCommits(best.Release.Version)
	default:
		r.Keep = true
	}
	if p != nil {
		p(entry.Name, 0, -1)
	}
	ext, err := s.Runtimes.DeployExtension(ctx, inst, r)
	data := map[string]any{"Plugin": entry.Name, "Version": r.Version, "Installed": ext.Label(), "OBS": inst.Version.Display()}
	switch {
	case err == nil:
		if r.Keep {
			warnings = append(warnings, notice("notice.plugin.flatpakkept", "{{.Plugin}}: the catalog lists no build for OBS {{.OBS}}; the installed version {{.Installed}} is kept.", data))
		}
	case errors.Is(err, obsruntime.ErrExtensionMissing):
		return nil, noBuild(), nil
	case errors.Is(err, obsruntime.ErrExtensionVersionUnknown):
		slog.Warn("no build of the pinned plugin version", "ref", ref, "version", pinned, "err", err)
		warnings = append(warnings, notice("notice.plugin.flatpakpinunknown", "{{.Plugin}} {{.Version}} chosen in the profile is not known as Flathub build; version {{.Installed}} is used.", data))
	case errors.Is(err, obsruntime.ErrExtensionNotUpdated) && ext.Commit != "":
		slog.Warn("plugin extension not switched", "ref", ref, "err", err)
		if r.Version != "" {
			warnings = append(warnings, notice("notice.plugin.flatpakswitchfailed", "{{.Plugin}} could not be switched to version {{.Version}} (is Flathub reachable?); version {{.Installed}} is used.", data))
		} else {
			warnings = append(warnings, notice("notice.plugin.flatpaknoupdate", "{{.Plugin}} could not be updated (is Flathub reachable?); the installed version {{.Installed}} is used.", data))
		}
	default:
		return nil, warnings, fmt.Errorf("install %s: %w", entry.Name, err)
	}
	return &obsruntime.FlatpakPlugin{Module: entry.Module, Ref: ref}, warnings, nil
}

// resolveStorePlugin returns the store plugin to load for one plugin id of
// a profile, or nil when it has to be skipped.
func (s *Service) resolveStorePlugin(ctx context.Context, id string, entry plugin.Entry, inCatalog bool, pinned, platform string, inst obsruntime.Installed, p PluginProgress) (*plugin.Installed, []Notice, error) {
	var warnings []Notice
	name := id
	if inCatalog {
		name = entry.Name
	}
	obs := inst.Version

	if pinned != "" {
		if inCatalog {
			if c, ok := entry.Select(platform, obs, pinned); ok && c.Release.Version == pinned {
				if !c.Compatible {
					warnings = append(warnings, notice("notice.plugin.pinned", "{{.Plugin}} {{.Version}} is not listed as compatible with OBS {{.OBS}}; it is loaded because it was chosen in the profile.", map[string]any{"Plugin": name, "Version": pinned, "OBS": obs.String()}))
				}
				got, err := s.Plugins.Install(ctx, c.Candidate, progressFor(p, name))
				if err == nil {
					return &got, warnings, nil
				}
				slog.Warn("installing pinned plugin version failed", "plugin", id, "version", pinned, "err", err)
			}
		}
		if have, ok := s.Plugins.ResolveVersion(id, platform, pinned, obs); ok {
			if !have.Compatible(obs) {
				warnings = append(warnings, notice("notice.plugin.pinned", "{{.Plugin}} {{.Version}} is not listed as compatible with OBS {{.OBS}}; it is loaded because it was chosen in the profile.", map[string]any{"Plugin": name, "Version": pinned, "OBS": obs.String()}))
			}
			return &have, warnings, nil
		}
		warnings = append(warnings, notice("notice.plugin.pinmissing", "{{.Plugin}} {{.Version}} chosen in the profile is not available; the automatic choice is used.", map[string]any{"Plugin": name, "Version": pinned}))
	}

	if inCatalog {
		if c, ok := entry.Best(platform, obs); ok {
			got, err := s.Plugins.Install(ctx, c, progressFor(p, name))
			if err == nil {
				return &got, warnings, nil
			}
			if have, ok := s.Plugins.Resolve(id, platform, obs); ok {
				slog.Warn("plugin download failed, using installed version", "plugin", id, "err", err)
				return &have, warnings, nil
			}
			return nil, warnings, fmt.Errorf("install %s: %w", name, err)
		}
	}
	if have, ok := s.Plugins.Resolve(id, platform, obs); ok {
		return &have, warnings, nil
	}
	if !inCatalog {
		return nil, append(warnings, notice("notice.plugin.unknown", "The plugin {{.Plugin}} is not installed and not listed in the catalog.", map[string]any{"Plugin": id})), nil
	}
	return nil, append(warnings, notice("notice.plugin.norelease", "{{.Plugin}} has no release for OBS {{.OBS}} on this platform; choose a version in the profile to load it anyway.", map[string]any{"Plugin": name, "OBS": obs.String()})), nil
}

func progressFor(p PluginProgress, name string) download.Progress {
	if p == nil {
		return nil
	}
	return func(done, total int64) { p(name, done, total) }
}

// Start prepares and starts OBS for prof in sp using inst. The returned
// session ends when OBS exits; temporary files and links are removed
// automatically at that point.
func (s *Service) Start(ctx context.Context, sp *space.Space, prof space.Profile, inst obsruntime.Installed, p PluginProgress) (*Session, error) {
	if s.Runtimes == nil {
		return nil, obsruntime.ErrUnsupported
	}
	root := sp.OBS()
	if _, err := root.EnsureProfile(prof.OBSProfile); err != nil {
		return nil, err
	}
	if _, err := root.EnsureSceneCollection(prof.SceneCollection); err != nil {
		return nil, err
	}
	if err := s.SyncAssetsRoot(sp); err != nil {
		return nil, fmt.Errorf("update media paths: %w", err)
	}
	kept := backupProfileBeforeUpgrade(sp, prof, inst.Version)
	if err := backupBeforeUpgrade(sp, inst.Version); err != nil {
		return nil, fmt.Errorf("back up OBS configuration: %w", err)
	}

	req, warnings, err := s.resolvePlugins(ctx, prof, inst, p)
	if err != nil {
		return nil, err
	}
	warnings = append(kept, warnings...)

	// The plugin folder of a space keeps its place between sessions, so
	// that paths to plugin files chosen in OBS stay valid. Only one OBS
	// runs at a time; a folder left over by a crash is replaced.
	runDir := filepath.Join(s.Layout.Run(), sp.ID)
	if err := fsutil.RemoveTree(runDir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return nil, err
	}
	s.repairPaths(sp, inst, req.Plugins, runDir)
	req.ConfigDir = sp.ConfigDir()
	req.OBSConfig = root
	req.SpaceRoot = sp.Root
	req.XDGDir = sp.XDGDir()
	req.Profile = prof.OBSProfile
	req.Collection = prof.SceneCollection
	req.RunDir = runDir
	s.addOBSModule(&req, sp)

	prep, err := s.Runtimes.Backend.Prepare(ctx, inst, req)
	if err != nil {
		_ = fsutil.RemoveTree(runDir)
		return nil, err
	}
	slog.Info("starting OBS", "version", inst.Version.String(), "space", sp.ID, "profile", prof.Name,
		"plugins", len(req.Plugins)+len(req.FlatpakPlugins), "elevated", s.elevate())
	proc, notes, err := s.startProcess(prep)
	warnings = append(warnings, notes...)
	if err != nil {
		_ = prep.Cleanup()
		_ = fsutil.RemoveTree(runDir)
		return nil, fmt.Errorf("start OBS: %w", err)
	}

	if err := s.Runtimes.Touch(inst.Version.String()); err != nil {
		slog.Warn("could not record version usage", "err", err)
	}
	s.touchProfile(sp, prof.ID, inst.Version)

	sess := &Session{Warnings: warnings, done: make(chan struct{}), runDir: runDir}
	started := time.Now()
	go func() {
		defer close(sess.done)
		waitErr := proc.Wait()
		// Cleanup comes first: it may move the configuration, which holds
		// the OBS log, back into the space.
		cleanErr := prep.Cleanup()
		sess.NotLoaded = s.recordLoadResults(filepath.Join(string(root), "logs"), started, inst, req.Plugins)
		rmErr := fsutil.RemoveTree(runDir)
		var exitErr interface{ ExitCode() int }
		if errors.As(waitErr, &exitErr) {
			sess.ExitCode = exitErr.ExitCode()
			slog.Info("OBS exited", "code", sess.ExitCode)
			waitErr = nil // OBS reports crashes itself; a non-zero code is not a launcher error
		}
		sess.err = errors.Join(waitErr, cleanErr, rmErr)
		if sess.err != nil {
			slog.Warn("session ended with errors", "err", sess.err)
		}
	}()
	return sess, nil
}

// touchProfile records when and with which OBS version the profile id was
// last started.
func (s *Service) touchProfile(sp *space.Space, id string, v obsver.Version) {
	ps, err := sp.LoadProfiles()
	if err != nil {
		return
	}
	for i := range ps {
		if ps[i].ID == id {
			ps[i].LastUsed = time.Now()
			ps[i].LastOBSVersion = v.String()
			ps[i].StartOBSVersion = v.String()
		}
	}
	_ = sp.SaveProfiles(ps)
}

// keepBackups is the number of configuration snapshots kept per space.
const keepBackups = 5

// backupBeforeUpgrade copies the OBS profiles and scene collections of sp
// before a newer OBS version than the last one used starts for the first
// time. Newer OBS versions may migrate files to formats that older versions
// do not read; the snapshot makes switching back safe.
func backupBeforeUpgrade(sp *space.Space, v obsver.Version) error {
	last, err := obsver.Parse(sp.Meta.LastOBSVersion)
	if err == nil && last.Less(v) {
		src := filepath.Join(string(sp.OBS()), "basic")
		if _, statErr := os.Stat(src); statErr == nil {
			name := time.Now().Format("20060102-150405") + "-obs-" + last.String()
			dst := filepath.Join(sp.BackupsDir(), name, "basic")
			if err := fsutil.CopyDir(src, dst); err != nil {
				return err
			}
			slog.Info("configuration backed up before upgrade", "from", last.String(), "to", v.String(), "path", dst)
			pruneBackups(sp.BackupsDir(), keepBackups)
		}
	}
	if sp.Meta.LastOBSVersion != v.String() {
		sp.Meta.LastOBSVersion = v.String()
		return sp.SaveMeta()
	}
	return nil
}

// pruneBackups removes the oldest snapshots so that at most keep remain.
// Snapshot names start with a timestamp, so lexical order is age order.
func pruneBackups(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for len(names) > keep {
		_ = fsutil.RemoveTree(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}

// addOBSModule adds the StudioLauncher module, which offers the assets
// folder in the Tools menu of OBS, when it is enabled and part of this
// build. Problems are logged; OBS starts without the module then.
func (s *Service) addOBSModule(req *obsruntime.LaunchRequest, sp *space.Space) {
	platform := s.Runtimes.Backend.PluginPlatform()
	if s.OBSMenuText == "" || !obsplugin.Available(platform) {
		return
	}
	for _, p := range req.Plugins {
		if p.Module == obsplugin.Module {
			return
		}
	}
	mod, err := obsplugin.Install(filepath.Join(s.Layout.Root, "obs-module"), platform)
	if err != nil {
		slog.Warn("StudioLauncher module not available", "err", err)
		return
	}
	req.Plugins = append(req.Plugins, mod)
	req.Env = append(req.Env, obsplugin.Env(s.OBSMenuText, sp.AssetsDir())...)
}

// recordLoadResults reads the OBS log of the session that started at
// started and records for every custom plugin whether OBS loaded all of
// its modules. It returns the names of custom plugins that were not
// loaded. Without a complete log (OBS crashed during start) nothing is
// recorded.
func (s *Service) recordLoadResults(logDir string, started time.Time, inst obsruntime.Installed, plugins []plugin.Installed) []string {
	byCustom := map[string][]string{}
	names := map[string]string{}
	for _, p := range plugins {
		if id, ok := strings.CutPrefix(p.ID, plugin.CustomIDPrefix); ok {
			byCustom[id] = append(byCustom[id], p.Module)
			names[id] = p.Name
		}
	}
	if len(byCustom) == 0 {
		return nil
	}
	// The log file is created when OBS starts; allow for clock granularity.
	file := plugin.NewestLog(logDir, started.Add(-2*time.Second))
	if file == "" {
		return nil
	}
	info, err := plugin.ReadLog(file)
	if err != nil || !info.Complete {
		return nil
	}
	var failed []string
	for id, mods := range byCustom {
		loaded := true
		for _, m := range mods {
			if !info.Loaded[m] {
				loaded = false
			}
		}
		if err := s.Custom.Record(id, inst.Version, loaded); err != nil {
			slog.Warn("recording custom plugin result failed", "plugin", id, "err", err)
		}
		slog.Info("custom plugin", "plugin", id, "obs", inst.Version.String(), "loaded", loaded)
		if !loaded {
			failed = append(failed, names[id])
		}
	}
	sort.Strings(failed)
	return failed
}

// elevate reports whether OBS is started with administrator rights: the
// setting is on, the platform supports it and the launcher does not run
// elevated itself (then OBS inherits the rights anyway).
func (s *Service) elevate() bool {
	return s.OBSElevated && elevate.Supported() && !elevate.IsElevated()
}

// startProcess starts the prepared OBS command, with administrator rights
// if configured. If the user declines the UAC prompt, OBS starts with
// normal rights and a notice says so.
func (s *Service) startProcess(prep *obsruntime.Prepared) (elevate.Process, []Notice, error) {
	tasks, notes := s.virtualCam()
	if s.elevate() {
		self, err := appdir.ExecutablePath()
		if err == nil {
			proc, err := elevate.StartWith(self, prep.Cmd, tasks)
			switch {
			case err == nil:
				return proc, notes, nil
			case errors.Is(err, elevate.ErrCancelled):
				slog.Info("administrator rights declined, starting OBS normally")
				note := notice("notice.admin.declined", "OBS runs without administrator rights because the request was declined. OBS cannot raise its GPU priority then.", nil)
				if err := prep.Cmd.Start(); err != nil {
					return nil, nil, err
				}
				return prep.Cmd, []Notice{note}, nil
			default:
				slog.Warn("starting OBS with administrator rights failed", "err", err)
			}
		}
	}
	if !tasks.Empty() {
		notes = append(notes, virtualCamSetupNotice())
	}
	if err := prep.Cmd.Start(); err != nil {
		return nil, nil, err
	}
	return prep.Cmd, notes, nil
}

// NoticeVirtualCamLinux is the key of the notice that the kernel module of
// the virtual camera is missing (Linux). The user interface links the
// installation guide with it. virtualCam spells the key out, because the
// translation check reads the keys from the notice calls.
const NoticeVirtualCamLinux = "notice.virtualcam.linux"

// virtualCam decides what to do for the virtual camera before a start of
// OBS (see package virtualcam). On Windows the filter of the newest
// installed OBS version is set up when it is missing or outdated: by the
// elevated helper together with the start, directly when the launcher has
// administrator rights, otherwise a notice points to the settings. On Linux
// a missing kernel module is reported once per launcher session.
func (s *Service) virtualCam() (elevate.Tasks, []Notice) {
	if !s.VirtualCam || !virtualcam.Supported() {
		return elevate.Tasks{}, nil
	}
	if runtime.GOOS != "windows" {
		if s.virtualCamHinted || virtualcam.Check("", "") != virtualcam.Missing {
			return elevate.Tasks{}, nil
		}
		s.virtualCamHinted = true
		return elevate.Tasks{}, []Notice{notice("notice.virtualcam.linux",
			"The virtual camera of OBS needs the kernel module v4l2loopback, which is not installed. Install the v4l2loopback package of your distribution (with Secure Boot, the module must be signed); OBS loads it when the virtual camera starts.", nil)}
	}
	m64, m32, ok := s.VirtualCamModules()
	if !ok {
		return elevate.Tasks{}, nil
	}
	switch virtualcam.Check(m64, m32) {
	case virtualcam.Ready, virtualcam.Foreign, virtualcam.Unsupported:
		return elevate.Tasks{}, nil
	}
	if elevate.IsElevated() {
		if err := virtualcam.Install(m64, m32); err != nil {
			slog.Warn("setting up the virtual camera failed", "err", err)
			return elevate.Tasks{}, []Notice{notice("notice.virtualcam.failed", "The virtual camera could not be set up: {{.Error}}", map[string]any{"Error": err.Error()})}
		}
		return elevate.Tasks{}, nil
	}
	slog.Info("virtual camera will be set up", "module", m64)
	return elevate.Tasks{VirtualCam64: m64, VirtualCam32: m32}, nil
}

// virtualCamSetupNotice explains how to set up the virtual camera when OBS
// is started without administrator rights.
func virtualCamSetupNotice() Notice {
	return notice("notice.virtualcam.setup",
		"The virtual camera of OBS is not set up on this computer yet. Set it up in the settings; Windows asks for administrator rights once.", nil)
}

// VirtualCamModules returns the virtual camera modules of the newest
// installed OBS version (Windows).
func (s *Service) VirtualCamModules() (m64, m32 string, ok bool) {
	if s.Runtimes == nil {
		return "", "", false
	}
	newest, ok := s.Runtimes.Latest(true)
	if !ok {
		return "", "", false
	}
	return virtualcam.FindModules(newest.Path)
}
