// Package virtualcam makes the virtual camera of OBS available for every
// OBS version that StudioLauncher manages.
//
// Windows: the OBS virtual camera is a DirectShow filter
// (obs-virtualcam-module64.dll and ...32.dll) that video applications load.
// It must be registered machine-wide, which the OBS installer does and the
// portable archives StudioLauncher uses do not; OBS only offers "Start
// Virtual Camera" when the filter is registered. StudioLauncher copies the
// filter of the newest installed OBS version into
// "%ProgramFiles%\StudioLauncher\VirtualCam" and registers it there, so it
// works with every version and survives removing versions. This needs
// administrator rights and is done by the elevated helper (package elevate)
// together with a start of OBS. A filter registered by a regular OBS
// installation is left alone.
//
// Linux: OBS uses the v4l2loopback kernel module and loads it itself (also
// from the Flatpak, through flatpak-spawn and pkexec). StudioLauncher only
// checks whether the module is present and explains what is missing.
package virtualcam

// CLSID is the class id of the OBS virtual camera filter in official OBS
// builds.
const CLSID = "{A3FCE0F5-3493-419F-958A-ABA1250EC20B}"

// Module file names of the filter.
const (
	Module64 = "obs-virtualcam-module64.dll"
	Module32 = "obs-virtualcam-module32.dll"
)

// State describes the virtual camera on this system.
type State int

// States of the virtual camera.
const (
	// Unsupported: no virtual camera handling on this platform.
	Unsupported State = iota
	// Missing: not set up (Windows) or kernel module not installed
	// (Linux).
	Missing
	// Outdated: set up by StudioLauncher from an older OBS version
	// (Windows).
	Outdated
	// Ready: set up by StudioLauncher (Windows) or kernel module present
	// (Linux).
	Ready
	// Foreign: registered by another OBS installation (Windows); left
	// alone.
	Foreign
)
