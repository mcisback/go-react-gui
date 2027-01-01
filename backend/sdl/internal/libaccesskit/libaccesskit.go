// Package libaccesskit contains the AccessKit library, which connects screen readers, and loads it. See README.md for the origin
// of the files.
package libaccesskit

import (
	"runtime"

	"github.com/mcisback/go-react-gui/backend/sdl/internal/libsdl"
)

// Version is the version of the included library.
const Version = "0.24.0"

// EnvPath is the environment variable that selects another library file. With "off", there is none.
const EnvPath = "GOREACTGUI_ACCESSKIT"

// Load loads the library and returns a handle for looking up functions.
func Load() (uintptr, error) {
	name := map[string]string{"windows": "accesskit.dll", "darwin": "libaccesskit.dylib"}[runtime.GOOS]
	if name == "" {
		name = "libaccesskit.so"
	}
	return libsdl.Open("AccessKit", "accesskit-"+Version, name, EnvPath, compressed)
}
