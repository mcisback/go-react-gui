package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/examples/internal/kit"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/themes"
)

// TestTextIsReadable opens every page of the gallery in every theme and compares each text with what is drawn below it:
// at rest, under the pointer, after a click, and in the menus and dialogs that this opens. The contrast must be at least
// 3, which the accessibility guidelines demand of large text and controls. Disabled text is left out.
func TestTextIsReadable(t *testing.T) {
	if testing.Short() {
		t.Skip("takes minutes with the race detector")
	}
	for _, theme := range themes.All() {
		for _, mode := range []string{"light", "dark"} {
			t.Run(theme.Name+"/"+mode, func(t *testing.T) {
				t.Parallel()
				run(t, kit.Look{Theme: theme.Name, Mode: mode, Still: true}, func(w *headless.Window) {
					reported := map[string]bool{}
					check := func(page, when string) (texts []drawnText) {
						// Colors change gradually.
						w.Advance(400 * time.Millisecond)
						w.Advance(400 * time.Millisecond)
						texts = drawnTexts(w.Output.Commands)
						for _, x := range texts {
							if key := page + x.text; x.contrast < 3 && !reported[key] {
								reported[key] = true
								t.Errorf("%s, %s: the contrast of %q is only %.1f", page, when, x.text, x.contrast)
							}
						}
						return texts
					}
					pages := map[string]bool{}
					for _, d := range demos {
						if pages[d.Category] {
							continue
						}
						pages[d.Category] = true
						w.Click(d.Category)
						w.Move(1, 1)
						for _, x := range check(d.Category, "at rest") {
							if x.at.X < 215 { // the navigation
								continue
							}
							px, py := x.at.X+2, x.at.Y+x.at.H/2
							w.Move(px, py)
							check(d.Category, fmt.Sprintf("with the pointer over %q", x.text))
							w.ClickAt(px, py)
							check(d.Category, fmt.Sprintf("after a click on %q", x.text))
							w.Press(backend.KeyArrowDown, 0)
							check(d.Category, fmt.Sprintf("after a click on %q and the arrow key", x.text))
							w.Press(backend.KeyEscape, 0)
							w.Press(backend.KeyEscape, 0)
						}
					}
				})
			})
		}
	}
}

type drawnText struct {
	text     string
	at       geom.Rect
	contrast float64
}

// drawnTexts returns the visible texts of a frame with the contrast to what is below them.
func drawnTexts(commands []backend.Command) (out []drawnText) {
	var clip *geom.Rect
	moved := false
	for i := range commands {
		c := &commands[i]
		switch c.Kind {
		case backend.KindClip:
			clip = &c.Rect
		case backend.KindTransform:
			moved = c.Matrix != nil
		}
		x, y := c.Rect.X+2, c.Rect.Y+c.Rect.H/2
		if c.Kind != backend.KindText || strings.TrimSpace(c.Text) == "" || c.Color.A < 190 || moved || clip != nil && !covers(*clip, 0, x, y) {
			continue
		}
		if below, visible := colorBelow(commands, i, x, y); visible {
			out = append(out, drawnText{c.Text, c.Rect, contrast(mix(c.Color, 1, below), below)})
		}
	}
	return out
}

// colorBelow adds up what is drawn at a point before a command. It reports false if something is drawn above it later.
func colorBelow(commands []backend.Command, at int, x, y float64) (color [3]float64, visible bool) {
	var clip *geom.Rect
	for i := range commands {
		c := &commands[i]
		if c.Kind == backend.KindClip {
			clip = &c.Rect
		}
		if c.Kind != backend.KindFill || clip != nil && !covers(*clip, 0, x, y) || !covers(c.Rect, c.Radius, x, y) {
			continue
		}
		if i > at {
			if c.Color.A > 60 {
				return color, false
			}
			continue
		}
		if c.Gradient != nil {
			color = mix(gradientAt(c, x, y), float64(c.Color.A)/255, color)
		} else {
			color = mix(c.Color, 1, color)
		}
	}
	return color, true
}

func covers(r geom.Rect, radius, x, y float64) bool {
	radius = min(radius, r.W/2, r.H/2)
	qx, qy := math.Abs(x-r.X-r.W/2)-r.W/2+radius, math.Abs(y-r.Y-r.H/2)-r.H/2+radius
	return math.Hypot(max(qx, 0), max(qy, 0))+min(max(qx, qy), 0) <= radius
}

func gradientAt(c *backend.Command, x, y float64) backend.Color {
	r, stops := c.Rect, c.Gradient.Stops
	sin, cos := math.Sincos(c.Gradient.Angle * math.Pi / 180)
	t := ((x-r.X-r.W/2)*sin-(y-r.Y-r.H/2)*cos)/(math.Abs(r.W*sin)+math.Abs(r.H*cos)) + 0.5
	i := 0
	for i < len(stops)-2 && t > stops[i+1].At {
		i++
	}
	p, q := stops[i], stops[i+1]
	k := max(0, min(1, (t-p.At)/(q.At-p.At)))
	m := func(a, b uint8) uint8 { return uint8(float64(a)*(1-k) + float64(b)*k) }
	return backend.Color{R: m(p.Color.R, q.Color.R), G: m(p.Color.G, q.Color.G), B: m(p.Color.B, q.Color.B), A: m(p.Color.A, q.Color.A)}
}

func mix(c backend.Color, opacity float64, below [3]float64) (out [3]float64) {
	a := float64(c.A) / 255 * opacity
	for i, v := range [3]uint8{c.R, c.G, c.B} {
		out[i] = float64(v)/255*a + below[i]*(1-a)
	}
	return out
}

func contrast(a, b [3]float64) float64 {
	luminance := func(c [3]float64) float64 {
		for i, v := range c {
			if v <= 0.04045 {
				c[i] = v / 12.92
			} else {
				c[i] = math.Pow((v+0.055)/1.055, 2.4)
			}
		}
		return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}
