//go:build windows && softgl

package softgl

import "embed"

// payload holds the Zstandard-compressed Mesa libraries and the license notice,
// placed into payload/ by tools/softgl-pack before the build.
//
//go:embed payload/*.zst payload/*.txt
var payload embed.FS

const hasPayload = true

// payloadID changes whenever the embedded libraries change.
var payloadID = payloadVersion
