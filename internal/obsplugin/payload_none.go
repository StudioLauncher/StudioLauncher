//go:build !obsplugin

package obsplugin

import "embed"

// payload is empty in builds without the module.
var payload embed.FS
