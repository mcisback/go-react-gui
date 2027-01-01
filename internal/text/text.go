// Package text shapes text and breaks it into lines, and caches the result.
package text

import (
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/bidi"
)

// Glyph is a positioned glyph.
type Glyph struct {
	ID   font.GID
	Face uint16  // index in Fonts.Faces
	X, Y float32 // logical units from the start of the baseline, y down
}

// Line is one line of laid out text.
type Line struct {
	Text   string
	Width  float64
	Glyphs []Glyph // from left to right
	From   int     // index of the first character in the text, in runes
}

// Layout is a laid out paragraph. It must not be modified.
type Layout struct {
	Lines           []Line
	W, H            float64
	LineHeight      float64
	Baseline        float64 // from the top of a line
	Ascent, Descent float64
}

type cacheKey struct {
	s          string
	font       Font
	lineHeight float64
	maxW       float64
	maxLines   int
}

// maxCached bounds each of the two cache generations.
const maxCached = 4096

// Text is shaped at a fixed size and scaled afterwards, so that its proportions do
// not depend on the size. An em then has 256*64 units.
const (
	shapeSize = 256
	emUnits   = shapeSize * 64
	unlimited = math.MaxInt32 / 2
)

// Engine lays out text.
type Engine struct {
	Fonts *Fonts
	// Entries move from old to young when used. When young fills up it
	// becomes old, which drops everything not used recently.
	young, old map[cacheKey]*Layout

	segmenter shaping.Segmenter
	shaper    shaping.HarfbuzzShaper
	wrapper   shaping.LineWrapper
}

// NewEngine returns an Engine that uses the given fonts.
func NewEngine(f *Fonts) *Engine {
	return &Engine{Fonts: f, young: map[cacheKey]*Layout{}}
}

// Reset forgets all layouts, after the fonts have changed.
func (e *Engine) Reset() { e.young, e.old = map[cacheKey]*Layout{}, nil }

// Layout wraps s to maxW, which may be infinite. lineHeight is a multiple of
// the font size; 0 selects the font's natural line height. If maxLines is not 0, text beyond
// that many lines is replaced by an ellipsis.
func (e *Engine) Layout(s string, f Font, lineHeight, maxW float64, maxLines int) *Layout {
	k := cacheKey{s, f, lineHeight, maxW, maxLines}
	if l := e.young[k]; l != nil {
		return l
	}
	l := e.old[k]
	if l == nil {
		l = e.layout(s, f, lineHeight, maxW)
		if maxLines > 0 && len(l.Lines) > maxLines {
			l = e.truncate(l, s, f, lineHeight, maxW, maxLines)
		}
	}
	if len(e.young) >= maxCached {
		e.old, e.young = e.young, make(map[cacheKey]*Layout)
	}
	e.young[k] = l
	return l
}

func (e *Engine) layout(s string, f Font, lineHeight, maxW float64) *Layout {
	faces := e.Fonts.match(f)
	l := &Layout{LineHeight: lineHeight * f.Size}
	gap := 0.0
	if ext, ok := faces.faces[0].FontHExtents(); ok {
		em := f.Size / float64(faces.faces[0].Upem())
		l.Ascent, l.Descent, gap = float64(ext.Ascender)*em, -float64(ext.Descender)*em, float64(ext.LineGap)*em
	}
	if lineHeight <= 0 {
		l.LineHeight = l.Ascent + l.Descent + gap
	}
	l.Baseline = (l.LineHeight-l.Ascent-l.Descent)/2 + l.Ascent

	s = strings.ReplaceAll(s, "\r\n", "\n")
	if strings.Contains(s, "\n") {
		// Paragraphs are cached one by one, so that a change in a long text only
		// lays out the paragraph that it affects.
		from := 0
		for para := range strings.SplitSeq(s, "\n") {
			for _, line := range e.Layout(para, f, lineHeight, maxW, 0).Lines {
				line.From += from
				l.Lines = append(l.Lines, line)
			}
			from += utf8.RuneCountInString(para) + 1
		}
	} else {
		e.paragraph(l, s, f, faces, maxW)
	}
	for _, line := range l.Lines {
		l.W = max(l.W, line.Width)
	}
	l.H = l.LineHeight * float64(len(l.Lines))
	return l
}

