package text_test

import (
	"math"
	"slices"
	"testing"

	"github.com/mcisback/go-react-gui/internal/fonts"
	"github.com/mcisback/go-react-gui/internal/text"
)

func engine(t testing.TB) *text.Engine {
	t.Helper()
	f, err := text.LoadFonts(fonts.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	return text.NewEngine(f)
}

// mono has characters of exactly 6 units.
var mono = text.Font{Family: fonts.Monospace, Size: 10}

func lines(l *text.Layout) []string {
	var out []string
	for _, line := range l.Lines {
		out = append(out, line.Text)
	}
	return out
}

func TestWrap(t *testing.T) {
	e := engine(t)
	unit := e.Layout("x", mono, 0, math.Inf(1)).W
	for _, c := range []struct {
		s     string
		chars float64
		want  []string
	}{
		{"", 99, []string{""}},
		{"one two", 99, []string{"one two"}},
		{"one two three", 8, []string{"one two", "three"}},
		{"one two", 7, []string{"one two"}},
		{"one two", 6, []string{"one", "two"}},
		{"a\n\nb\r\nc", 80, []string{"a", "", "b", "c"}},
		{"abcdefgh ij", 3, []string{"abc", "def", "gh", "ij"}},
		{"no width", 0, []string{"n", "o", "w", "i", "d", "t", "h"}},
		{"e\u0301e\u0301", 1, []string{"e\u0301", "e\u0301"}}, // graphemes stay whole
	} {
		if got := lines(e.Layout(c.s, mono, 0, c.chars*unit)); !slices.Equal(got, c.want) {
			t.Errorf("Layout(%q, %v) = %q, want %q", c.s, c.chars, got, c.want)
		}
	}
}

func TestMetrics(t *testing.T) {
	e := engine(t)
	inf := math.Inf(1)
	l := e.Layout("ab\nabc", mono, 2, inf)
	if l.H != 40 || l.LineHeight != 20 || l.Baseline <= 10 || l.Baseline >= 20 || l.Ascent <= 0 || l.Descent <= 0 {
		t.Errorf("%+v", l)
	}
	if len(l.Lines[1].Glyphs) != 3 || l.W != l.Lines[1].Width {
		t.Errorf("lines: %+v", l.Lines)
	}
	big := mono
	big.Size = 20
	if b := e.Layout("abc", big, 2, inf); math.Abs(b.W-2*l.W) > 1e-9 {
		t.Errorf("twice the size has the width %v instead of %v", b.W, 2*l.W)
	}
	if a, b := e.Layout("a", mono, 0, inf).W, e.Layout("a ", mono, 0, inf).W; b != 2*a {
		t.Errorf("a trailing space is lost: %v, %v", a, b)
	}
}

func TestMeasuredWidthDoesNotWrapAgain(t *testing.T) {
	e := engine(t)
	f := text.Font{Size: 13.7}
	w := e.Layout("one two three", f, 0, math.Inf(1)).W
	if l := e.Layout("one two three", f, 0, w-1e-9); len(l.Lines) != 1 {
		t.Error("rounding made the text wrap")
	}
}

func TestFontsDiffer(t *testing.T) {
	e := engine(t)
	w := func(f text.Font) float64 { return e.Layout("Hello, world", f, 0, math.Inf(1)).W }
	regular := w(text.Font{Size: 16})
	if w(text.Font{Size: 16, Weight: 700}) == regular {
		t.Error("bold is not a different face")
	}
	if w(text.Font{Size: 16, Family: "unknown"}) != regular {
		t.Error("an unknown family does not fall back")
	}
}

func TestBidirectionalText(t *testing.T) {
	// The Go fonts lack Hebrew, but missing glyphs have positions as well.
	e := engine(t)
	l := e.Layout("ab אב cd", mono, 0, math.Inf(1))
	g := l.Lines[0].Glyphs
	if !slices.IsSortedFunc(g, func(a, b text.Glyph) int { return int(a.X - b.X) }) {
		t.Errorf("glyphs are not in visual order: %+v", g)
	}
	if l.Lines[0].Text != "ab אב cd" {
		t.Errorf("text %q", l.Lines[0].Text)
	}
	rtl := e.Layout("אב cd", mono, 0, math.Inf(1)).Lines[0].Glyphs
	ltr := e.Layout("cd", mono, 0, math.Inf(1)).Lines[0].Glyphs
	if rtl[0].ID != ltr[0].ID || rtl[0].X > 1 {
		t.Errorf("in a right-to-left paragraph the last word is not on the left: %+v", rtl)
	}
}

func TestCacheIsUsed(t *testing.T) {
	e := engine(t)
	first := e.Layout("cached", mono, 0, 100)
	if e.Layout("cached", mono, 0, 100) != first {
		t.Error("layout was not cached")
	}
}

func BenchmarkLayoutParagraph(b *testing.B) {
	e := engine(b)
	b.ReportAllocs()
	w := 200.0
	for b.Loop() {
		w += 0.001 // defeats the cache
		e.Layout("The quick brown fox jumps over the lazy dog and keeps running.", text.Font{Size: 14}, 0, w)
	}
}
