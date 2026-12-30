// Package text breaks strings into lines and caches the result. Shaping, which
// needs font files, is delegated to a Shaper supplied by the backend.
package text

import (
	"math"
	"strings"

	"github.com/go-text/typesetting/segmenter"
)

// Font selects a face. The zero Family is the built-in sans-serif font.
type Font struct {
	Family string
	Size   float64
	Weight int // 100 to 900; 0 means 400
	Italic bool
}

// Metrics describes the vertical extent of a font.
type Metrics struct{ Ascent, Descent, LineGap float64 }

// Shaper measures single lines of text. Its methods are called only from the
// UI thread.
type Shaper interface {
	Advance(f Font, s string) float64
	Metrics(f Font) Metrics
}

// Line is one line of laid out text.
type Line struct {
	Text  string
	Width float64
}

// Layout is a laid out paragraph. It must not be modified.
type Layout struct {
	Lines      []Line
	W, H       float64
	LineHeight float64
	Baseline   float64 // from the top of a line
}

type cacheKey struct {
	s          string
	font       Font
	lineHeight float64
	maxW       float64
}

// maxCached bounds each of the two cache generations.
const maxCached = 4096

// Engine lays out text.
type Engine struct {
	shaper Shaper
	// Entries move from old to young when used. When young fills up it
	// becomes old, which drops everything not used recently.
	young, old map[cacheKey]*Layout
	seg        segmenter.Segmenter
}

// NewEngine returns an Engine that measures with the given Shaper.
func NewEngine(s Shaper) *Engine {
	return &Engine{shaper: s, young: map[cacheKey]*Layout{}}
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
	m := e.shaper.Metrics(f)
	l := &Layout{LineHeight: lineHeight * f.Size}
	if lineHeight <= 0 {
		l.LineHeight = m.Ascent + m.Descent + m.LineGap
	}
	l.Baseline = (l.LineHeight-m.Ascent-m.Descent)/2 + m.Ascent

	s = strings.ReplaceAll(s, "\r\n", "\n")
	for para := range strings.SplitSeq(s, "\n") {
		w := e.shaper.Advance(f, para)
		if fits(w, maxW) {
			l.Lines = append(l.Lines, Line{para, w})
		} else {
			e.wrap(l, para, f, maxW)
		}
	}
	for _, line := range l.Lines {
		l.W = max(l.W, line.Width)
	}
	l.H = l.LineHeight * float64(len(l.Lines))
	return l
}

// fits allows for the rounding error of a width that went through layout.
func fits(w, maxW float64) bool { return math.IsInf(maxW, 1) || w <= maxW+0.01 }

// wrap breaks a paragraph greedily at the opportunities defined by the Unicode
// line breaking algorithm. Words wider than a line are broken between
// grapheme clusters.
func (e *Engine) wrap(l *Layout, para string, f Font, maxW float64) {
	var line string
	emit := func() {
		if line != "" {
			t := strings.TrimRight(line, " \t")
			l.Lines = append(l.Lines, Line{t, e.shaper.Advance(f, t)})
			line = ""
		}
	}
	// add appends a piece to the line and reports whether it fit.
	add := func(piece string) bool {
		if !fits(e.shaper.Advance(f, strings.TrimRight(line+piece, " \t")), maxW) {
			return false
		}
		line += piece
		return true
	}

	e.seg.Init([]rune(para))
	var words []string
	for it := e.seg.LineIterator(); it.Next(); {
		words = append(words, string(it.Line().Text))
	}
	for _, word := range words {
		if add(word) {
			continue
		}
		emit()
		if add(word) {
			continue
		}
		e.seg.Init([]rune(word))
		for it := e.seg.GraphemeIterator(); it.Next(); {
			g := string(it.Grapheme().Text)
			if !add(g) {
				emit()
				line = g // always make progress, however narrow the line
			}
		}
	}
	emit()
}