// truncate cuts a layout off after some lines.
func (e *Engine) truncate(full *Layout, s string, f Font, lineHeight, maxW float64, maxLines int) *Layout {
	l := *full
	l.Lines = append([]Line(nil), full.Lines[:maxLines]...)
	last := &l.Lines[maxLines-1]
	rest := []rune(strings.ReplaceAll(s, "\r\n", "\n"))[last.From:]
	if i := slices.Index(rest, '\n'); i >= 0 {
		rest = rest[:i]
	}
	// As many characters as fit together with the ellipsis.
	lo, hi := 0, len(rest)
	cut := func(n int) string { return strings.TrimRight(string(rest[:n]), " ") + "…" }
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if e.Layout(cut(mid), f, lineHeight, math.Inf(1), 0).W <= maxW+0.01 {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	from := last.From
	*last = e.Layout(cut(lo), f, lineHeight, math.Inf(1), 0).Lines[0]
	last.From = from
	l.W = 0
	for _, line := range l.Lines {
		l.W = max(l.W, line.Width)
	}
	l.H = l.LineHeight * float64(maxLines)
	return &l
}

// tabWidth is that of a tab in spaces.
const tabWidth = 4

func (e *Engine) paragraph(l *Layout, para string, f Font, faces *fontmap, maxW float64) {
	runes := []rune(para)
	if len(runes) == 0 || f.Size <= 0 {
		l.Lines = append(l.Lines, Line{Text: para})
		return
	}
	tabs, selected := false, false
	for i, r := range runes {
		tabs, selected = tabs || r == '\t', selected || r == asPicture
		// The wrapper panics after a separator inside of a paragraph. Some programs copy them instead of line breaks.
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			runes[i] = ' '
		}
	}
	direction := baseDirection(runes)
	input := shaping.Input{
		Text: runes, RunEnd: len(runes), Direction: direction,
		Size: fixed.I(shapeSize), Language: language.DefaultLanguage(),
	}
	var runs []shaping.Input
	if !selected {
		runs = e.segmenter.Split(input, faces)
	} else {
		for _, p := range parts(runes) {
			var fonts shaping.Fontmap = faces
			if p.emoji {
				fonts = emojimap{faces}
			}
			input.RunStart, input.RunEnd = p.from, p.to
			runs = append(runs, e.segmenter.Split(input, fonts)...) // which uses its result again
		}
	}
	shaped := make([]shaping.Output, len(runs))
	for i, run := range runs {
		shaped[i] = e.shaper.Shape(run)
		if tabs {
			original := []rune(para)
			for j := range shaped[i].Glyphs {
				if g := &shaped[i].Glyphs[j]; original[g.TextIndex()] == '\t' {
					g.Advance *= tabWidth
				}
			}
			shaped[i].RecalculateAll()
		}
		if run.Face != faces.faces[0] && pictures(run.Face) {
			// A space in a font with emoji is as wide as they are.
			if gid, ok := faces.faces[0].NominalGlyph(' '); ok {
				space := fixed.Int26_6(faces.faces[0].HorizontalAdvance(gid) / float32(faces.faces[0].Upem()) * emUnits)
				for j := range shaped[i].Glyphs {
					if g := &shaped[i].Glyphs[j]; runes[g.TextIndex()] == ' ' {
						g.Advance = space
						if tabs && []rune(para)[g.TextIndex()] == '\t' {
							g.Advance *= tabWidth
						}
					}
				}
				shaped[i].RecalculateAll()
			}
		}
	}

	perUnit := f.Size / emUnits
	limit := fixed.Int26_6(unlimited)
	if !math.IsInf(maxW, 1) {
		// Rounded up a little, for widths that went through layout.
		limit = fixed.Int26_6(min(unlimited, (max(0, maxW)+0.01)/perUnit))
	}
	lines, _ := e.wrapper.WrapParagraphF(shaping.WrapConfig{Direction: direction}, limit, runes, shaping.NewSliceIterator(shaped))

	for i, runs := range lines {
		slices.SortFunc(runs, func(a, b shaping.Output) int { return int(a.VisualIndex - b.VisualIndex) })
		line := Line{}
		from, to := len(runes), 0
		x, last := fixed.Int26_6(0), fixed.Int26_6(0)
		for _, run := range runs {
			from, to = min(from, run.Runes.Offset), max(to, run.Runes.Offset+run.Runes.Count)
			face := faces.indexOf(run.Face)
			for _, g := range run.Glyphs {
				// Glyphs without extent, such as spaces, only take up room.
				if g.Width != 0 || layered(run.Face, g.GlyphID) {
					line.Glyphs = append(line.Glyphs, Glyph{
						ID: g.GlyphID, Face: face,
						X: float32(float64(x+g.XOffset) * perUnit), Y: float32(-float64(g.YOffset) * perUnit),
					})
				}
				x += g.Advance
				last = g.Advance
			}
		}
		line.Width = float64(x) * perUnit
		if from < to {
			line.Text, line.From = string(runes[from:to]), from
		}
		trimmed := strings.TrimRight(line.Text, " ")
		if i < len(lines)-1 {
			line.Text = trimmed
		} else if len(trimmed) < len(line.Text) && last == 0 && math.IsInf(maxW, 1) {
			// The wrapper may drop the last space of a line. At the end of the
			// text it separates it from what follows.
			if gid, ok := faces.faces[0].NominalGlyph(' '); ok {
				line.Width += float64(faces.faces[0].HorizontalAdvance(gid)) / float64(faces.faces[0].Upem()) * f.Size
			}
		}
		if line.Text == "" && len(lines) > 1 {
			continue // nothing but the space at a break
		}
		l.Lines = append(l.Lines, line)
	}
}

// layered reports whether a glyph consists of colored shapes. It may have no outline of its own, and then no size.
func layered(f *font.Face, g font.GID) bool {
	if f.COLR == nil {
		return false
	}
	_, ok := f.GlyphDataColor(g)
	return ok
}

// baseDirection is the direction of the first character that has one.
func baseDirection(runes []rune) di.Direction {
	for _, r := range runes {
		if r < 0x590 {
			if unicode.IsLetter(r) {
				return di.DirectionLTR
			}
			continue
		}
		p, _ := bidi.LookupRune(r)
		switch p.Class() {
		case bidi.L:
			return di.DirectionLTR
		case bidi.R, bidi.AL:
			return di.DirectionRTL
		}
	}
	return di.DirectionLTR
}
