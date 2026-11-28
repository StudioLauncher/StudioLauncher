# Building

## Requirements

- Go (current stable release, at least the version in `go.mod`)
- A C compiler for the GUI toolkit (Fyne uses OpenGL through CGO; on Linux the GLFW 3.4 backend is built for X11 and Wayland, so headers for both are needed)

=== "Windows"

    Install [MSYS2](https://www.msys2.org) and, in the *MSYS2 UCRT64* shell:

    ```sh
    pacman -S mingw-w64-ucrt-x86_64-gcc
    ```

    Add `C:\msys64\ucrt64\bin` to `PATH`.

=== "Debian / Ubuntu"

    ```sh
    sudo apt install gcc pkg-config libgl1-mesa-dev libwayland-dev libxkbcommon-dev xorg-dev
    ```

=== "Fedora"

    ```sh
    sudo dnf install gcc libXcursor-devel libXrandr-devel mesa-libGL-devel libXi-devel libXinerama-devel libXxf86vm-devel wayland-devel libxkbcommon-devel
    ```

## First checkout

`go.sum` is committed with the module requirements. If it is missing (for example in a fresh repository), create it once:

```sh
go mod tidy
git add go.sum
```

## Build and run

```sh
go build -o dist/studiolauncher ./cmd/studiolauncher
go run ./cmd/studiolauncher --data-dir ./.devdata --debug
```

`--data-dir` keeps development data separate from a regular installation. On Windows add `-ldflags "-H=windowsgui"` to suppress the console window.

### Windows software renderer

Release builds for Windows embed Mesa's software OpenGL (package `internal/softgl`). Local builds work without it; they simply have no fallback for systems without OpenGL. To include it, extract `x64/opengl32.dll` and `x64/libgallium_wgl.dll` from the `mesa3d-<version>-release-msvc.7z` archive of [mesa-dist-win](https://github.com/pal1000/mesa-dist-win/releases) into a folder and run:

```sh
go run ./tools/softgl-pack -in <folder> -version <version>
go build -tags softgl -ldflags "-H=windowsgui" -o dist/StudioLauncher.exe ./cmd/studiolauncher
```

The pinned version and its SHA-256 checksum are in `.github/workflows/build.yml`. The generated files are listed in `.gitignore`.

### StudioLauncher module for OBS

Release builds embed the module from `obs-plugin/` (build tag `obsplugin`); the build commands are in `obs-plugin/README.md`. Builds without the module start OBS without the Tools menu entry.

The `Makefile` wraps the common commands on Linux: `make build`, `make run`, `make test`, `make lint`, `make docs-serve`.

## Tests and static analysis

```sh
go test $(go list ./... | grep -v '/internal/ui$' | grep -v '/cmd/')
go vet ./...
golangci-lint run
```

The GUI package is excluded from `go test` because building it requires the C toolchain and a display server is not available in CI. Its translations are tested separately in `internal/ui/translations`.

## Documentation

```sh
pip install -r docs/requirements.txt
mkdocs serve
```

English pages are `name.md`, German translations `name.de.md`. Pages without translation fall back to English.
