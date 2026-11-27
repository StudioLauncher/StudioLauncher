package obsruntime

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

// Flathub coordinates of OBS Studio.
const (
	FlatpakAppID          = "com.obsproject.Studio"
	flathubRemote         = "flathub"
	flathubURL            = "https://dl.flathub.org/repo/flathub.flatpakrepo"
	flathubBetaRemote     = "flathub-beta"
	flathubBetaURL        = "https://dl.flathub.org/beta-repo/flathub-beta.flatpakrepo"
	flatpakStableBranch   = "stable"
	flatpakBetaBranch     = "beta"
	flatpakHistoryEntries = 40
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
	// CacheFile maps Flathub commits to OBS versions. Commits are
	// immutable, so the cache never needs to be invalidated.
	CacheFile string

	mu sync.Mutex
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

func (b *FlatpakBackend) loadCommitCache() map[string]string {
	m := map[string]string{}
	if b.CacheFile != "" {
		_ = jsonfile.ReadOptional(b.CacheFile, &m)
	}
	return m
}

// Available implements Backend. The list of OBS versions comes from the OBS
// project's GitHub releases, exactly as on Windows: one fast request instead
// of a Flathub history scan, and the same version list on every platform.
// Which Flathub build carries a version is only determined on installation
// (see resolveCommit). If the flatpak command is missing, the list is still
// returned together with ErrFlatpakMissing so that the user sees both the
// versions and what is needed to install them.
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
	for _, r := range rels {
		v, err := obsver.Parse(r.TagName)
		if err != nil || v.Less(minV) {
			continue
		}
		pre := r.Prerelease || v.Prerelease()
		if pre && !includePrerelease {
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
	if _, err := exec.LookPath("flatpak"); err != nil && b.Run == nil {
		return out, ErrFlatpakMissing
	}
	return out, listErr
}

// ErrNotOnFlathub is returned when Flathub no longer offers a build of the
// requested OBS version (Flathub keeps a limited history).
var ErrNotOnFlathub = errors.New("this OBS version is not available on Flathub (anymore)")

// resolveCommit finds the newest Flathub commit that carries version v. The
// branch history is walked from new to old; versions of commits are cached
// because commits never change.
func (b *FlatpakBackend) resolveCommit(ctx context.Context, a Available) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	dir := b.catalogDir()
	if err := b.ensureRemotes(ctx, dir, a.Branch == flatpakBetaBranch); err != nil {
		return "", err
	}
	ref := FlatpakAppID + "//" + a.Branch
	raw, err := b.run(ctx, dir, "--user", "remote-info", "--log", a.Remote, ref)
	if err != nil {
		return "", err
	}
	head, history := parseRemoteInfo(raw)
	entries := append([]infoBlock{head}, history...)
	if len(entries) > flatpakHistoryEntries {
		entries = entries[:flatpakHistoryEntries]
	}
	cache := b.loadCommitCache()
	defer func() {
		if b.CacheFile != "" {
			_ = jsonfile.Write(b.CacheFile, cache)
		}
	}()
	want := a.Version.String()
	for _, e := range entries {
		commit := e["Commit"]
		if commit == "" {
			continue
		}
		version := e["Version"]
		if version == "" {
			version = cache[commit]
		}
		if version == "" {
			info, err := b.run(ctx, dir, "--user", "remote-info", "--commit="+commit, a.Remote, ref)
			if err != nil {
				continue // pruned historic commit
			}
			h, _ := parseRemoteInfo(info)
			version = h["Version"]
		}
		if version == "" {
			continue
		}
		cache[commit] = version
		if v, err := obsver.Parse(version); err == nil && v.String() == want {
			return commit, nil
		}
		// History is ordered from new to old; once it is older than the
		// wanted version, the version cannot appear any more.
		if v, err := obsver.Parse(version); err == nil && v.Less(a.Version) {
			break
		}
	}
	return "", fmt.Errorf("OBS %s: %w", want, ErrNotOnFlathub)
}

func (b *FlatpakBackend) installDir(v obsver.Version) string {
	return filepath.Join(b.Dir, v.String())
}

// Install implements Backend.
func (b *FlatpakBackend) Install(ctx context.Context, a Available, p Progress) (Installed, error) {
	if p == nil {
		p = func(string, int64, int64) {}
	}
	p("flatpak", 0, -1)
	if a.Commit == "" {
		commit, err := b.resolveCommit(ctx, a)
		if err != nil {
			return Installed{}, err
		}
		a.Commit = commit
	}
	dir := b.installDir(a.Version)
	beta := a.Branch == flatpakBetaBranch
	if err := b.ensureRemotes(ctx, dir, beta); err != nil {
		return Installed{}, err
	}
	ref := FlatpakAppID + "//" + a.Branch
	if _, err := b.run(ctx, dir, "--user", "install", "--noninteractive", "-y", "--or-update", a.Remote, ref); err != nil {
		return Installed{}, err
	}
	current, err := b.run(ctx, dir, "--user", "info", "--show-commit", ref)
	if err != nil {
		return Installed{}, err
	}
	if strings.TrimSpace(string(current)) != a.Commit {
		// Pin the deployment to the commit that carries the requested
		// version. Flatpak keeps the runtime of the newer commit if it is
		// compatible, so this step usually downloads little.
		if _, err := b.run(ctx, dir, "--user", "update", "--noninteractive", "-y", "--commit="+a.Commit, ref); err != nil {
			return Installed{}, err
		}
	}
	p("flatpak", 1, 1)
	return Installed{
		Backend: b.Name(), Version: a.Version, Path: dir, Branch: a.Branch, Commit: a.Commit, InstalledAt: time.Now(),
	}, nil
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

// Prepare implements Backend.
func (b *FlatpakBackend) Prepare(ctx context.Context, inst Installed, req LaunchRequest) (*Prepared, error) {
	branch := inst.Branch
	if branch == "" {
		branch = flatpakStableBranch
	}

	// Plugins are Flatpak extensions installed next to OBS. All installed
	// extensions are visible to OBS, so the selection of the launch
	// profile is applied through the OBS plugin manager state.
	modules := map[string]bool{}
	for _, m := range req.FlatpakDisabled {
		modules[m] = false
	}
	for _, fp := range req.FlatpakPlugins {
		if _, err := b.run(ctx, inst.Path, "--user", "info", fp.Ref); err != nil {
			if _, err := b.run(ctx, inst.Path, "--user", "install", "--noninteractive", "-y", flathubRemote, fp.Ref); err != nil {
				return nil, fmt.Errorf("install plugin %s: %w", fp.Ref, err)
			}
		}
		modules[fp.Module] = true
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
		"XDG_CACHE_HOME="+cacheHome,
		"obs")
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
			if createdByUs {
				return fsutil.RemoveTree(varDir)
			}
			return nil
		},
	}, nil
}
