// Package ghrelease lists releases of a GitHub repository through the REST
// API and caches the response on disk.
//
// The unauthenticated GitHub API allows 60 requests per hour and address.
// To stay well below that limit the client stores the last response together
// with its ETag and sends conditional requests; a "304 Not Modified" answer
// does not count against the rate limit. Callers additionally decide how
// often they ask (see MaxAge).
package ghrelease

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
)

// DefaultBaseURL is the public GitHub REST API endpoint.
const DefaultBaseURL = "https://api.github.com"

// Asset is a downloadable file attached to a release.
type Asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"` // "sha256:<hex>" when provided by GitHub
}

// SHA256 returns the hex encoded SHA-256 digest published by GitHub, or an
// empty string when the API did not provide one.
func (a Asset) SHA256() string {
	if algo, hex, ok := strings.Cut(a.Digest, ":"); ok && strings.EqualFold(algo, "sha256") {
		return strings.ToLower(hex)
	}
	return ""
}

// Release is the subset of the GitHub release object used by the launcher.
type Release struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
	HTMLURL     string    `json:"html_url"`
	Body        string    `json:"body"`
	Assets      []Asset   `json:"assets"`
}

// ChecksumFromBody looks for "<sha256>  <file name>" lines in the release
// notes. OBS publishes such a block for every release, which provides a
// digest for assets uploaded before GitHub started to report digests.
func (r Release) ChecksumFromBody(fileName string) string {
	for _, line := range strings.Split(r.Body, "\n") {
		fields := strings.Fields(strings.Trim(line, "`* "))
		if len(fields) < 2 {
			continue
		}
		sum, name := fields[0], strings.TrimPrefix(fields[len(fields)-1], "*")
		if len(sum) == 64 && isHex(sum) && name == fileName {
			return strings.ToLower(sum)
		}
	}
	return ""
}

func isHex(s string) bool {
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// Client fetches releases of one repository.
type Client struct {
	HTTP      *http.Client
	BaseURL   string // defaults to DefaultBaseURL
	Repo      string // "owner/name"
	UserAgent string
	CacheFile string // optional; enables ETag based caching
	// Token is an optional GitHub token. It is only used when explicitly
	// configured (for example by CI tooling), never read implicitly.
	Token string
}

type cacheEntry struct {
	ETag      string    `json:"etag"`
	FetchedAt time.Time `json:"fetched_at"`
	Releases  []Release `json:"releases"`
}

// Cached returns the cached releases and the time they were fetched without
// touching the network. ok is false when no cache exists.
func (c *Client) Cached() (rels []Release, fetched time.Time, ok bool) {
	if c.CacheFile == "" {
		return nil, time.Time{}, false
	}
	var e cacheEntry
	if err := jsonfile.Read(c.CacheFile, &e); err != nil {
		return nil, time.Time{}, false
	}
	return e.Releases, e.FetchedAt, true
}

// List returns the most recent releases (newest first, drafts removed). If the
// cache is younger than maxAge it is returned without a request. On network
// failure a stale cache is returned together with the error so that the UI
// can keep working offline.
func (c *Client) List(ctx context.Context, maxAge time.Duration) ([]Release, error) {
	var cached cacheEntry
	haveCache := false
	if c.CacheFile != "" {
		if err := jsonfile.Read(c.CacheFile, &cached); err == nil {
			haveCache = true
			if maxAge > 0 && time.Since(cached.FetchedAt) < maxAge {
				return cached.Releases, nil
			}
		}
	}

	base := c.BaseURL
	if base == "" {
		base = DefaultBaseURL
	}
	url := fmt.Sprintf("%s/repos/%s/releases?per_page=60", strings.TrimRight(base, "/"), c.Repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	if haveCache && cached.ETag != "" {
		req.Header.Set("If-None-Match", cached.ETag)
	}

	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		if haveCache {
			return cached.Releases, fmt.Errorf("fetch releases (using cached list): %w", err)
		}
		return nil, fmt.Errorf("fetch releases: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNotModified:
		cached.FetchedAt = time.Now()
		c.store(cached)
		return cached.Releases, nil
	case http.StatusOK:
	default:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		err := fmt.Errorf("fetch releases: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		if haveCache {
			return cached.Releases, err
		}
		return nil, err
	}

	var rels []Release
	if err := json.NewDecoder(resp.Body).Decode(&rels); err != nil {
		return nil, fmt.Errorf("decode releases: %w", err)
	}
	out := rels[:0]
	for _, r := range rels {
		if !r.Draft {
			out = append(out, r)
		}
	}
	c.store(cacheEntry{ETag: resp.Header.Get("ETag"), FetchedAt: time.Now(), Releases: out})
	return out, nil
}

func (c *Client) store(e cacheEntry) {
	if c.CacheFile == "" {
		return
	}
	// A failed cache write only costs an extra request next time.
	_ = jsonfile.Write(c.CacheFile, e)
}

// RemoveCache deletes the cache file, forcing the next List to refetch.
func (c *Client) RemoveCache() error {
	if c.CacheFile == "" {
		return nil
	}
	err := os.Remove(c.CacheFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
