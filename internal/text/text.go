// Package text shapes text and breaks it into lines, and caches the result.
package text

import (
	"math"
	"slices"
	"strings"
	"unicode"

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

// Layout wraps s to maxW, which may be infinite. lineHeight is a multiple of
// the font size; 0 selects the font's natural line height.
func (e *Engine) Layout(s string, f Font, lineHeight, maxW float64) *Layout {
	k := cacheKey{s, f, lineHeight, maxW}
	if l := e.young[k]; l != nil {
		return l
	}
	l := e.old[k]
	if l == nil {
		l = e.layout(s, f, lineHeight, maxW)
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
	for para := range strings.SplitSeq(s, "\n") {
		e.paragraph(l, para, f, faces, maxW)
	}
	for _, line := range l.Lines {
		l.W = max(l.W, line.Width)
	}
	l.H = l.LineHeight * float64(len(l.Lines))
	return l
}

func (e *Engine) paragraph(l *Layout, para string, f Font, faces *fontmap, maxW float64) {
	para = strings.ReplaceAll(para, "\t", "    ")
	runes := []rune(para)
	if len(runes) == 0 || f.Size <= 0 {
		l.Lines = append(l.Lines, Line{Text: para})
		return
	}
	for i, r := range runes {
		if unicode.IsControl(r) {
			runes[i] = ' '
		}
	}
	direction := baseDirection(runes)
	runs := e.segmenter.Split(shaping.Input{
		Text: runes, RunEnd: len(runes), Direction: direction,
		Size: fixed.I(shapeSize), Language: language.DefaultLanguage(),
	}, faces)
	shaped := make([]shaping.Output, len(runs))
	for i, run := range runs {
		shaped[i] = e.shaper.Shape(run)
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
				if g.Width != 0 {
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
			line.Text = string(runes[from:to])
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
