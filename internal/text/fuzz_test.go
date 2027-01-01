package text_test

import (
	"math"
	"testing"
	"unicode/utf8"
)

// FuzzLayout arranges arbitrary text. Everything that the user can paste ends up here.
func FuzzLayout(f *testing.F) {
	for _, s := range []string{"", "one two three", "a\n\nb\r\nc", "e\u0301e\u0301", "שלום world", "مرحبا 123 (abc)", "👩‍👩‍👧 👍🏽", "\xff\xfe", "\u202e\u2066x", "a\tb", "日本語", "0000\u20290", "a\u2028b", "\u200d\u200b\ufeff", "\x00"} {
		f.Add(s, 50.0, 0)
		f.Add(s, 0.0, 2)
		f.Add(s, math.Inf(1), 1)
	}
	e := engine(f)
	f.Fuzz(func(t *testing.T, s string, width float64, maxLines int) {
		if len(s) > 2000 || math.IsNaN(width) || width < 0 || maxLines < 0 {
			t.Skip()
		}
		l := e.Layout(s, mono, 0, width, maxLines)
		if len(l.Lines) == 0 || maxLines > 0 && len(l.Lines) > maxLines {
			t.Fatalf("%d lines of at most %d", len(l.Lines), maxLines)
		}
		if bad := func(v float64) bool { return math.IsNaN(v) || math.IsInf(v, 0) || v < 0 }; bad(l.W) || bad(l.H) {
			t.Fatalf("size %v × %v", l.W, l.H)
		}
		from := 0
		for _, line := range l.Lines {
			if line.From < from || line.From > utf8.RuneCountInString(s) {
				t.Fatalf("a line begins at %d, after one at %d, in a text with %d characters", line.From, from, utf8.RuneCountInString(s))
			}
			from = line.From
		}
	})
}
