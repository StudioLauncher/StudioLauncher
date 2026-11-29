package obsruntime

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

// Custom builds
//
// Besides the official OBS releases, users can add GitHub repositories that
// publish their own OBS builds ("custom builds"). Their versions appear in
// the version lists with the repository after the number. A release of such
// a repository counts when
//
//   - its tag is an OBS version ("33.0.3", "v33.0.3", "33.1.0-beta1");
//     text after "+" is ignored,
//   - it has an asset for the platform (see ZipBackend.customAvailable and
//     FlatpakBackend.customAvailable), and
//   - GitHub reports a SHA-256 digest for that asset, which it does for all
//     assets uploaded since 2025.
//
// The format is documented in docs/reference/custom-builds.md.

// customMaxAge limits how often the releases of a custom repository are
// requested; the official list uses the same interval.
const customMaxAge = 6 * time.Hour

// githubURL accepts "owner/name" and GitHub web addresses of a repository.
var githubURL = regexp.MustCompile(`^(?:https?://)?(?:www\.)?github\.com/([^/\s]+/[^/\s]+?)(?:\.git)?/?$`)

// NormalizeSource turns a repository given as "owner/name" or as GitHub
// address into "owner/name".
func NormalizeSource(s string) (string, error) {
	s = strings.TrimSpace(s)
	if m := githubURL.FindStringSubmatch(s); m != nil {
		s = m[1]
	}
	if !obsver.ValidSource(s) {
		return "", fmt.Errorf("%q is not a GitHub repository (owner/name)", s)
	}
	return s, nil
}

// customBuilds is implemented by backends that can install custom builds.
type customBuilds interface {
	// customAvailable converts a release of repository repo into an
	// installable version. ok is false when the release has no usable
	// build for the platform.
	customAvailable(rel ghrelease.Release, v obsver.Version) (a Available, ok bool)
}

// SetSources configures the repositories of custom builds. Invalid entries
// are logged and skipped.
func (m *Manager) SetSources(repos []string) {
	var ok []string
	for _, r := range repos {
		n, err := NormalizeSource(r)
		if err != nil {
			slog.Warn("ignoring custom OBS source", "source", r, "err", err)
			continue
		}
		ok = append(ok, n)
	}
	m.mu.Lock()
	m.sources = ok
	m.mu.Unlock()
}

func (m *Manager) customClient(repo string) *ghrelease.Client {
	hc := m.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	c := &ghrelease.Client{HTTP: hc, Repo: repo, UserAgent: m.UserAgent, BaseURL: m.GitHubAPI}
	if m.CacheDir != "" {
		c.CacheFile = filepath.Join(m.CacheDir, "obs-releases-"+strings.ReplaceAll(repo, "/", "_")+".json")
	}
	return c
}

// Available lists the installable official versions and those of the
// configured custom build repositories, newest first. Versions of custom
// builds sort after the official build of the same version. A repository
// that cannot be read is reported in the error; the other versions are
// returned anyway.
func (m *Manager) Available(ctx context.Context, includePrerelease bool) ([]Available, error) {
	out, err := m.Backend.Available(ctx, includePrerelease)
	m.mu.Lock()
	sources := append([]string(nil), m.sources...)
	m.mu.Unlock()
	cb, supported := m.Backend.(customBuilds)
	if len(sources) == 0 || !supported {
		return out, err
	}
	errs := []error{err}
	for _, repo := range sources {
		rels, lerr := m.customClient(repo).List(ctx, customMaxAge)
		if lerr != nil {
			errs = append(errs, fmt.Errorf("%s: %w", repo, lerr))
		}
		// Releases come newest first; of several releases of the same
		// version (tags "33.0.3" and "33.0.3+build2") the newest is used.
		seen := map[string]bool{}
		for _, r := range rels {
			tag, _, _ := strings.Cut(r.TagName, "+")
			v, perr := obsver.Parse(tag)
			if perr != nil {
				continue
			}
			pre := r.Prerelease || v.Prerelease()
			if pre && !includePrerelease {
				continue
			}
			a, ok := cb.customAvailable(r, v.WithSource(repo))
			if !ok || seen[a.Version.String()] {
				continue
			}
			seen[a.Version.String()] = true
			a.Prerelease = pre
			a.Published = r.PublishedAt
			a.ReleaseURL = r.HTMLURL
			out = append(out, a)
		}
	}
	sortAvailable(out)
	return out, errors.Join(errs...)
}

// assetDigest returns the SHA-256 of an asset of a custom build: the digest
// GitHub reports or a checksum line in the release notes.
func assetDigest(rel ghrelease.Release, a ghrelease.Asset) string {
	if sum := a.SHA256(); sum != "" {
		return sum
	}
	return rel.ChecksumFromBody(a.Name)
}
