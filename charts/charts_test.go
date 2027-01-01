package charts

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

func run(t testing.TB, app func(ui.Context) ui.Node, script func(*headless.Window)) {
	t.Helper()
	b := headless.New(script)
	err := ui.Run(ui.WindowOptions{Backend: b, Width: 640, Height: 400, OnError: func(err error) { t.Errorf("unexpected: %v", err) }}, func(ctx ui.Context) ui.Node {
		return ui.ColumnWithProps(ui.StackProps{Grow: 1}, app(ctx))
	})
	if err != nil {
		t.Fatal(err)
	}
}

var fill = ui.Style{Grow: 1}

func TestTicks(t *testing.T) {
	for _, c := range []struct {
		lo, hi float64
		n      int
		want   string
	}{
		{0, 100, 5, "0 20 40 60 80 100"}, {-3, 7, 5, "-2 0 2 4 6"}, {0, 0.3, 3, "0.0 0.1 0.2 0.3"}, {0, 1234567, 4, "0 500,000 1,000,000"}, {5, 5, 4, "5"},
	} {
		at, step := ticks(c.lo, c.hi, c.n)
		var got []string
		for _, v := range at {
			got = append(got, FormatNumber(v, step))
		}
		if s := strings.Join(got, " "); s != c.want {
			t.Errorf("%v to %v: %s, want %s", c.lo, c.hi, s, c.want)
		}
	}
	if lo, hi := round(3, 97, 5); lo != 0 || hi != 100 {
		t.Errorf("rounded to %v, %v", lo, hi)
	}
	at := func(s string) float64 {
		v, err := time.Parse("2006-01-02 15:04", s)
		if err != nil {
			t.Fatal(err)
		}
		return Seconds(v)
	}
	for _, c := range [][3]string{
		{"2027-01-01 09:07", "2027-01-01 10:20", "09:15 09:30 09:45 10:00 10:15"},
		{"2027-01-30 00:00", "2027-02-02 12:00", "30 Jan|31 Jan|1 Feb|2 Feb"},
		{"2026-11-10 00:00", "2027-04-02 00:00", "Dec 2026|Jan 2027|Feb 2027|Mar 2027|Apr 2027"},
		{"2003-01-01 00:00", "2027-01-01 00:00", "2005 2010 2015 2020 2025"},
	} {
		values, layout := timeTicks(at(c[0]), at(c[1]), 5, time.UTC)
		var got []string
		for _, v := range values {
			got = append(got, time.Unix(int64(v), 0).UTC().Format(layout))
		}
		if s := strings.Join(got, "|"); s != strings.ReplaceAll(c[2], " ", map[bool]string{true: " ", false: "|"}[strings.Contains(c[2], "|")]) {
			t.Errorf("%s to %s: %s", c[0], c[1], s)
		}
	}
}

func TestPointingAndLegend(t *testing.T) {
	var clicked []int
	run(t, func(ctx ui.Context) ui.Node {
		return Chart(ChartProps{
			Title: "Sales", Labels: []string{"Jan", "Feb", "Mar", "Apr"}, Style: fill,
			Series:     []Series{{Name: "Shoes", Kind: Bars, Y: []float64{10, 20, 30, 40}}, {Name: "Hats", Y: []float64{5, math.NaN(), 15, 2000}}},
			References: []Reference{{Value: 1000, Label: "Goal"}}, OnSelect: func(s, i int) { clicked = append(clicked, i) },
		})
	}, func(w *headless.Window) {
		if got := w.Text(); got != "Sales|0|500|1,000|1,500|2,000|Jan|Feb|Mar|Apr|Goal|Shoes|Hats" {
			t.Errorf("chart %q", got)
		}
		r := w.Find("Mar")
		w.ClickAt(r.X+r.W/2, 200)
		if got := w.Text(); !strings.Contains(got, "|Mar|Shoes|30|Hats|15|") {
			t.Errorf("tip %q", got)
		}
		w.Press(ui.KeyArrowLeft, 0)
		if got := w.Text(); !strings.Contains(got, "|Feb|Shoes|20|Shoes|Hats") {
			t.Errorf("a gap is shown: %q", got)
		}
		w.Press(ui.KeyArrowRight, 0)
		w.Press(ui.KeyArrowRight, 0)
		w.Press(ui.KeyArrowRight, 0)
		w.Press(ui.KeyEnter, 0)
		if !slices.Equal(clicked, []int{2, 3}) {
			t.Errorf("clicked %v", clicked)
		}
		w.Press(ui.KeyEscape, 0)
		w.Click("Hats")
		w.Move(0, 0)
		if got := w.Text(); strings.Contains(got, "2,000") {
			t.Errorf("the axis did not adapt: %q", got)
		}
		w.Click("Hats")
		if !strings.Contains(w.Text(), "2,000") {
			t.Error("the series did not return")
		}
	})
}

