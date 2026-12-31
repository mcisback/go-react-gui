package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReferenceIsUpToDate(t *testing.T) {
	pages, missing := generate("../..")
	for _, m := range missing {
		t.Errorf("no description for %s; add a comment, or an entry in words.go", m)
	}
	for name, want := range pages {
		got, err := os.ReadFile(filepath.Join("..", "..", "docs", "reference", name))
		if err != nil {
			t.Error(err)
		} else if strings.ReplaceAll(string(got), "\r\n", "\n") != want {
			t.Errorf("docs/reference/%s is out of date; run: go run ./internal/docgen", name)
		}
	}
}
