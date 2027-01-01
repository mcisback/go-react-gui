// Package charts draws data: lines, areas, bars, points, candles, pies, heat maps and gauges.
//
//	charts.Chart(charts.ChartProps{
//		Labels: []string{"Jan", "Feb", "Mar"},
//		Series: []charts.Series{
//			{Name: "Income", Kind: charts.Bars, Y: income},
//			{Name: "Balance", Y: balance},
//		},
//	})
//
// Everything is drawn on the GPU by a single element per chart, whatever the number of values.
// Series of any length are reduced to what can be seen at the current width, without losing
// peaks.
//
// Colors come from the tokens --chart-1 to --chart-8 of the theme.
package charts

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// Kind is how a series is drawn.
type Kind uint8

// Kinds of series. A chart can mix them.
const (
	Line Kind = iota
	Area
	Bars
	Points
	Candles
)

// Candle is the course of a price during some time.
type Candle struct{ Open, High, Low, Close float64 }

// Series is a row of values.
type Series struct {
	Name string
	Kind Kind
	Y    []float64 // math.NaN() leaves a gap
	// X are the positions, in ascending order except for Points. Without them, values are
	// next to each other, with the Labels of the chart below them. For a time axis, use
	// Seconds.
	X       []float64
	Candles []Candle  // instead of Y, for Candles
	Sizes   []float64 // radius of each point, for Points
	Color   ui.Color  // by default one of the theme
	Width   float64   // of a line, or radius of points; 0 means 2 and 3.5
	// Dots marks the values of a line, if there is room for them.
	Dots bool
}

func (s *Series) len() int {
	if s.Kind == Candles {
		return len(s.Candles)
	}
	if s.X != nil && s.Kind != Bars {
		return min(len(s.X), len(s.Y))
	}
	return len(s.Y)
}

// Seconds converts a time for Series.X of a chart with a time axis.
func Seconds(t time.Time) float64 { return float64(t.UnixNano()) / 1e9 }

// Axis describes one side of a chart.
type Axis struct {
	Title    string
	Min, Max float64 // 0 and 0 mean that they follow from the data
	Format   func(float64) string
	Hidden   bool
	NoGrid   bool
	Time     bool           // values are Seconds; only for X
	Zone     *time.Location // for Time; by default the local one
}

// Reference is a line across a chart, such as a limit.
type Reference struct {
	Value float64
	Label string
	Color ui.Color // by default that of --danger
}

// ChartProps configures a Chart.
type ChartProps struct {
	ID         string
	CSSClasses []string
	Title      string
	// Labels name the values of series without X.
	Labels []string
	Series []Series
	X, Y   Axis
	// Stacked puts bars and areas on top of each other.
	Stacked bool
	// Horizontal draws bars from left to right. It is for charts that have only Bars.
	Horizontal bool
	References []Reference
	NoLegend   bool // the legend is only shown for more than one series anyway
	NoTip      bool
	// Zoom lets the user zoom with the wheel, move by dragging, and see everything again
	// with a double click.
	Zoom bool
	// OnSelect is called for a click on a value.
	OnSelect func(series, index int)
	Style    ui.Style
}

// Chart shows series of values with axes, a legend that hides and shows them, and the exact
// values at the pointer. The arrow keys go through the values, too. Its name in stylesheets is
// "chart"; its parts are title, plot, legend, entry, mark and tip.
//
// Replace slices instead of changing them in place; appending is fine. The chart takes the
// height that it is given, so set Style.Height, or let it grow.
func Chart(p ChartProps) ui.Node { return ui.ComponentWithProps(chart, p) }

// spot is a value that the user points at.
type spot struct {
	on            bool
	series, index int
}

// frame is the geometry of a chart, which only drawing knows.
type frame struct {
	x, y, w, h     float64 // the plot in the canvas
	x0, x1, y0, y1 float64 // visible values
	horizontal     bool
}

