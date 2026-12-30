package ebitengine

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTransferInParts(t *testing.T) {
	for s, want := range map[string]bool{
		"\x00\x00\x10\x00": true, "\xff\xff\xff\x00": true, "text": false, "🙂": false, "abc": false, "": false,
	} {
		if got := isTransferInParts([]byte(s)); got != want {
			t.Errorf("%q: %v", s, got)
		}
	}
}

func TestClipboardDoesNotFreeze(t *testing.T) {
	block := make(chan struct{})
	defer close(block)
	start := time.Now()
	_, err := abandonAfter(50*time.Millisecond, func(context.Context) (int, error) {
		<-block // ignores the context
		return 0, nil
	})
	if err == nil || time.Since(start) > time.Second {
		t.Errorf("returned %v after %v", err, time.Since(start))
	}
	want := errors.New("x")
	if v, err := abandonAfter(time.Second, func(context.Context) (int, error) { return 3, want }); v != 3 || err != want {
		t.Errorf("got %v, %v", v, err)
	}
}
