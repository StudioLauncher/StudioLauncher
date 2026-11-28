// Package softgl provides a software OpenGL fallback for Windows systems
// without a usable OpenGL driver, typically virtual machines whose display
// adapter only supports Direct3D.
//
// The GUI toolkit renders with OpenGL 2.1. Its OpenGL binding imports
// opengl32.dll statically, so Windows loads that library while the process
// starts, before any Go code runs, and searches the directory of the
// executable first. A replacement can therefore not be selected from inside
// a running process. Instead, the launcher prepares a directory containing
// Mesa's opengl32.dll and libgallium_wgl.dll (the llvmpipe software
// renderer) together with a copy of its own executable and starts that
// copy. Windows then loads Mesa from the application directory.
//
// The Mesa libraries are embedded into Windows release builds (build tag
// "softgl", see tools/softgl-pack and the build workflow). Builds without
// the tag report Supported() == false and show the plain error message.
package softgl

import "os"

// EnvActive is set in the environment of the relocated copy.
const EnvActive = "STUDIOLAUNCHER_SOFTGL"

// Active reports whether the current process runs with software rendering.
func Active() bool { return os.Getenv(EnvActive) == "1" }

// Supported reports whether this build can switch to software rendering.
func Supported() bool { return supported() }
