package obsruntime

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/download"
	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

// Flathub coordinates of OBS Studio.
const (
	FlatpakAppID        = "com.obsproject.Studio"
	flathubRemote       = "flathub"
	flathubURL          = "https://dl.flathub.org/repo/flathub.flatpakrepo"
	flathubBetaRemote   = "flathub-beta"
	flathubBetaURL      = "https://dl.flathub.org/beta-repo/flathub-beta.flatpakrepo"
	flatpakStableBranch = "stable"
	flatpakBetaBranch   = "beta"
)

// Runner executes the flatpak command. It exists so that tests can replace
// the real binary.
type Runner func(ctx context.Context, env []string, args ...string) ([]byte, error)

// ExecRunner runs the flatpak binary found in PATH.
func ExecRunner(ctx context.Context, env []string, args ...string) ([]byte, error) {
	bin, err := exec.LookPath("flatpak")
	if err != nil {
		return nil, ErrFlatpakMissing
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("flatpak %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// ErrFlatpakMissing is returned when the flatpak command is not available.
var ErrFlatpakMissing = errors.New("flatpak is not installed; install it from your distribution (see https://flatpak.org/setup/)")

// FlatpakBackend manages OBS versions from Flathub (Linux).
//
// Flatpak can deploy only one commit of an application per installation.
// To keep several OBS versions side by side, every version therefore gets
// its own installation directory, selected through FLATPAK_USER_DIR. The
// runtime is downloaded into each installation; this costs disk space but
// keeps versions fully independent, so removing one never affects another.
type FlatpakBackend struct {
	Dir string // root for all installations
	Run Runner
	// Releases lists OBS versions (GitHub releases of the OBS project).
	Releases *ghrelease.Client
	// ReleaseMaxAge limits how often the release list is refreshed.
	ReleaseMaxAge time.Duration
	// Downloads, HTTP and UserAgent are used for Flatpak bundles of custom
	// builds.
	Downloads string
	HTTP      *http.Client
	UserAgent string

	mu    sync.Mutex
	extMu sync.Mutex // extensions.json
}

// Name implements Backend.
func (b *FlatpakBackend) Name() string { return "flatpak" }

// PluginPlatform implements Backend.
func (b *FlatpakBackend) PluginPlatform() string { return plugin.PlatformFlatpak }

// flatpakTimeout bounds a single flatpak invocation. Installations download
// several hundred megabytes; metadata queries finish in seconds.
const flatpakTimeout = 30 * time.Minute

func (b *FlatpakBackend) run(ctx context.Context, installDir string, args ...string) ([]byte, error) {
	r := b.Run
	if r == nil {
		r = ExecRunner
	}
	ctx, cancel := context.WithTimeout(ctx, flatpakTimeout)
	defer cancel()
	// The output of flatpak is parsed by field names such as "Commit:" and
	// "History:", which flatpak translates into the user's language. The
	// C locale keeps the output stable; OBS itself is started with the
	// user's locale (see Prepare).
	env := append(withoutLocale(os.Environ()), "FLATPAK_USER_DIR="+installDir, "LC_ALL=C", "LANGUAGE=")
	start := time.Now()
	out, err := r(ctx, env, args...)
	slog.Info("flatpak", "args", strings.Join(args, " "), "dir", installDir, "duration", time.Since(start).Round(time.Millisecond), "err", err)
	return out, err
}

// withoutLocale removes locale variables so that the values appended by the
// caller take effect regardless of the user's environment.
func withoutLocale(env []string) []string {
	out := env[:0:0]
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		if k == "LC_ALL" || k == "LANGUAGE" || k == "LC_MESSAGES" {
			continue
		}
		out = append(out, kv)
	}
	return out
}

func (b *FlatpakBackend) catalogDir() string { return filepath.Join(b.Dir, ".catalog") }

func (b *FlatpakBackend) ensureRemotes(ctx context.Context, installDir string, beta bool) error {
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return err
	}
	if _, err := b.run(ctx, installDir, "--user", "remote-add", "--if-not-exists", flathubRemote, flathubURL); err != nil {
		return err
	}
	if beta {
		if _, err := b.run(ctx, installDir, "--user", "remote-add", "--if-not-exists", flathubBetaRemote, flathubBetaURL); err != nil {
			return err
		}
	}
	return nil
}

// infoBlock is one "Key: value" block of `flatpak remote-info` output.
type infoBlock map[string]string

// parseRemoteInfo splits the output of `flatpak remote-info --log` into the
// header block (current commit) and the history entries.
func parseRemoteInfo(out []byte) (head infoBlock, history []infoBlock) {
	head = infoBlock{}
	cur := head
	inHistory := false
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if line == "History:" {
			inHistory = true
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if inHistory && k == "Commit" {
			cur = infoBlock{}
			history = append(history, cur)
		}
		cur[k] = v
	}
	return head, history
}

func parseFlatpakDate(s string) time.Time {
	for _, layout := range []string{"2006-01-02 15:04:05 -0700", "2006-01-02 15:04:05 +0000", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// Mapping OBS versions to Flathub builds
//
// Flathub does not record which OBS version a historic build contains: the
// "Version" that `flatpak remote-info` prints comes from the AppStream data
// of the remote and always shows the newest version, regardless of the
// commit asked for. Only after a build is installed does `flatpak info`
// report its real version.
//
// The launcher therefore assigns builds by date. A build belongs to the OBS
// release that was the newest one when the build was published; for release
// i that is the window [published_i - tolerance, published_i+1 - tolerance).
// The tolerance covers builds that appear shortly before the GitHub release
// is marked as published. Several builds in one window are rebuilds of the
// same version; the newest is tried first. After installation the real
// version is verified with `flatpak info`, and the next candidate is tried
// if it does not match. Versions without any build in their window are
// listed as unavailable.

// flathubTolerance shifts release windows to cover builds published shortly
// before the corresponding GitHub release.
const flathubTolerance = 6 * time.Hour

// maxInstallCandidates bounds the number of builds tried for one version.
const maxInstallCandidates = 3

// flathubCommit is one entry of the Flathub history of OBS.
type flathubCommit struct {
	Commit string
	Date   time.Time
}

// flathubHistory returns the history of the OBS branch on Flathub, newest
// first, using a single `flatpak remote-info --log` call.
func (b *FlatpakBackend) flathubHistory(ctx context.Context, remote, branch string) ([]flathubCommit, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	dir := b.catalogDir()
	if err := b.ensureRemotes(ctx, dir, branch == flatpakBetaBranch); err != nil {
		return nil, err
	}
	raw, err := b.run(ctx, dir, "--user", "remote-info", "--log", remote, FlatpakAppID+"//"+branch)
	if err != nil {
		return nil, err
	}
	head, history := parseRemoteInfo(raw)
	var out []flathubCommit
	for _, e := range append([]infoBlock{head}, history...) {
		if e["Commit"] == "" {
			continue
		}
		out = append(out, flathubCommit{Commit: e["Commit"], Date: parseFlatpakDate(e["Date"])})
	}
	return out, nil
}

// releaseTime is a release and its GitHub publication time.
type releaseTime struct {
	Version   obsver.Version
	Published time.Time
}

// assignCommits maps every release to the Flathub commits published in its
// window, newest commit first. releases may be in any order.
func assignCommits(releases []releaseTime, commits []flathubCommit) map[string][]string {
	sorted := append([]releaseTime(nil), releases...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Published.Before(sorted[j].Published) })
	out := map[string][]string{}
	for i, r := range sorted {
		if r.Published.IsZero() {
			continue
		}
		from := r.Published.Add(-flathubTolerance)
		var to time.Time
		if i+1 < len(sorted) {
			to = sorted[i+1].Published.Add(-flathubTolerance)
		}
		for _, c := range commits { // newest first
			if c.Date.IsZero() || c.Date.Before(from) {
				continue
			}
			if !to.IsZero() && !c.Date.Before(to) {
				continue
			}
			out[r.Version.String()] = append(out[r.Version.String()], c.Commit)
		}
	}
	return out
}

// Available implements Backend. The list of OBS versions comes from the OBS
// project's GitHub releases, as on Windows. Each version is matched against
// the Flathub history (see above); versions without a Flathub build are
// marked Unavailable. If the history cannot be read (offline), versions are
// returned without candidates and resolved again on installation. If the
// flatpak command is missing, the list is returned together with
// ErrFlatpakMissing.
func (b *FlatpakBackend) Available(ctx context.Context, includePrerelease bool) ([]Available, error) {
	if b.Releases == nil {
		return nil, errors.New("no release source configured")
	}
	rels, listErr := b.Releases.List(ctx, b.ReleaseMaxAge)
	if len(rels) == 0 && listErr != nil {
		return nil, listErr
	}
	minV := obsver.MustParse(MinZipVersion)
	var out []Available
	var stableTimes, allTimes []releaseTime
	for _, r := range rels {
		v, err := obsver.Parse(r.TagName)
		if err != nil {
			continue
		}
		pre := r.Prerelease || v.Prerelease()
		rt := releaseTime{Version: v, Published: r.PublishedAt}
		allTimes = append(allTimes, rt)
		if !pre {
			stableTimes = append(stableTimes, rt)
		}
		if v.Less(minV) || (pre && !includePrerelease) {
			continue
		}
		a := Available{
			Backend: b.Name(), Version: v, Prerelease: pre, Published: r.PublishedAt, ReleaseURL: r.HTMLURL,
			Remote: flathubRemote, Branch: flatpakStableBranch,
		}
		if pre {
			a.Remote, a.Branch = flathubBetaRemote, flatpakBetaBranch
		}
		out = append(out, a)
	}
	sortAvailable(out)

	if b.Run == nil {
		if _, err := exec.LookPath("flatpak"); err != nil {
			for i := range out {
				out[i].Unavailable = true
			}
			return out, ErrFlatpakMissing
		}
	}

	byBranch := map[string]map[string][]string{}
	for _, br := range []struct {
		remote, branch string
		times          []releaseTime
	}{
		{flathubRemote, flatpakStableBranch, stableTimes},
		{flathubBetaRemote, flatpakBetaBranch, allTimes},
	} {
		if br.branch == flatpakBetaBranch && !includePrerelease {
			continue
		}
		hist, err := b.flathubHistory(ctx, br.remote, br.branch)
		if err != nil {
			slog.Warn("Flathub history unavailable", "branch", br.branch, "err", err)
			continue
		}
		byBranch[br.branch] = assignCommits(br.times, hist)
	}
	for i := range out {
		m, ok := byBranch[out[i].Branch]
		if !ok {
			continue // unknown; resolved on installation
		}
		out[i].Candidates = m[out[i].Version.String()]
		out[i].Unavailable = len(out[i].Candidates) == 0
	}
	return out, listErr
}

// ErrNotOnFlathub is returned when Flathub offers no build of the requested
// OBS version (Flathub keeps a limited history).
var ErrNotOnFlathub = errors.New("this OBS version is not available on Flathub (anymore)")

func (b *FlatpakBackend) installDir(v obsver.Version) string {
	return filepath.Join(b.Dir, v.PathName())
}

// bundlePattern matches a Flatpak bundle of a custom build. Bundles for
// other architectures are recognised by their name and skipped.
var (
	bundlePattern       = regexp.MustCompile(`(?i)\.flatpak$`)
	foreignArchitecture = regexp.MustCompile(`(?i)aarch64|arm64|i386|armv7`)
)

// customAvailable implements customBuilds: the release needs a Flatpak
// bundle (flatpak build-bundle) of com.obsproject.Studio for x86_64 with a
// published SHA-256 digest.
func (b *FlatpakBackend) customAvailable(rel ghrelease.Release, v obsver.Version) (Available, bool) {
	for _, a := range rel.Assets {
		if !bundlePattern.MatchString(a.Name) || foreignArchitecture.MatchString(a.Name) {
			continue
		}
		sum := assetDigest(rel, a)
		if sum == "" {
			slog.Info("custom OBS build without SHA-256 digest skipped", "version", v.String(), "asset", a.Name)
			return Available{}, false
		}
		return Available{Backend: b.Name(), Version: v, URL: a.URL, SHA256: sum, Size: a.Size}, true
	}
	return Available{}, false
}

// installBundle installs the Flatpak bundle of a custom build into its own
// installation. Flathub is added to the installation for the runtime the
// bundle needs.
func (b *FlatpakBackend) installBundle(ctx context.Context, a Available, p Progress) (Installed, error) {
	dir := b.installDir(a.Version)
	if err := fsutil.RemoveTree(dir); err != nil {
		return Installed{}, err
	}
	file := filepath.Join(b.Downloads, "OBS-Studio-"+a.Version.PathName()+".flatpak")
	if _, err := download.File(ctx, a.URL, file, download.Options{
		Client: b.HTTP, UserAgent: b.UserAgent, SHA256: a.SHA256,
		Progress: func(done, total int64) { p("download", done, total) },
	}); err != nil {
		return Installed{}, err
	}
	defer os.Remove(file)
	p("flatpak", 0, -1)
	fail := func(err error) (Installed, error) {
		_ = fsutil.RemoveTree(dir)
		return Installed{}, err
	}
	if err := b.ensureRemotes(ctx, dir, false); err != nil {
		return fail(err)
	}
	if _, err := b.run(ctx, dir, "--user", "install", "--noninteractive", "-y", "--bundle", file); err != nil {
		return fail(err)
	}
	out, err := b.run(ctx, dir, "--user", "info", FlatpakAppID)
	if err != nil {
		return fail(fmt.Errorf("the bundle does not contain %s: %w", FlatpakAppID, err))
	}
	info, _ := parseRemoteInfo(out)
	branch := info["Branch"]
	if branch == "" {
		branch = flatpakStableBranch
	}
	if got := info["Version"]; got != "" && got != a.Version.Official().String() {
		slog.Info("custom build reports another OBS version", "want", a.Version.String(), "got", got)
	}
	p("flatpak", 1, 1)
	return Installed{
		Backend: b.Name(), Version: a.Version, Path: dir, Branch: branch,
		Commit: b.installedCommit(ctx, dir, FlatpakAppID+"//"+branch), InstalledAt: time.Now(),
	}, nil
}

// installedVersion reads the OBS version of the deployed build. Unlike
// remote-info, `flatpak info` takes it from the installed build itself.
func (b *FlatpakBackend) installedVersion(ctx context.Context, dir, ref string) (string, error) {
	out, err := b.run(ctx, dir, "--user", "info", ref)
	if err != nil {
		return "", err
	}
	h, _ := parseRemoteInfo(out)
	return h["Version"], nil
}

// installedCommit returns the full commit of the deployed build.
func (b *FlatpakBackend) installedCommit(ctx context.Context, dir, ref string) string {
	out, err := b.run(ctx, dir, "--user", "info", "--show-commit", ref)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// Install implements Backend.
func (b *FlatpakBackend) Install(ctx context.Context, a Available, p Progress) (Installed, error) {
	if p == nil {
		p = func(string, int64, int64) {}
	}
	if a.Version.Source() != "" {
		return b.installBundle(ctx, a, p)
	}
	p("flatpak", 0, -1)
	if len(a.Candidates) == 0 {
		// The list was created offline or the history changed; look again.
		av, err := b.Available(ctx, a.Branch == flatpakBetaBranch)
		if err != nil && len(av) == 0 {
			return Installed{}, err
		}
		for _, x := range av {
			if x.Version.Equal(a.Version) {
				a.Candidates = x.Candidates
			}
		}
	}
	if len(a.Candidates) == 0 {
		return Installed{}, fmt.Errorf("OBS %s: %w", a.Version, ErrNotOnFlathub)
	}

	dir := b.installDir(a.Version)
	if err := b.ensureRemotes(ctx, dir, a.Branch == flatpakBetaBranch); err != nil {
		return Installed{}, err
	}
	ref := FlatpakAppID + "//" + a.Branch
	if _, err := b.run(ctx, dir, "--user", "install", "--noninteractive", "-y", "--or-update", a.Remote, ref); err != nil {
		return Installed{}, err
	}
	want := a.Version.String()
	candidates := a.Candidates
	if len(candidates) > maxInstallCandidates {
		candidates = candidates[:maxInstallCandidates]
	}
	for _, commit := range candidates {
		if b.installedCommit(ctx, dir, ref) != commit {
			// Pin the deployment to the candidate. Flatpak keeps a
			// compatible runtime, so this usually downloads little.
			if _, err := b.run(ctx, dir, "--user", "update", "--noninteractive", "-y", "--commit="+commit, ref); err != nil {
				slog.Warn("switching to Flathub build failed", "commit", commit, "err", err)
				continue
			}
		}
		got, err := b.installedVersion(ctx, dir, ref)
		if err != nil {
			return Installed{}, err
		}
		switch got {
		case want:
		case "":
			slog.Warn("installed OBS build reports no version; accepting date-based match", "version", want, "commit", commit)
		default:
			slog.Info("Flathub build carries another version, trying next", "want", want, "got", got, "commit", commit)
			continue
		}
		p("flatpak", 1, 1)
		return Installed{
			Backend: b.Name(), Version: a.Version, Path: dir, Branch: a.Branch, Commit: commit, InstalledAt: time.Now(),
		}, nil
	}
	_ = fsutil.RemoveTree(dir)
	return Installed{}, fmt.Errorf("OBS %s: %w", want, ErrNotOnFlathub)
}

// Uninstall implements Backend.
func (b *FlatpakBackend) Uninstall(ctx context.Context, inst Installed) error {
	rel, err := filepath.Rel(b.Dir, inst.Path)
	if err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("refusing to remove %s outside of %s", inst.Path, b.Dir)
	}
	// Let flatpak remove its deployments first; this also stops any
	// running instance from keeping files busy. Errors are ignored because
	// the directory is deleted afterwards in any case.
	_, _ = b.run(ctx, inst.Path, "--user", "uninstall", "--noninteractive", "-y", "--all")
	return fsutil.RemoveTree(inst.Path)
}

// pluginExtensionPrefix is the id prefix of OBS plugin extensions.
const pluginExtensionPrefix = FlatpakAppID + ".Plugin."

// installedExtensions lists the OBS plugin extensions installed in the
// private installation installDir.
func (b *FlatpakBackend) installedExtensions(ctx context.Context, installDir string) []string {
	out, err := b.run(ctx, installDir, "--user", "list", "--runtime", "--columns=application")
	if err != nil {
		return nil
	}
	var refs []string
	seen := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		id := strings.TrimSpace(line)
		if strings.HasPrefix(id, pluginExtensionPrefix) && !seen[id] {
			seen[id] = true
			refs = append(refs, id)
		}
	}
	return refs
}

// extensionModules returns the OBS module names an installed extension
// provides, read from the shared objects in lib/obs-plugins.
func (b *FlatpakBackend) extensionModules(ctx context.Context, installDir, ref string) []string {
	out, err := b.run(ctx, installDir, "--user", "info", "--show-location", ref)
	if err != nil {
		return nil
	}
	loc := strings.TrimSpace(string(out))
	entries, err := os.ReadDir(filepath.Join(loc, "files", "lib", "obs-plugins"))
	if err != nil {
		return nil
	}
	var mods []string
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".so"); ok && !e.IsDir() {
			mods = append(mods, name)
		}
	}
	return mods
}