func TestZoom(t *testing.T) {
	var y []float64
	for i := range 1001 {
		y = append(y, float64(i))
	}
	run(t, func(ctx ui.Context) ui.Node {
		return Chart(ChartProps{Series: []Series{{X: y, Y: y}}, Zoom: true, Style: fill})
	}, func(w *headless.Window) {
		all := w.Text()
		w.Move(340, 200)
		w.Frame(backend.Event{Kind: backend.EventScroll, DY: -800})
		if w.Text() == all || strings.Contains(w.Text(), "|0|") {
			t.Errorf("not zoomed: %q", w.Text())
		}
		before := w.Text()
		w.Button(true)
		w.Move(200, 200)
		w.Button(false)
		if w.Text() == before {
			t.Errorf("not moved: %q", w.Text())
		}
		w.Frame(backend.Event{Kind: backend.EventScroll, DY: 1e5})
		w.Move(0, 0)
		if w.Text() != all {
			t.Errorf("zoomed out: %q, want %q", w.Text(), all)
		}
	})
}

func TestReductionKeepsPeaks(t *testing.T) {
	x, y := make([]float64, 1_000_000), make([]float64, 1_000_000)
	for i := range x {
		x[i], y[i] = float64(i), math.Sin(float64(i)/1e5)
	}
	y[123_456], y[777_777] = 50, -50
	d := &data{p: &ChartProps{Series: []Series{{X: x, Y: y}}}, memory: &memory{samples: map[int]sample{}}}
	s := d.reduce(0, 0, 999_999, 800)
	if len(s.points) > 3300 || s.lo != -50 || s.hi != 50 {
		t.Errorf("%d points from %v to %v", len(s.points), s.lo, s.hi)
	}
	if !slices.IsSortedFunc(s.points, func(a, b ui.Point) int { return int(a.X - b.X) }) {
		t.Error("the points are not in order")
	}
	if s.points[0].X != 0 || s.points[len(s.points)-1].X != 999_999 {
		t.Error("the ends are missing")
	}
}

