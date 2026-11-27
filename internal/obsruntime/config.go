package obsruntime

import (
	"net/http"

	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
)

// Config carries the dependencies of the platform backends.
type Config struct {
	RuntimesDir  string
	DownloadsDir string
	CacheDir     string
	HTTP         *http.Client
	UserAgent    string
	Releases     *ghrelease.Client
}