func (f *frame) px(v float64) float64 { return f.x + (v-f.x0)/(f.x1-f.x0)*f.w }
func (f *frame) py(v float64) float64 { return f.y + f.h - (v-f.y0)/(f.y1-f.y0)*f.h }

// sampleKey says for what a reduced series was computed.
type sampleKey struct {
	first     *float64
	n, x0n    int
	x0, x1, w float64
	series    int
	lastY     float64
}

type memory struct {
	frame   frame
	samples map[int]sample
	drag    struct {
		on       bool
		moved    bool
		at       float64
		from, to float64
	}
}

type sample struct {
	key    sampleKey
	points []ui.Point // values, not positions
	lo, hi float64
}

func palette(ctx ui.Context, i int) ui.Color {
	if c, ok := ui.ThemeColor(ctx, fmt.Sprintf("chart-%d", i%8+1)); ok {
		return c
	}
	return ui.Hex([]string{"#2563eb", "#ea580c", "#0d9488", "#be185d", "#ca8a04", "#6d28d9", "#4d7c0f", "#64748b"}[i%8])
}

func chart(ctx ui.Context, p ChartProps) ui.Node {
	hidden := ui.UseState(ctx, "hidden", map[string]bool{})
	at := ui.UseState(ctx, "at", spot{})
	view := ui.UseState(ctx, "view", [2]float64{}) // of the x axis; equal ends mean everything
	m := ui.UseRef(ctx, "memory", &memory{samples: map[int]sample{}}).Current

	colors := make([]ui.Color, len(p.Series))
	for i, s := range p.Series {
		if colors[i] = s.Color; !colors[i].IsSet() {
			colors[i] = palette(ctx, i)
		}
	}
	id := func(i int) string { return fmt.Sprint(i, p.Series[i].Name) }
	shown := func(i int) bool { return !hidden.Get()[id(i)] }
	d := &data{p: &p, shown: shown, colors: colors, memory: m, view: view.Get(), at: at.Get()}
	d.prepare()

	find := func(e *ui.PointerEvent) spot { return d.find(e.X, e.Y) }
	set := func(s spot) {
		if s != at.Get() {
			at.Set(s)
		}
	}
	plot := ui.Canvas(ui.BoxProps{
		Part: "plot", Style: ui.Style{Grow: 1},
		OnPointerMove: func(e *ui.PointerEvent) {
			if g := &m.drag; g.on {
				f := &m.frame
				if delta := e.X - g.at; f.w > 0 && (g.moved || math.Abs(delta) > 4) {
					g.moved = true
					view.Set(d.limit(g.from-delta/f.w*(g.to-g.from), g.to-delta/f.w*(g.to-g.from)))
				}
				return
			}
			set(find(e))
		},
		OnPointerLeave: func(*ui.PointerEvent) { set(spot{}) },
		OnPointerDown: func(e *ui.PointerEvent) {
			if e.Button != ui.ButtonPrimary {
				return
			}
			if p.Zoom && e.Clicks == 2 {
				view.Set([2]float64{})
			}
			if f := &m.frame; p.Zoom && !f.horizontal {
				m.drag.on, m.drag.moved, m.drag.at, m.drag.from, m.drag.to = true, false, e.X, f.x0, f.x1
			}
		},
		OnPointerUp: func(e *ui.PointerEvent) { m.drag.on = false },
		OnClick: func(e *ui.PointerEvent) {
			if s := find(e); s.on && p.OnSelect != nil && !m.drag.moved {
				trace.Called("OnSelect", p.OnSelect)(s.series, s.index)
			}
			m.drag.moved = false
		},
		OnScroll: func(e *ui.ScrollEvent) {
			f := &m.frame
			if !p.Zoom || f.w <= 0 || f.horizontal || e.DY == 0 {
				return
			}
			e.StopPropagation()
			k := math.Pow(1.002, e.DY)
			center := f.x0 + (e.X-f.x)/f.w*(f.x1-f.x0)
			view.Set(d.limit(center-(center-f.x0)*k, center+(f.x1-center)*k))
		},
	}, d.draw)

	var tip ui.Node
	if at.Get().on && !p.NoTip {
		tip = d.tip()
	}
	var legend ui.Node
	if len(p.Series) > 1 && !p.NoLegend {
		var entries []ui.Node
		for i, s := range p.Series {
			entries = append(entries, entry(s.Name, colors[i], shown(i), func() {
				next := map[string]bool{}
				for k, v := range hidden.Get() {
					next[k] = v
				}
				next[id(i)] = shown(i)
				hidden.Set(next)
				at.Set(spot{})
			}))
		}
		legend = ui.BoxWithProps(ui.BoxProps{Part: "legend"}, entries...)
	}
	var title ui.Node
	if p.Title != "" {
		title = ui.TextWithProps(ui.TextProps{Part: "title"}, p.Title)
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "chart", Label: p.Title, ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Style: p.Style, Focusable: true,
		OnBlur: func() { set(spot{}) },
		OnKeyDown: func(e *ui.KeyEvent) {
			switch e.Key {
			case ui.KeyArrowLeft, ui.KeyArrowUp:
				set(d.next(at.Get(), -1))
			case ui.KeyArrowRight, ui.KeyArrowDown:
				set(d.next(at.Get(), 1))
			case ui.KeyEnter, ui.KeySpace:
				if s := at.Get(); s.on && p.OnSelect != nil {
					trace.Called("OnSelect", p.OnSelect)(s.series, s.index)
				}
			case ui.KeyEscape:
				if !at.Get().on {
					return
				}
				set(spot{})
			default:
				return
			}
			e.StopPropagation()
		},
	}, title, ui.ColumnWithProps(ui.StackProps{Style: ui.Style{Grow: 1, Shrink: 1, Basis: ui.Px(0)}}, plot, tip), legend)
}