func TestOddData(t *testing.T) {
	nan := math.NaN()
	for name, p := range map[string]ChartProps{
		"nothing":      {},
		"empty":        {Series: []Series{{Y: nil}, {Kind: Bars}, {Kind: Candles}, {Kind: Points, X: nil}}},
		"one value":    {Series: []Series{{Y: []float64{5}, Dots: true}}},
		"one position": {Series: []Series{{X: []float64{5}, Y: []float64{5}}}},
		"only gaps":    {Series: []Series{{Y: []float64{nan, nan}}, {Kind: Area, Y: []float64{nan}}}},
		"negative":     {Stacked: true, Series: []Series{{Kind: Bars, Y: []float64{-5, 3}}, {Kind: Bars, Y: []float64{-1, nan, 7}}, {Kind: Area, Y: []float64{1, nan}}}},
		"horizontal":   {Horizontal: true, Labels: []string{"a", "a longer name"}, Series: []Series{{Kind: Bars, Y: []float64{-5, 3}}, {Kind: Bars, Y: []float64{1}}}},
		"different":    {Series: []Series{{X: []float64{1, 2, 3}, Y: []float64{1, 2}}, {X: []float64{1}, Y: []float64{1, 2, 3}, Kind: Points}}},
		"candles":      {Series: []Series{{Kind: Candles, Candles: []Candle{{1, 3, 0, 2}, {2, 2, 1, 1}}}}},
		"time":         {X: Axis{Time: true}, Zoom: true, Series: []Series{{X: []float64{0, 86400}, Y: []float64{1, 2}}}},
		"endless":      {Series: []Series{{Y: []float64{1, math.Inf(1), 2}}}},
	} {
		run(t, func(ctx ui.Context) ui.Node {
			p := p
			p.Style = fill
			return ui.Fragment(Chart(p), Pie(PieProps{Slices: []Slice{{"a", -1, ui.Color{}}, {"b", 0, ui.Color{}}}}), Heatmap(HeatmapProps{}), Gauge(GaugeProps{Value: nan}))
		}, func(w *headless.Window) {
			for x := 0.0; x < 640; x += 37 {
				w.Move(x, 100)
			}
			w.Press(ui.KeyTab, 0)
			for range 4 {
				w.Press(ui.KeyArrowRight, 0)
				w.Press(ui.KeyArrowLeft, 0)
			}
			w.SetSize(40, 40)
			w.Frame()
			for _, m := range w.Commands(backend.KindMesh) {
				for _, v := range m.Mesh.Vertices {
					if v.X != v.X || v.Y != v.Y {
						t.Fatalf("%s: a corner has no position", name)
					}
				}
			}
		})
	}
}

func TestPieHeatmapAndExport(t *testing.T) {
	part, cell := -1, [2]int{}
	run(t, func(ctx ui.Context) ui.Node {
		return ui.Fragment(
			Pie(PieProps{Slices: []Slice{{Label: "A", Value: 75}, {Label: "B", Value: 25}}, Hole: 0.5, Center: "100", OnSelect: func(i int) { part = i }}),
			Heatmap(HeatmapProps{Rows: []string{"r1", "r2"}, Columns: []string{"c1", "c2"}, Values: [][]float64{{1, 2}, {3, math.NaN()}}, Style: fill, OnSelect: func(r, c int) { cell = [2]int{r, c} }}))
	}, func(w *headless.Window) {
		if got := w.Text(); got != "100|A|75 (75 %)|B|25 (25 %)|r1|r2|c1|c2" {
			t.Errorf("pie %q", got)
		}
		w.ClickAt(100-55, 100-40) // the last quarter ends at the top
		if part != 1 || !strings.HasPrefix(w.Text(), "25 %|") {
			t.Errorf("part %d, %q", part, w.Text())
		}
		w.Press(ui.KeyArrowRight, 0)
		w.Press(ui.KeyEnter, 0)
		if part != 0 {
			t.Errorf("keyboard: part %d", part)
		}
		r := w.Find("r2")
		w.ClickAt(100, r.Y+5)
		if cell != [2]int{1, 0} || !strings.Contains(w.Text(), "r2, c1|3") {
			t.Errorf("cell %v, %q", cell, w.Text())
		}
	})
	var b strings.Builder
	WriteCSV(&b, ChartProps{Labels: []string{"x", "y"}, Series: []Series{{Name: "a", Y: []float64{1, 2.5}}, {Name: "b", Y: []float64{3}}}})
	if b.String() != ",a,b\nx,1,3\ny,2.5,\n" {
		t.Errorf("csv %q", b.String())
	}
	labels, counts := Histogram([]float64{0, 1, 1, 2, 9, 10, math.NaN()}, 2)
	if fmt.Sprint(labels, counts) != "[0.0 5.0] [4 2]" {
		t.Errorf("histogram %v %v", labels, counts)
	}
}

