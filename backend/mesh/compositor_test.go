package mesh

import (
	"math"
	"slices"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

// counter is a Device that only keeps count.
type counter struct {
	targets map[Target]bool
	next    Target
	draws   int
}

func (c *counter) NewTarget(w, h int) (Target, error) {
	c.next++
	c.targets[c.next] = true
	return c.next, nil
}
func (c *counter) FreeTarget(t Target) { delete(c.targets, t) }
func (c *counter) Clear(Target)        {}
func (c *counter) Draw(d Draw) {
	c.draws++
	if d.To != 0 && !c.targets[d.To] || d.From != 0 && !c.targets[d.From] || d.From != 0 && d.From == d.To {
		panic("invalid target")
	}
}

func TestBackdropIsCachedAndTargetsAreReused(t *testing.T) {
	dev := &counter{targets: map[Target]bool{}}
	c := NewCompositor(dev)
	black := backend.Color{A: 255}
	frame := func(below, above float64) {
		t.Helper()
		err := c.Render(0, []backend.Command{
			{Kind: backend.KindFill, Rect: geom.Rect{X: below, W: 50, H: 50}, Color: black},
			{Kind: backend.KindBackdrop, Rect: geom.Rect{W: 100, H: 100}, Width: 10, Color: black},
			{Kind: backend.KindLayer, Rect: geom.Rect{X: 100, W: 100, H: 100}, Color: black, Width: 2},
			{Kind: backend.KindFill, Rect: geom.Rect{X: 100 + above, W: 50, H: 50}, Color: black},
			{Kind: backend.KindLayerEnd},
		}, 1, 300, 200)
		if err != nil {
			t.Fatal(err)
		}
	}
	frame(0, 0)
	targets := len(dev.targets)
	for i := range 20 {
		frame(0, float64(i)) // only what is above moves
	}
	if c.Blurs != 1 {
		t.Errorf("the backdrop was blurred %d times", c.Blurs)
	}
	frame(1, 0)
	frame(1, 0)
	c.TextureChanged()
	frame(1, 0)
	if c.Blurs != 3 {
		t.Errorf("the backdrop was blurred %d times, want 3", c.Blurs)
	}
	if n := len(dev.targets); n > targets+3 {
		t.Errorf("the number of targets grew from %d to %d", targets, n)
	}
	for range targetLifetime + 2 {
		if err := c.Render(0, []backend.Command{{Kind: backend.KindFill, Rect: geom.Rect{W: 5, H: 5}, Color: black}}, 1, 300, 200); err != nil {
			t.Fatal(err)
		}
	}
	if len(dev.targets) != 0 {
		t.Errorf("%d unused targets are kept", len(dev.targets))
	}
	dev.draws = 0
	frame(0, 0)
	c.Close()
	if len(dev.targets) != 0 {
		t.Errorf("%d targets are left after Close", len(dev.targets))
	}
}

func TestPlainFramesNeedNoTargets(t *testing.T) {
	dev := &counter{targets: map[Target]bool{}}
	c := NewCompositor(dev)
	var commands []backend.Command
	for i := range 100 {
		commands = append(commands, backend.Command{Kind: backend.KindFill, Rect: geom.Rect{X: float64(i), W: 5, H: 5}, Color: backend.Color{A: 100}})
	}
	if err := c.Render(0, commands, 1, 200, 200); err != nil || dev.next != 0 || dev.draws != 1 {
		t.Errorf("%v, %d targets, %d draw calls", err, dev.next, dev.draws)
	}
}

func TestExtremeBlurHasFewWeights(t *testing.T) {
	for _, sigma := range []float64{0.3, 4, 64, 1e4, 1e12, math.Inf(1)} {
		offsets, weights := kernel(sigma)
		sum := float32(0)
		for _, w := range weights {
			sum += w
		}
		if len(offsets) != len(weights) || len(weights) > 200 || math.Abs(float64(sum-1)) > 1e-4 {
			t.Errorf("sigma %v: %d weights, sum %v", sigma, len(weights), sum)
		}
		if middle := slices.Max(weights); sigma >= 64 && middle > 0.2 {
			t.Errorf("sigma %v: the middle has the weight %v, so the picture stays sharp", sigma, middle)
		}
	}
}
