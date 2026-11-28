//go:build obsplugin

package obsplugin

import "embed"

// payload holds the module compiled by the build workflow.
//
//go:embed payload/studiolauncher.*
var payload embed.FS