func entry(name string, c ui.Color, on bool, toggle func()) ui.Node {
	var st ui.StyleState
	if on {
		st = ui.StateChecked
	}
	return ui.BoxWithProps(ui.BoxProps{Part: "entry", State: st, OnClick: func(e *ui.PointerEvent) { e.StopPropagation(); toggle() }},
		ui.BoxWithProps(ui.BoxProps{Part: "mark", Style: ui.Style{Background: c}}), ui.Text(name))
}

// data is a chart during one evaluation.
type data struct {
	p      *ChartProps
	shown  func(int) bool
	colors []ui.Color
	memory *memory
	view   [2]float64
	at     spot

	count       int  // of labeled values
	categories  bool // values are next to each other
	fullX       [2]float64
	bars, stack int // how many bars are beside each other
}

func (d *data) prepare() {
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := range d.p.Series {
		s := &d.p.Series[i]
		if s.X == nil || s.Kind == Bars || s.Kind == Candles {
			d.categories = true
			d.count = max(d.count, s.len())
		} else if n := min(len(s.X), len(s.Y)); n > 0 && d.shown(i) {
			if s.Kind == Points {
				lo, hi = min(lo, slices.Min(s.X[:n])), max(hi, slices.Max(s.X[:n]))
			} else {
				lo, hi = min(lo, s.X[0]), max(hi, s.X[n-1])
			}
		}
		if s.Kind == Bars && d.shown(i) {
			d.bars++
		}
	}
	d.count = max(d.count, len(d.p.Labels))
	switch {
	case d.categories:
		d.fullX = [2]float64{-0.5, max(0.5, float64(d.count)-0.5)}
	case !(hi >= lo):
		d.fullX = [2]float64{0, 1}
	case hi == lo:
		d.fullX = [2]float64{lo - 1, hi + 1}
	default:
		d.fullX = [2]float64{lo, hi}
		if slices.ContainsFunc(d.p.Series, func(s Series) bool { return s.Kind == Points }) {
			// Room for the circles at the edge.
			pad := (hi - lo) * 0.03
			d.fullX = [2]float64{lo - pad, hi + pad}
		}
	}
	if a := d.p.X; a.Min != a.Max {
		d.fullX = [2]float64{a.Min, a.Max}
	}
	if d.p.Stacked {
		d.bars = min(d.bars, 1)
	}
}