// Prepare implements Backend.
// installExtension installs the plugin extension ref from Flathub into
// the installation of inst unless it is installed already.
func (b *FlatpakBackend) installExtension(ctx context.Context, inst Installed, ref string) error {
	if _, err := b.run(ctx, inst.Path, "--user", "info", ref); err == nil {
		return nil
	}
	if _, err := b.run(ctx, inst.Path, "--user", "install", "--noninteractive", "-y", flathubRemote, ref); err != nil {
		return fmt.Errorf("install plugin %s: %w", ref, err)
	}
	return nil
}

func (b *FlatpakBackend) Prepare(ctx context.Context, inst Installed, req LaunchRequest) (*Prepared, error) {
	branch := inst.Branch
	if branch == "" {
		branch = flatpakStableBranch
	}

	// Plugins are Flatpak extensions installed next to OBS. All installed
	// extensions are visible to OBS, so the selection of the launch
	// profile is applied through the OBS plugin manager state. The module
	// names are read from the installed extensions, which also covers
	// catalog entries without a module name.
	modules := map[string]bool{}
	for _, m := range req.FlatpakDisabled {
		modules[m] = false
	}
	wanted := map[string]bool{}
	for _, fp := range req.FlatpakPlugins {
		wanted[fp.Ref] = true
		if err := b.installExtension(ctx, inst, fp.Ref); err != nil {
			return nil, err
		}
		if fp.Module != "" {
			modules[fp.Module] = true
		}
		for _, m := range b.extensionModules(ctx, inst.Path, fp.Ref) {
			modules[m] = true
		}
	}
	for _, ref := range b.installedExtensions(ctx, inst.Path) {
		if wanted[ref] {
			continue
		}
		for _, m := range b.extensionModules(ctx, inst.Path, ref) {
			if _, set := modules[m]; !set {
				modules[m] = false
			}
		}
	}
	if len(modules) > 0 {
		if err := req.OBSConfig.SetModulesEnabled(modules); err != nil {
			return nil, err
		}
	}

	dataHome := filepath.Join(req.XDGDir, "data")
	cacheHome := filepath.Join(req.XDGDir, "cache")
	for _, d := range []string{req.ConfigDir, dataHome, cacheHome} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}

	// Plugins that are not Flatpak extensions (custom plugins, the
	// StudioLauncher module) go into the user plugin folder of the space's
	// configuration: OBS from Flathub ignores OBS_PLUGINS_PATH. The folder
	// lies inside the space, which the sandbox can access.
	userPlugins := filepath.Join(string(req.OBSConfig), "plugins")
	if err := plugin.RemoveUserDir(userPlugins); err != nil {
		return nil, err
	}
	if _, err := plugin.AssembleUserDir(userPlugins, req.Plugins); err != nil {
		_ = plugin.RemoveUserDir(userPlugins)
		return nil, err
	}

	args := []string{"--user", "run", "--branch=" + branch, "--filesystem=" + req.SpaceRoot}
	for _, p := range req.ExtraPaths {
		args = append(args, "--filesystem="+p)
	}
	// The XDG variables are set inside the sandbox through env(1) because
	// flatpak assigns its own per-app values to them. Setting them right
	// before exec'ing obs makes the redirection independent of flatpak's
	// environment handling.
	args = append(args, "--command=env", FlatpakAppID,
		"XDG_CONFIG_HOME="+req.ConfigDir,
		"XDG_DATA_HOME="+dataHome,
		"XDG_CACHE_HOME="+cacheHome)
	args = append(args, req.Env...)
	args = append(args, "obs")
	if req.Profile != "" {
		args = append(args, "--profile", req.Profile)
	}
	if req.Collection != "" {
		args = append(args, "--collection", req.Collection)
	}

	bin, err := exec.LookPath("flatpak")
	if err != nil {
		return nil, ErrFlatpakMissing
	}
	cmd := exec.Command(bin, args...)
	cmd.Env = append(cleanEnv(), "FLATPAK_USER_DIR="+inst.Path)

	// Flatpak creates ~/.var/app/<id> for every started application. If it
	// did not exist before, it is removed again after the session so that
	// no traces are left in the user's home directory.
	varDir := ""
	if home, err := os.UserHomeDir(); err == nil {
		varDir = filepath.Join(home, ".var", "app", FlatpakAppID)
	}
	_, statErr := os.Stat(varDir)
	createdByUs := varDir != "" && errors.Is(statErr, os.ErrNotExist)

	return &Prepared{
		Cmd: cmd,
		Cleanup: func() error {
			err := plugin.RemoveUserDir(userPlugins)
			if createdByUs {
				err = errors.Join(err, fsutil.RemoveTree(varDir))
			}
			return err
		},
	}, nil
}
