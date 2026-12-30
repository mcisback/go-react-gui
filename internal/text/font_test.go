package text

import (
	"slices"
	"testing"
)

func TestMatchFiles(t *testing.T) {
	files := []FontFile{
		{Family: "Custom", Weight: 300},
		{Weight: 400}, {Weight: 400, Italic: true}, {Weight: 700},
		{Family: "mono"}, {Family: "mono", Weight: 700},
	}
	for _, c := range []struct {
		font Font
		want []int
	}{
		{Font{}, []int{1, 0, 4}},
		{Font{Weight: 600}, []int{3, 0, 5}},
		{Font{Weight: 700, Italic: true}, []int{2, 0, 5}},
		{Font{Family: "mono"}, []int{4, 0, 1}},
		{Font{Family: "unknown"}, []int{0, 1, 4}},
	} {
		if got := matchFiles(files, c.font); !slices.Equal(got, c.want) {
			t.Errorf("matchFiles(%+v) = %v, want %v", c.font, got, c.want)
		}
	}
}