func TestThemes(t *testing.T) {
	for _, x := range themes.All() {
		c := headless.New(func(w *headless.Window) { w.Move(200, 100) })
		err := ui.Run(ui.WindowOptions{Backend: c, Theme: x.New(), OnError: func(err error) { t.Errorf("%s: %v", x.Name, err) }}, func(ctx ui.Context) ui.Node {
			return ui.ColumnWithProps(ui.StackProps{Grow: 1}, Chart(ChartProps{Series: []Series{{Y: []float64{1, 2}, Name: "a"}, {Kind: Candles, Candles: []Candle{{1, 3, 0, 2}}}}, Style: fill}),
				Gauge(GaugeProps{Value: 95, Danger: 90, Label: "x"}), Pie(PieProps{Slices: []Slice{{Value: 1}}}))
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func BenchmarkMillionValues(b *testing.B) {
	x, y := make([]float64, 1_000_000), make([]float64, 1_000_000)
	for i := range x {
		x[i], y[i] = float64(i), math.Sin(float64(i)/3e4)
	}
	for _, zoom := range []bool{false, true} {
		b.Run(map[bool]string{false: "pointer", true: "zoom"}[zoom], func(b *testing.B) {
			run(b, func(ctx ui.Context) ui.Node {
				return Chart(ChartProps{Series: []Series{{X: x, Y: y}}, Zoom: true, Style: fill})
			}, func(w *headless.Window) {
				dy := 20.0
				i := 0
				for b.Loop() {
					i++
					if zoom {
						w.Frame(backend.Event{Kind: backend.EventScroll, DY: dy - 40*float64(i%2)})
					}
					w.Move(200+float64(i%200), 200)
				}
			})
		})
	}
}

func TestHeatmapNumbers(t *testing.T) {
	for want, values := range map[string][][]float64{"a|b|c|1|20": {{1, 20, math.NaN()}}, "a|b|c|1.50|20.00": {{1.5, 20, math.NaN()}}} {
		run(t, func(ctx ui.Context) ui.Node {
			return Heatmap(HeatmapProps{Rows: []string{"r"}, Columns: []string{"a", "b", "c"}, Values: values, Numbers: true, Style: ui.Style{Height: ui.Px(200)}})
		}, func(w *headless.Window) {
			for _, part := range strings.Split(want, "|") {
				if !strings.Contains("|"+w.Text()+"|", "|"+part+"|") {
					t.Errorf("%q is missing: %q", part, w.Text())
				}
			}
		})
	}
}

func TestZeroIsNotNegative(t *testing.T) {
	at, _ := ticks(0, 100, 5)
	if got := fmt.Sprintf("%.0f", at[0]); got != "0" {
		t.Errorf("the first tick is %s", got)
	}
}

// Without enough room, the legend of a pie moves below it.
func TestNarrowPie(t *testing.T) {
	for width, below := range map[float64]bool{260: true, 600: false} {
		run(t, func(ctx ui.Context) ui.Node {
			return ui.ColumnWithProps(ui.StackProps{Align: ui.AlignStart}, ui.ColumnWithProps(ui.StackProps{Style: ui.Style{Width: ui.Px(width)}},
				Pie(PieProps{Slices: []Slice{{Label: "Long name", Value: 75}, {Label: "B", Value: 25}}}), ui.Text("end")))
		}, func(w *headless.Window) {
			r := w.Find("Long name")
			if (r.Y > 200) != below || r.X+r.W > width || w.Find("end").Y < r.Y {
				t.Errorf("width %v: legend at %v, end at %v", width, r, w.Find("end"))
			}
		})
	}
}

// Somebody who cannot see a chart can go through its values, and hears each of them.
func TestChartForScreenReaders(t *testing.T) {
	run(t, func(ui.Context) ui.Node {
		return Chart(ChartProps{Title: "Sales", Labels: []string{"Mon", "Tue"}, Series: []Series{{Name: "Shop", Y: []float64{3, 5}}}, Style: fill})
	}, func(w *headless.Window) {
		chart := w.Elements()[0]
		if chart.Role != "image" || chart.Name != "Sales" {
			t.Fatalf("%+v", chart)
		}
		w.Act(chart, backend.ActionFocus, "")
		var said []string
		for range 2 {
			w.Press(backend.KeyArrowRight, 0)
			for _, e := range w.Elements()[0].Inside {
				if e.Role == "note" {
					said = append(said, e.Name)
				}
			}
		}
		if s := strings.Join(said, "; "); s != "Mon, Shop, 3.000; Tue, Shop, 5.000" {
			t.Errorf("it says %q", s)
		}
	})
}
