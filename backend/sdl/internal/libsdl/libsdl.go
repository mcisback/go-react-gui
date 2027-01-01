// Package libsdl contains the SDL library for the supported platforms and loads
// it. See README.md for the origin of the files.
package libsdl

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

// Version is the version of the included library.
const Version = "3.4.22"

// EnvPath is the environment variable that selects another library file.
const EnvPath = "GOREACTGUI_SDL"

var fileNames = map[string]string{"windows": "SDL3.dll", "darwin": "libSDL3.dylib"}

// Load loads the library and returns a handle for looking up functions.
func Load() (uintptr, error) {
	name := fileNames[runtime.GOOS]
	if name == "" {
		name = "libSDL3.so.0"
	}
	return Open("SDL", "sdl-"+Version, name, EnvPath, compressed)
}

// Open loads another library that is included in the same way. folder contains its version, and env is the environment variable
// that selects another file.
func Open(title, folder, name, env string, compressed []byte) (uintptr, error) {
	path := os.Getenv(env)
	if path == "" {
		if len(compressed) == 0 {
			return 0, fmt.Errorf("there is no %s library for %s/%s; set %s to the path of one", title, runtime.GOOS, runtime.GOARCH, env)
		}
		var err error
		if path, err = unpack(folder, name, compressed); err != nil {
			return 0, fmt.Errorf("unpack %s: %w", title, err)
		}
	}
	h, err := open(path)
	if err != nil {
		return 0, fmt.Errorf("load %s: %w", title, err)
	}
	return h, nil
}

// unpack writes the library to the user's cache folder, unless it is there
// already, and returns its path. Systems can load libraries only from files.
func unpack(folder, name string, compressed []byte) (string, error) {
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return "", err
	}
	lib, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	cache, err := os.UserCacheDir()
	if err == nil {
		var path string
		if path, err = store(filepath.Join(cache, "goreactgui"), folder, name, lib); err == nil {
			return path, nil
		}
	}
	// Without a usable cache folder, a new private one is needed every time.
	tmp, tmpErr := os.MkdirTemp("", "goreactgui-")
	if tmpErr != nil {
		return "", errors.Join(err, tmpErr)
	}
	return store(tmp, folder, name, lib)
}

// store makes sure that a folder below base contains exactly the library.
func store(base, folder, name string, lib []byte) (string, error) {
	sum := sha256.Sum256(lib)
	dir := filepath.Join(base, fmt.Sprintf("%s-%x", folder, sum[:6]))
	path := filepath.Join(dir, name)
	if have, err := os.ReadFile(path); err == nil && bytes.Equal(have, lib) {
		return path, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	// Other processes may do the same right now, so the file has to appear
	// complete or not at all.
	f, err := os.CreateTemp(dir, name+".*")
	if err != nil {
		return "", err
	}
	_, err = f.Write(lib)
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return path, nil
}
