package ui

import (
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/mcisback/go-react-gui/internal/appicon"
)

// packagedID is the identifier of a packaged application. "goreactgui package" sets it with the
// linker.
var packagedID string

// installedIcon returns the icon that lies next to a packaged application on Linux. Some desktops
// only show the icon of the window, and do not look for that of the menu entry.
func installedIcon(executable string) []byte {
	if packagedID == "" {
		return nil
	}
	prefix := filepath.Dir(filepath.Dir(executable))
	data, err := os.ReadFile(filepath.Join(prefix, "share", "icons", "hicolor", "512x512", "apps", packagedID+".png"))
	if err != nil || appicon.Check(data) != nil {
		return nil
	}
	return data
}

// systemIcon reports whether the system knows the icon of the application from its package.
func systemIcon(custom bool, goos, executable string) bool {
	if goos == "darwin" && strings.Contains(executable, ".app/Contents/MacOS/") {
		return true // the bundle has the icon in all variants that macOS wants
	}
	return packagedID != "" && !custom
}

// applicationIcon returns the function that makes the icon for the backend, or nil if the
// icon should stay as the system shows it.
func applicationIcon(data []byte) (func(sizes ...int) []*image.NRGBA, error) {
	executable, _ := os.Executable()
	if len(data) == 0 && runtime.GOOS == "linux" {
		data = installedIcon(executable)
	}
	custom := len(data) > 0
	load := sync.OnceValues(func() (image.Image, error) { return appicon.Decode(appicon.Default) })
	if custom {
		// The errors of the application should be reported in any case.
		img, err := appicon.Decode(data)
		if err != nil {
			return nil, err
		}
		load = func() (image.Image, error) { return img, nil }
	}
	if systemIcon(custom, runtime.GOOS, executable) {
		return nil, nil
	}
	return func(sizes ...int) []*image.NRGBA {
		img, err := load()
		if err != nil {
			panic(err) // the included image is valid
		}
		return appicon.Sizes(img, !custom, runtime.GOOS, sizes...)
	}, nil
}
