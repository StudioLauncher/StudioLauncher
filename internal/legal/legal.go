// Package legal provides the license notices of the third-party code in
// the launcher.
//
// The build workflow writes them with tools/notices into
// payload/THIRD_PARTY_NOTICES.txt and builds with the build tag "notices".
// Builds without the tag, such as local development builds, contain no
// notices; Notices then returns an empty string.
package legal

// FileName is the name of the notices file, in the Linux archive and when
// it is written for viewing.
const FileName = "THIRD_PARTY_NOTICES.txt"

// DocsURL is the documentation page about the licenses.
const DocsURL = "https://studiolauncher.github.io/StudioLauncher/legal/"

// Notices returns the license texts of the third-party components linked
// into this build, or "" when the build contains none.
func Notices() string { return notices }