// limit keeps a view inside of the data.
func (d *data) limit(from, to float64) [2]float64 {
	full := d.fullX[1] - d.fullX[0]
	width := to - from
	least := full / 1e6
	if d.categories {
		least = min(full, 3)
	}
	if width >= full {
		return [2]float64{}
	}
	if width < least {
		center := (from + to) / 2
		from, width = center-least/2, least
	}
	from = max(d.fullX[0], min(from, d.fullX[1]-width))
	return [2]float64{from, from + width}
}

func (s *Series) x(i int) float64 {
	if s.X == nil || s.Kind == Bars || s.Kind == Candles {
		return float64(i)
	}
	return s.X[i]
}

// span returns the indices of the values between two positions, and one more at each side so
// that lines continue beyond the edge.
func (s *Series) span(x0, x1 float64) (from, to int) {
	n := s.len()
	if s.X == nil || s.Kind == Bars || s.Kind == Candles {
		return max(0, min(n, int(math.Floor(x0)))), max(0, min(n, int(math.Ceil(x1))+1))
	}
	n = min(n, len(s.X))
	if s.Kind == Points {
		return 0, n
	}
	from, _ = slices.BinarySearch(s.X[:n], x0)
	to, _ = slices.BinarySearch(s.X[:n], x1)
	return max(0, from-1), min(n, to+1)
}

// reduce returns the visible part of a line. If there are more values than pixels, each column
// of pixels keeps its first, lowest, highest and last value.
func (d *data) reduce(i int, x0, x1, width float64) sample {
	s := &d.p.Series[i]
	from, to := s.span(x0, x1)
	if to <= from {
		return sample{lo: math.Inf(1), hi: math.Inf(-1)}
	}
	key := sampleKey{&s.Y[0], s.len(), from, x0, x1, width, i, s.Y[s.len()-1]}
	if have := d.memory.samples[i]; have.key == key && have.points != nil {
		return have
	}
	out := sample{key: key, lo: math.Inf(1), hi: math.Inf(-1)}
	columns := max(1, width)
	add := func(j int) { out.points = append(out.points, ui.Point{X: s.x(j), Y: s.Y[j]}) }
	if float64(to-from) <= 4*columns {
		for j := from; j < to; j++ {
			add(j)
			if v := s.Y[j]; v == v {
				out.lo, out.hi = min(out.lo, v), max(out.hi, v)
			}
		}
	} else {
		for j := from; j < to; {
			column := math.Floor((s.x(j) - x0) / (x1 - x0) * columns)
			first, low, high := j, j, j
			for ; j < to && math.Floor((s.x(j)-x0)/(x1-x0)*columns) == column; j++ {
				if v := s.Y[j]; v < s.Y[low] || s.Y[low] != s.Y[low] {
					low = j
				} else if v > s.Y[high] || s.Y[high] != s.Y[high] {
					high = j
				}
			}
			picked := []int{first, low, high, j - 1}
			slices.Sort(picked)
			for _, k := range slices.Compact(picked) {
				add(k)
			}
			if v := s.Y[low]; v == v {
				out.lo = min(out.lo, v)
			}
			if v := s.Y[high]; v == v {
				out.hi = max(out.hi, v)
			}
		}
	}
	d.memory.samples[i] = out
	return out
}

