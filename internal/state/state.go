// Package state persists launcher settings and the user's last selections.
package state

import (
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
)

// State is stored in state.json in the data root.
type State struct {
	// SelectedVersion is the OBS version chosen in the main window. It is
	// set when the user picks a version and after an upgrade, so that the
	// newly installed version becomes the default unless the user chooses
	// differently afterwards.
	SelectedVersion string `json:"selected_version,omitempty"`
	// LastProfile maps a space id to the id of its last used launch profile.
	LastProfile map[string]string `json:"last_profile,omitempty"`
	// IncludePrereleases offers OBS betas and release candidates.
	IncludePrereleases bool `json:"include_prereleases,omitempty"`
	// OfflineCatalog disables loading a newer plugin catalog from the
	// project repository; only the embedded catalog and ExtraCatalogs
	// are used.
	OfflineCatalog bool `json:"offline_catalog,omitempty"`
	// ExtraCatalogs are additional plugin catalog URLs.
	ExtraCatalogs []string `json:"extra_catalogs,omitempty"`
	// DismissedUpdate is the version for which the update hint was closed.
	DismissedUpdate string `json:"dismissed_update,omitempty"`
	// SystemImportOffered records that the first-run import of an existing
	// OBS configuration has been offered.
	SystemImportOffered bool `json:"system_import_offered,omitempty"`
	// Window geometry in device independent pixels.
	WindowWidth  float32 `json:"window_width,omitempty"`
	WindowHeight float32 `json:"window_height,omitempty"`

	LastReleaseCheck time.Time `json:"last_release_check,omitzero"`

	// PendingDownloads are OBS versions to install at the next start,
	// set when a backup without OBS versions was restored.
	PendingDownloads []string `json:"pending_downloads,omitempty"`

	// NoOBSAdmin starts OBS on Windows without administrator rights. By
	// default OBS starts with them, so that it can raise its GPU priority.
	NoOBSAdmin bool `json:"no_obs_admin,omitempty"`
	// NoVirtualCam stops StudioLauncher from setting up the virtual camera
	// of OBS (Windows) and from pointing to a missing kernel module
	// (Linux). By default it does both.
	NoVirtualCam bool `json:"no_virtual_cam,omitempty"`
	// OBSSources are GitHub repositories ("owner/name") of custom OBS
	// builds offered besides the official releases.
	OBSSources []string `json:"obs_sources,omitempty"`

	// NoOBSModule disables the StudioLauncher entry in the Tools menu of
	// OBS (assets folder).
	NoOBSModule bool `json:"no_obs_module,omitempty"`

	// IntegrationDismissed is the executable for which moving the desktop
	// integration was declined; the question is not repeated for it.
	IntegrationDismissed string `json:"integration_dismissed,omitempty"`

	// Rendering selects the graphics path of the launcher window on
	// Windows: RenderingAuto, RenderingSoftware or RenderingHardware.
	Rendering string `json:"rendering,omitempty"`
	// SoftwareFallback records that the automatic mode found no usable
	// OpenGL driver and switched to software rendering. Later starts use
	// software rendering directly instead of failing first.
	SoftwareFallback bool `json:"software_fallback,omitempty"`
}

// Values of State.Rendering.
const (
	RenderingAuto     = ""
	RenderingSoftware = "software"
	RenderingHardware = "hardware"
)

// WantsSoftwareRendering reports whether the launcher window should be
// rendered in software right from the start.
func (s State) WantsSoftwareRendering() bool {
	switch s.Rendering {
	case RenderingSoftware:
		return true
	case RenderingHardware:
		return false
	default:
		return s.SoftwareFallback
	}
}

// Load reads the state file; a missing file yields the zero State.
func Load(path string) (State, error) {
	var s State
	if err := jsonfile.ReadOptional(path, &s); err != nil {
		return State{}, err
	}
	if s.LastProfile == nil {
		s.LastProfile = map[string]string{}
	}
	return s, nil
}

// Save writes the state file atomically.
func Save(path string, s State) error { return jsonfile.Write(path, s) }
