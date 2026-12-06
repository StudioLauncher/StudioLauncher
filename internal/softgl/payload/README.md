The build workflow places the Zstandard-compressed Mesa libraries here
(`opengl32.dll.zst`, `libgallium_wgl.dll.zst`) and generates
`internal/softgl/payload_version.go` with `tools/softgl-pack`. These files
are not committed; builds without them (and without the `softgl` build tag)
simply have no software rendering fallback.

`NOTICE.txt` is committed and unpacked next to the libraries. It contains the
license texts of Mesa (`licenses/MIT`, plus the code from other projects with
its own terms) and LLVM (`LICENSE.TXT`), checked against Mesa 26.3.1. When
Mesa is updated, check it against the sources of the new release: the
`licenses/` folder, the SPDX identifiers and the headers of the files in the
parts built for Windows (`src/gallium`, `src/mesa`, `src/compiler`,
`src/util`, `src/c11`, `include`), and LLVM's license file.
