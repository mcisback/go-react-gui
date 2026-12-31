package backend

import (
	"testing"
	"unsafe"
)

func TestColor(t *testing.T) {
	if c := (Color{1, 2, 3, 200}).Fade(0.5); c != (Color{1, 2, 3, 100}) {
		t.Errorf("Fade: %v", c)
	}
}

// Commands are copied and scanned every frame, so they should stay small.
func TestCommandSize(t *testing.T) {
	if s := unsafe.Sizeof(Command{}); s > 136 {
		t.Errorf("a Command has %d bytes", s)
	}
}
