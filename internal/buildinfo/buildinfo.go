// Package buildinfo exposes version metadata that is injected at link time.
//
// Release builds set the variables through -ldflags, for example:
//
//	go build -ldflags "-X github.com/StudioLauncher/StudioLauncher/internal/buildinfo.Version=1.2.0"
//
// Development builds keep the defaults, which makes it obvious in logs and in
// the About dialog that a binary was not produced by the release pipeline.
package buildinfo

import "runtime/debug"

var (
	// Version is the semantic version of the build without a leading "v".
	Version = "0.0.0-dev"
	// Commit is the full Git commit hash the build was produced from.
	Commit = ""
	// Date is the build timestamp in RFC 3339 format.
	Date = ""
)

// AppName is the product name used for window titles, directories and the
// HTTP User-Agent.
const AppName = "StudioLauncher"

// AppID is the reverse-DNS application identifier used by the GUI toolkit
// for preferences and desktop integration.
const AppID = "io.github.studiolauncher"

// RepoURL is the canonical project location.
const RepoURL = "https://github.com/StudioLauncher/StudioLauncher"

// UserAgent returns the User-Agent header value for outgoing HTTP requests.
// Identifying the client is good practice towards the GitHub API and plugin
// hosts and helps them diagnose unusual traffic.
func UserAgent() string {
	return AppName + "/" + Version + " (+" + RepoURL + ")"
}

// ShortCommit returns the first twelve characters of the commit hash. If the
// hash was not injected it falls back to the VCS information that the Go
// toolchain embeds into binaries built from a Git checkout.
func ShortCommit() string {
	c := Commit
	if c == "" {
		if info, ok := debug.ReadBuildInfo(); ok {
			for _, s := range info.Settings {
				if s.Key == "vcs.revision" {
					c = s.Value
				}
			}
		}
	}
	if len(c) > 12 {
		return c[:12]
	}
	return c
}
