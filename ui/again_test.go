package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

func TestStartedAgain(t *testing.T) {
	folder, err := os.MkdirTemp("", "again") // t.TempDir is too long for a socket
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(folder)
	first, err := startOnce(folder, "com.example.notes", nil)
	if err != nil {
		t.Fatal(err)
	}
	starts := make(chan []string, 10)
	go serve(first, func(args []string) { starts <- args })
	for i := range 3 {
		want := []string{"open", fmt.Sprintf("file %d.txt", i)}
		if l, err := startOnce(folder, "com.example.notes", want); !errors.Is(err, errStarted) || l != nil {
			t.Fatalf("start %d: %v", i, err)
		}
		if got := <-starts; !slices.Equal(got, want) {
			t.Errorf("%q, want %q", got, want)
		}
	}
	other, err := startOnce(folder, "com.example.other", nil)
	if err != nil {
		t.Fatal("another application:", err)
	}
	other.Close()
	first.Close()
	// A program that was ended leaves its file.
	files, _ := os.ReadDir(folder)
	for _, f := range files {
		os.Remove(filepath.Join(folder, f.Name()))
	}
	again, err := startOnce(folder, "com.example.notes", nil)
	if err != nil {
		t.Fatal("after the end:", err)
	}
	again.Close()
}

func TestStartedAgainAfterACrash(t *testing.T) {
	folder, err := os.MkdirTemp("", "again")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(folder)
	l, err := startOnce(folder, "x.y", nil)
	if err != nil {
		t.Fatal(err)
	}
	files, _ := os.ReadDir(folder)
	l.Close()
	if err := os.WriteFile(filepath.Join(folder, files[0].Name()), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if l, err = startOnce(folder, "x.y", nil); err != nil {
		t.Fatal(err)
	}
	l.Close()
}

// Only one of several that are started at the same time stays.
func TestStartedAtTheSameTime(t *testing.T) {
	folder, err := os.MkdirTemp("", "again")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(folder)
	var wait sync.WaitGroup
	var mu sync.Mutex
	stays := 0
	for range 8 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			l, err := startOnce(folder, "x.y", nil)
			if err == nil {
				t.Cleanup(func() { l.Close() })
				go serve(l, func([]string) {})
				mu.Lock()
				stays++
				mu.Unlock()
			} else if !errors.Is(err, errStarted) {
				t.Error(err)
			}
		}()
	}
	wait.Wait()
	if stays != 1 {
		t.Errorf("%d applications are running", stays)
	}
}
