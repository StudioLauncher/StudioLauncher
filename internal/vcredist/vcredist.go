// Package vcredist checks for and installs the Microsoft Visual C++
// Redistributable on Windows. OBS Studio for Windows is built with Visual
// C++ and does not start without these runtime libraries. The OBS
// installer brings them along; the portable archives that StudioLauncher
// uses do not.
//
// On other systems Missing always reports false.
package vcredist

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/download"
)

// URL is Microsoft's permanent link to the latest supported x64
// Redistributable, see
// https://learn.microsoft.com/cpp/windows/latest-supported-vc-redist.
const URL = "https://aka.ms/vc14/vc_redist.x64.exe"

// MinMinor is the lowest accepted minor version of the 14.x runtime.
// Programs built with Visual C++ 14.40 (Visual Studio 2022 17.10) or newer,
// as current OBS releases are, crash in std::mutex with older runtime
// libraries, so an older installation counts as missing.
const MinMinor = 40

// ErrUntrusted is returned when the downloaded installer is not signed by
// Microsoft.
var ErrUntrusted = errors.New("the downloaded installer is not signed by Microsoft")

// Version describes an installed runtime.
type Version struct {
	Major, Minor, Build uint64
}

func (v Version) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build) }

// Sufficient reports whether v is recent enough for OBS.
func (v Version) Sufficient() bool { return v.Major > 14 || (v.Major == 14 && v.Minor >= MinMinor) }

// Download fetches the installer to dest. Redirects are only followed to
// Microsoft hosts; the file is checked with Verify before it is used.
func Download(ctx context.Context, dest string, progress download.Progress) error {
	client := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		if !microsoftHost(req.URL) {
			return fmt.Errorf("redirect to unexpected host %s", req.URL.Host)
		}
		return nil
	}}
	_, err := download.File(ctx, URL, dest, download.Options{Client: client, Progress: progress})
	return err
}

// microsoftHost accepts HTTPS addresses below microsoft.com and aka.ms.
func microsoftHost(u *url.URL) bool {
	if u.Scheme != "https" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "aka.ms" || h == "microsoft.com" || strings.HasSuffix(h, ".microsoft.com")
}

// Exit codes of the installer. Success: installed, installed but a restart
// is required, and a newer version is already installed. 1602 means that
// the user cancelled the installer.
const (
	exitOK             = 0
	exitRestart        = 3010
	exitNewerInstalled = 1638
	exitCancelled      = 1602
)

// Succeeded reports whether an installer exit code means success.
func Succeeded(code int) bool {
	return code == exitOK || code == exitRestart || code == exitNewerInstalled
}

// RestartRequired reports whether the exit code asks for a restart.
func RestartRequired(code int) bool { return code == exitRestart }

// Cancelled reports whether the user cancelled the installer.
func Cancelled(code int) bool { return code == exitCancelled }

// InstallArgs are the installer arguments: a progress window without
// questions and no automatic restart.
var InstallArgs = []string{"/install", "/passive", "/norestart"}
