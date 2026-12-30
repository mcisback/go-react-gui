package libsdl

import (
	"os"
	"testing"
)

func TestStore(t *testing.T) {
	base := t.TempDir()
	path, err := store(base, "lib", []byte("content"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	again, err := store(base, "lib", []byte("content"))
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
