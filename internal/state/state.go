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
