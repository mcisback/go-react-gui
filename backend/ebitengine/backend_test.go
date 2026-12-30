package ebitengine

import (
	"slices"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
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

func TestTextComesBeforeTheKeyThatEndsIt(t *testing.T) {
	key := func(k backend.Key) backend.Event { return backend.Event{Kind: backend.EventKey, Key: k, Down: true} }
	k, enter, left := key(backend.KeyK), key(backend.KeyEnter), key(backend.KeyArrowLeft)
	text := backend.Event{Kind: backend.EventText, Text: "k"}
	for _, c := range []struct{ in, want []backend.Event }{
		{nil, []backend.Event{text}},
		{[]backend.Event{k}, []backend.Event{k, text}},
		{[]backend.Event{k, enter}, []backend.Event{k, text, enter}},
		{[]backend.Event{left, k}, []backend.Event{left, k, text}},
	} {
		if got := insertText(slices.Clone(c.in), "k"); !slices.Equal(got, c.want) {
			t.Errorf("got %+v, want %+v", got, c.want)
		}
	}
}