// find returns the value next to a position in the canvas.
func (d *data) find(x, y float64) spot {
	f := &d.memory.frame
	if f.w <= 0 || x < f.x-4 || x > f.x+f.w+4 || y < f.y-4 || y > f.y+f.h+4 {
		return spot{}
	}
	if d.categories {
		i := int(math.Round(f.x0 + (x-f.x)/f.w*(f.x1-f.x0)))
		if f.horizontal {
			i = int((y - f.y) / f.h * float64(d.count))
		}
		i = max(0, min(i, d.count-1))
		// Among the series, the one whose value is closest.
		best, series := math.Inf(1), -1
		for j := range d.p.Series {
			s := &d.p.Series[j]
			if !d.shown(j) || i >= s.len() {
				continue
			}
			distance := 0.0
			if s.Kind != Candles && !f.horizontal {
				distance = math.Abs(f.py(s.Y[i]) - y)
			}
			if distance < best || series < 0 {
				best, series = distance, j
			}
		}
		return spot{series >= 0 && d.count > 0, max(0, series), i}
	}
	best, out := math.Inf(1), spot{}
	at := f.x0 + (x-f.x)/f.w*(f.x1-f.x0)
	for j := range d.p.Series {
		s := &d.p.Series[j]
		n := min(s.len(), len(s.X))
		if !d.shown(j) || n == 0 {
			continue
		}
		if s.Kind == Points {
			for i := range n {
				if dist := math.Hypot(f.px(s.X[i])-x, f.py(s.Y[i])-y); dist < best && dist < 24 {
					best, out = dist, spot{true, j, i}
				}
			}
			continue
		}
		i := nearest(s.X[:n], at)
		if dist := math.Abs(f.px(s.X[i])-x) + math.Abs(f.py(s.Y[i])-y)/1000; dist < best {
			best, out = dist, spot{true, j, i}
		}
	}
	return out
}

func nearest(xs []float64, x float64) int {
	i, _ := slices.BinarySearch(xs, x)
	if i == len(xs) || i > 0 && x-xs[i-1] < xs[i]-x {
		return i - 1
	}
	return i
}

// next returns the following value, for the arrow keys.
func (d *data) next(s spot, dir int) spot {
	f := &d.memory.frame
	if !s.on {
		for j := range d.p.Series {
			if d.shown(j) && d.p.Series[j].len() > 0 {
				from, to := d.p.Series[j].span(f.x0, f.x1)
				if from++; from == 1 {
					from = 0
				}
				if dir < 0 {
					return spot{true, j, max(0, to-1)}
				}
				return spot{true, j, min(from, d.p.Series[j].len()-1)}
			}
		}
		return s
	}
	n := d.p.Series[s.series].len()
	if d.categories {
		n = d.count
	}
	s.index = max(0, min(n-1, s.index+dir))
	return s
}

func (d *data) formatY(v float64) string {
	if d.p.Y.Format != nil {
		return d.p.Y.Format(v)
	}
	_, step := ticks(d.memory.frame.y0, d.memory.frame.y1, 5)
	return FormatNumber(v, step/100)
}

func (d *data) formatX(v float64, i int) string {
	switch {
	case d.categories && i < len(d.p.Labels):
		return d.p.Labels[i]
	case d.p.X.Format != nil:
		return d.p.X.Format(v)
	case d.p.X.Time:
		return time.Unix(0, int64(v*1e9)).In(zone(d.p.X)).Format("2 Jan 2006 15:04")
	case d.categories:
		return strconv.Itoa(i + 1)
	}
	_, step := ticks(d.memory.frame.x0, d.memory.frame.x1, 5)
	return FormatNumber(v, step/100)
}

func zone(a Axis) *time.Location {
	if a.Zone != nil {
		return a.Zone
	}
	return time.Local
}

