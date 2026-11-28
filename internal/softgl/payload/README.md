The build workflow places the gzip-compressed Mesa libraries here
(`opengl32.dll.gz`, `libgallium_wgl.dll.gz`) and generates
`internal/softgl/payload_version.go` with `tools/softgl-pack`. These files
are not committed; builds without them (and without the `softgl` build tag)
simply have no software rendering fallback.
