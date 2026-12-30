package ebitengine

import (
	"slices"
	"testing"
)

func TestEdges(t *testing.T) {
	const up, down = false, true
	for _, c := range []struct {
		name                       string
		was, pressed, released, is bool
		want                       []bool
	}{
		{"nothing", up, false, false, up, nil},
		{"held", down, false, false, down, nil},
		{"press", up, true, false, down, []bool{down}},
		{"release", down, false, true, up, []bool{up}},
		{"click within a frame", up, true, true, up, []bool{down, up}},
		{"release and press within a frame", down, true, true, down, []bool{up, down}},
		{"missed release", down, false, false, up, []bool{up}},
	} {
		if got := edges(c.was, c.pressed, c.released, c.is); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
