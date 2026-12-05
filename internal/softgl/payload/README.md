The build workflow places the Zstandard-compressed Mesa libraries here
(`opengl32.dll.zst`, `libgallium_wgl.dll.zst`) and generates
`internal/softgl/payload_version.go` with `tools/softgl-pack`. These files
are not committed; builds without them (and without the `softgl` build tag)
simply have no software rendering fallback.
