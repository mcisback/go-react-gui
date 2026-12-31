package tutorial

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestTutorials follows all tutorials.
func TestTutorials(t *testing.T) {
	if testing.Short() {
		t.Skip("creates projects")
	}
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	greg := filepath.Join(t.TempDir(), "greg.exe")
	if out, err := exec.Command("go", "build", "-o", greg, "../../greg").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	pages, err := filepath.Glob("../../docs/tutorials/[0-9]*.md")
	if err != nil || len(pages) == 0 {
		t.Fatal(pages, err)
	}
	for _, page := range pages {
		t.Run(strings.TrimSuffix(filepath.Base(page), ".md"), func(t *testing.T) {
			t.Parallel()
			text, err := os.ReadFile(page)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(text), "<!-- check -->") {
				t.Error("nothing is checked")
			}
			if err := Follow(string(text), Options{Greg: greg, Framework: repo, Folder: t.TempDir()}); err != nil {
				t.Error(err)
			}
		})
	}
}