// tip is the box with the exact values.
func (d *data) tip() ui.Node {
	f := &d.memory.frame
	at := d.at
	if at.series >= len(d.p.Series) {
		return nil
	}
	s := &d.p.Series[at.series]
	if at.index >= s.len() && !d.categories {
		return nil
	}
	x := 0.0
	if at.index < s.len() {
		x = s.x(at.index)
	} else {
		x = float64(at.index)
	}
	rows := []ui.Node{ui.TextWithProps(ui.TextProps{CSSClasses: []string{"strong"}}, d.formatX(x, at.index))}
	add := func(j int, value string) {
		name := d.p.Series[j].Name
		rows = append(rows, ui.BoxWithProps(ui.BoxProps{Part: "tiprow"},
			ui.BoxWithProps(ui.BoxProps{Part: "mark", Style: ui.Style{Background: d.colors[j]}}), ui.Text(name), ui.Spacer(),
			ui.TextWithProps(ui.TextProps{CSSClasses: []string{"strong"}}, value)))
	}
	for j := range d.p.Series {
		o := &d.p.Series[j]
		i := at.index
		if !d.shown(j) || s.Kind == Points && j != at.series || s.Kind != Points && o.Kind == Points && !d.categories {
			continue
		}
		if !d.categories && j != at.series {
			if n := min(len(o.X), o.len()); n > 0 {
				i = nearest(o.X[:n], x)
			} else {
				continue
			}
		}
		if i >= o.len() {
			continue
		}
		if o.Kind == Candles {
			c := o.Candles[i]
			for _, v := range []struct {
				name string
				v    float64
			}{{"Open", c.Open}, {"High", c.High}, {"Low", c.Low}, {"Close", c.Close}} {
				rows = append(rows, ui.BoxWithProps(ui.BoxProps{Part: "tiprow"}, ui.Text(v.name), ui.Spacer(), ui.Text(d.formatY(v.v))))
			}
			continue
		}
		if v := o.Y[i]; v == v {
			add(j, d.formatY(v))
		}
	}
	style := ui.Style{Absolute: true, Top: ui.Px(f.y + 4)}
	middle, position := f.x+f.w/2, f.px(x)
	if f.horizontal {
		position = middle + 1
	}
	if position > middle {
		style.Left = ui.Px(max(f.x+4, position-190))
		if f.horizontal {
			style.Left, style.Right = ui.Dimension{}, ui.Px(8)
		}
	} else {
		style.Left = ui.Px(position + 14)
	}
	style.MinWidth = ui.Px(110)
	if position > middle && !f.horizontal {
		style.Left, style.Right = ui.Dimension{}, ui.Px(max(4, f.x+f.w-position+14))
	}
	return ui.BoxWithProps(ui.BoxProps{Part: "tip", Style: style}, rows...)
}

// WriteCSV exports the values of a chart, with a column for each series.
func WriteCSV(w io.Writer, p ChartProps) error {
	c := csv.NewWriter(w)
	number := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
	shared := !slices.ContainsFunc(p.Series, func(s Series) bool { return s.X != nil })
	if shared {
		head, n := []string{""}, len(p.Labels)
		for i := range p.Series {
			head = append(head, p.Series[i].Name)
			n = max(n, p.Series[i].len())
		}
		c.Write(head)
		for i := range n {
			line := []string{strconv.Itoa(i + 1)}
			if i < len(p.Labels) {
				line[0] = p.Labels[i]
			}
			for j := range p.Series {
				switch s := &p.Series[j]; {
				case i >= s.len():
					line = append(line, "")
				case s.Kind == Candles:
					line = append(line, number(s.Candles[i].Close))
				default:
					line = append(line, number(s.Y[i]))
				}
			}
			c.Write(line)
		}
	} else {
		c.Write([]string{"series", "x", "y"})
		for j := range p.Series {
			s := &p.Series[j]
			for i := range s.len() {
				x := float64(i)
				if i < len(s.X) {
					x = s.X[i]
				}
				c.Write([]string{s.Name, number(x), number(s.Y[i])})
			}
		}
	}
	c.Flush()
	return c.Error()
}

// Histogram counts how many values are in each of some ranges of equal width, for a chart with
// Bars. The labels are the starts of the ranges.
func Histogram(values []float64, bins int) (labels []string, counts []float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range values {
		if v == v {
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	if bins < 1 || !(hi >= lo) {
		return nil, nil
	}
	if hi == lo {
		hi = lo + 1
	}
	width := (hi - lo) / float64(bins)
	counts = make([]float64, bins)
	for _, v := range values {
		if v == v {
			counts[min(bins-1, int((v-lo)/width))]++
		}
	}
	for i := range bins {
		labels = append(labels, FormatNumber(lo+float64(i)*width, width/10))
	}
	return labels, counts
}
