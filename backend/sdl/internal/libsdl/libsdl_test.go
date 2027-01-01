package libsdl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStore(t *testing.T) {
	base := t.TempDir()
	path, err := store(base, "lib-1", "lib", []byte("content"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	again, err := store(base, "lib-1", "lib", []byte("content"))
	if err != nil || again != path {
		t.Fatalf("%q, %v", again, err)
	}
	if b, _ := os.ReadFile(path); string(b) != "content" {
		t.Errorf("a damaged file was not replaced: %q", b)
	}
}

func TestLoad(t *testing.T) {
	if len(compressed) == 0 {
		t.Skip("no library for this platform")
	}
	if h, err := Load(); err != nil || h == 0 {
		t.Fatalf("%v, %v", h, err)
	}
}

// A cache folder can be missing, full or not writable. The application has to start nevertheless.
func TestUnpackWithoutACacheFolder(t *testing.T) {
	if len(compressed) == 0 {
		t.Skip("no library for this platform")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"XDG_CACHE_HOME", "HOME", "LocalAppData"} {
		t.Setenv(name, file)
	}
	path, err := unpack("sdl-"+Version, "lib", compressed)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(filepath.Dir(path)))
	if strings.HasPrefix(path, file) {
		t.Errorf("it is in %s", path)
	}
	if info, err := os.Stat(path); err != nil || info.Size() < 1<<20 {
		t.Errorf("%v, %v", info, err)
	}
}
