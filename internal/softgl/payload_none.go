//go:build windows && !softgl

package softgl

import "embed"

var payload embed.FS

const hasPayload = false

var payloadID = ""
