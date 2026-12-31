package charts

import (
	"fmt"
	"math"
	"slices"

	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// Slice is a part of a Pie.
type Slice struct {
	Label string
	Value float64  // negative ones count as 0
	Color ui.Color // by default one of the theme
}

// PieProps configures a Pie.
type PieProps struct {
	ID         string
	CSSClasses []string
	Slices     []Slice
	// Hole is the share of the radius that is left out, from 0 to 0.95. About 0.6 makes a ring.
	Hole float64
	// Center is shown in the hole.
	Center   string
	Format   func(float64) string // of the values
	NoLegend bool
	OnSelect func(index int)
	Style    ui.Style
}

// Pie shows how something is divided. Few parts are easier to read than many; compare exact
// values with bars. The arrow keys go through the parts. Its name in stylesheets is "pie"; its
// parts are plot, legend, entry and mark.
func Pie(p PieProps) ui.Node { return ui.ComponentWithProps(pie, p) }

func pie(ctx ui.Context, p PieProps) ui.Node {
	at := ui.UseState(ctx, "at", -1)
	size := ui.UseRef(ctx, "size", [2]float64{})
	total := 0.0
	for _, s := range p.Slices {
		total += max(0, s.Value)
	}
	colors := make([]ui.Color, len(p.Slices))
	for i, s := range p.Slices {
		if colors[i] = s.Color; !colors[i].IsSet() {
			colors[i] = palette(ctx, i)
		}
	}
	share := func(i int) float64 {
		if total == 0 {
			return 0
		}
		return max(0, p.Slices[i].Value) / total
	}
	hole := max(0, min(0.95, p.Hole))
	find := func(x, y float64) int {
		w, h := size.Current[0], size.Current[1]
		r := min(w, h)/2 - 4
		dx, dy := x-w/2, y-h/2
		if d := math.Hypot(dx, dy); d > r || d < r*hole {
			return -1
		}
		angle := math.Mod(math.Atan2(dy, dx)/(2*math.Pi)+1.25, 1)
		for i := range p.Slices {
			if angle -= share(i); angle < 0 {
				return i
			}
		}
		return -1
	}
	set := func(i int) {
		if i != at.Get() {
			at.Set(i)
		}
	}
	center := p.Center
	if i := at.Get(); i >= 0 && i < len(p.Slices) && hole > 0.3 {
		center = fmt.Sprintf("%.0f %%", share(i)*100)
	}
	plot := ui.Canvas(ui.BoxProps{
		Part: "plot", OnPointerMove: func(e *ui.PointerEvent) { set(find(e.X, e.Y)) }, OnPointerLeave: func(*ui.PointerEvent) { set(-1) },
		OnClick: func(e *ui.PointerEvent) {
			if i := find(e.X, e.Y); i >= 0 && p.OnSelect != nil {
				trace.Called("OnSelect", p.OnSelect)(i)
			}
		},
	}, func(c *ui.Painter) {
		size.Current = [2]float64{c.Width, c.Height}
		cx, cy, r := c.Width/2, c.Height/2, min(c.Width, c.Height)/2-4
		angle := -90.0
		for i := range p.Slices {
			sweep := share(i) * 360
			if sweep <= 0 {
				continue
			}
			outer := r
			if i == at.Get() {
				outer += 3
			}
			gap := 0.0
			if sweep < 359 {
				gap = min(sweep/4, 60/r) // a thin line between the parts
			}
			var path ui.Path
			a, b := angle+gap/2, angle+sweep-gap/2
			sin, cos := math.Sincos(a * math.Pi / 180)
			path.MoveTo(cx+cos*outer, cy+sin*outer)
			path.Arc(cx, cy, outer, a, b)
			if hole > 0 {
				path.Arc(cx, cy, r*hole, b, a)
			} else if sweep < 359 {
				path.LineTo(cx, cy)
			}
			path.Close()
			c.Fill(&path, colors[i])
			angle += sweep
		}
		if center != "" {
			c.Text(cx, cy, center, ui.TextOptions{Align: ui.AlignCenter, Middle: true})
		}
	})
	format := p.Format
	if format == nil {
		step := 1.0
		for _, s := range p.Slices {
			if s.Value != math.Trunc(s.Value) {
				step = max(total/1000, 1e-9)
			}
		}
		format = func(v float64) string { return FormatNumber(v, step) }
	}
	var legend ui.Node
	if !p.NoLegend {
		var rows []ui.Node
		for i, s := range p.Slices {
			rows = append(rows, ui.BoxWithProps(ui.BoxProps{
				Part: "entry", State: ui.StateChecked, OnPointerEnter: func(*ui.PointerEvent) { set(i) }, OnPointerLeave: func(*ui.PointerEvent) { set(-1) },
				OnClick: func(*ui.PointerEvent) {
					if p.OnSelect != nil {
						trace.Called("OnSelect", p.OnSelect)(i)
					}
				},
			}, ui.BoxWithProps(ui.BoxProps{Part: "mark", Style: ui.Style{Background: colors[i]}}), ui.Text(s.Label),
				ui.TextWithProps(ui.TextProps{CSSClasses: []string{"muted"}}, fmt.Sprintf("%s (%.0f %%)", format(s.Value), share(i)*100))))
		}
		legend = ui.BoxWithProps(ui.BoxProps{Part: "legend"}, rows...)
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "pie", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Focusable: true, Style: p.Style, OnBlur: func() { set(-1) },
		OnKeyDown: func(e *ui.KeyEvent) {
			n := len(p.Slices)
			switch {
			case n == 0:
				return
			case e.Key == ui.KeyArrowRight || e.Key == ui.KeyArrowDown:
				set((at.Get() + 1) % n)
			case e.Key == ui.KeyArrowLeft || e.Key == ui.KeyArrowUp:
				set((max(at.Get(), 0) + n - 1) % n)
			case e.Key == ui.KeyEnter && at.Get() >= 0 && p.OnSelect != nil:
				trace.Called("OnSelect", p.OnSelect)(at.Get())
			default:
				return
			}
			e.StopPropagation()
		},
	}, plot, legend)
}

// HeatmapProps configures a Heatmap.
type HeatmapProps struct {
	ID            string
	CSSClasses    []string
	Rows, Columns []string
	Values        [][]float64 // by row and column; math.NaN() leaves a gap
	Min, Max      float64     // 0 and 0 mean that they follow from the values
	Color         ui.Color    // of the highest value; by default the first of the theme
	Format        func(float64) string
	Numbers       bool // writes the values into the cells, if they fit
	OnSelect      func(row, column int)
	Style         ui.Style
}

// Heatmap shows a table of values as colors. Its name in stylesheets is "heatmap"; its parts are
// plot and tip.
func Heatmap(p HeatmapProps) ui.Node { return ui.ComponentWithProps(heatmap, p) }

func heatmap(ctx ui.Context, p HeatmapProps) ui.Node {
	at := ui.UseState(ctx, "at", [2]int{-1, -1})
	plot := ui.UseRef(ctx, "plot", ui.Rect{})
	color := p.Color
	if !color.IsSet() {
		color = palette(ctx, 0)
	}
	lo, hi := p.Min, p.Max
	if lo == hi {
		lo, hi = math.Inf(1), math.Inf(-1)
		for _, row := range p.Values {
			for _, v := range row {
				if v == v {
					lo, hi = min(lo, v), max(hi, v)
				}
			}
		}
		if !(hi > lo) {
			hi = lo + 1
		}
	}
	format := p.Format
	if format == nil {
		step := 1.0 // for whole numbers
		for _, row := range p.Values {
			if slices.ContainsFunc(row, func(v float64) bool { return v == v && v != math.Trunc(v) }) {
				step = (hi - lo) / 1000
			}
		}
		format = func(v float64) string { return FormatNumber(v, step) }
	}
	find := func(x, y float64) [2]int {
		r := plot.Current
		if !r.Contains(x, y) || len(p.Rows) == 0 || len(p.Columns) == 0 {
			return [2]int{-1, -1}
		}
		return [2]int{int((y - r.Y) / r.H * float64(len(p.Rows))), int((x - r.X) / r.W * float64(len(p.Columns)))}
	}
	value := func(a [2]int) (float64, bool) {
		if a[0] < 0 || a[0] >= len(p.Values) || a[1] < 0 || a[1] >= len(p.Values[a[0]]) {
			return 0, false
		}
		v := p.Values[a[0]][a[1]]
		return v, v == v
	}
	set := func(a [2]int) {
		if a != at.Get() {
			at.Set(a)
		}
	}
	canvas := ui.Canvas(ui.BoxProps{
		Part: "plot", OnPointerMove: func(e *ui.PointerEvent) { set(find(e.X, e.Y)) }, OnPointerLeave: func(*ui.PointerEvent) { set([2]int{-1, -1}) },
		OnClick: func(e *ui.PointerEvent) {
			if a := find(e.X, e.Y); a[0] >= 0 && p.OnSelect != nil {
				trace.Called("OnSelect", p.OnSelect)(a[0], a[1])
			}
		},
	}, func(c *ui.Painter) {
		muted := c.Token("muted-foreground")
		label := ui.TextOptions{Size: 11, Color: muted}
		left := 0.0
		for _, s := range p.Rows {
			w, _ := c.MeasureText(s, label)
			left = max(left, w+8)
		}
		r := ui.Rect{X: left, W: c.Width - left, H: c.Height - 20}
		plot.Current = r
		if r.W < 10 || r.H < 10 || len(p.Rows) == 0 || len(p.Columns) == 0 {
			return
		}
		w, h := r.W/float64(len(p.Columns)), r.H/float64(len(p.Rows))
		gap := min(2, w/8)
		for i, name := range p.Rows {
			o := label
			o.Align, o.Middle = ui.AlignEnd, true
			if h > 10 {
				c.Text(left-8, (float64(i)+0.5)*h, name, o)
			}
			for j := range p.Columns {
				v, ok := value([2]int{i, j})
				if !ok {
					continue
				}
				share := max(0, min(1, (v-lo)/(hi-lo)))
				cell := ui.Rect{X: r.X + float64(j)*w, Y: float64(i) * h, W: w - gap, H: h - gap}
				c.Rect(cell, min(3, w/5), color.WithAlpha(0.08+0.92*share))
				if at.Get() == [2]int{i, j} {
					c.Border(cell, min(3, w/5), 2, c.Color)
				}
				if s := format(v); p.Numbers && h > 14 {
					o := ui.TextOptions{Size: 11, Align: ui.AlignCenter, Middle: true}
					if share > 0.55 {
						if o.Color = c.Token("background"); !o.Color.IsSet() {
							o.Color = ui.RGB(255, 255, 255)
						}
					}
					if tw, _ := c.MeasureText(s, o); tw < w-4 {
						c.Text(cell.X+cell.W/2, cell.Y+cell.H/2, s, o)
					}
				}
			}
		}
		end := math.Inf(-1)
		for j, name := range p.Columns {
			o := label
			o.Align = ui.AlignCenter
			x := r.X + (float64(j)+0.5)*w
			if tw, _ := c.MeasureText(name, o); x-tw/2 > end+4 && x+tw/2 <= c.Width+4 {
				c.Text(x, r.H+4, name, o)
				end = x + tw/2
			}
		}
	})
	var tip ui.Node
	if a := at.Get(); a[0] >= 0 {
		if v, ok := value(a); ok && a[1] < len(p.Columns) && a[0] < len(p.Rows) {
			style := ui.Style{Absolute: true, Top: ui.Px(6), Right: ui.Px(6)}
			if a[1] > len(p.Columns)/2 {
				style.Right, style.Left = ui.Dimension{}, ui.Px(plot.Current.X+6)
			}
			tip = ui.BoxWithProps(ui.BoxProps{Part: "tip", Style: style},
				ui.TextWithProps(ui.TextProps{CSSClasses: []string{"muted"}}, p.Rows[a[0]]+", "+p.Columns[a[1]]), ui.TextWithProps(ui.TextProps{CSSClasses: []string{"strong"}}, format(v)))
		}
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "heatmap", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Focusable: true, Style: p.Style,
		OnKeyDown: func(e *ui.KeyEvent) {
			a := at.Get()
			switch e.Key {
			case ui.KeyArrowRight:
				a[1]++
			case ui.KeyArrowLeft:
				a[1]--
			case ui.KeyArrowDown:
				a[0]++
			case ui.KeyArrowUp:
				a[0]--
			case ui.KeyEnter:
				if a[0] >= 0 && p.OnSelect != nil {
					trace.Called("OnSelect", p.OnSelect)(a[0], a[1])
				}
			default:
				return
			}
			e.StopPropagation()
			set([2]int{max(0, min(a[0], len(p.Rows)-1)), max(0, min(a[1], len(p.Columns)-1))})
		}}, canvas, tip)
}

// GaugeProps configures a Gauge.
type GaugeProps struct {
	Value, Min, Max float64 // Min and Max 0 mean 0 to 100
	Label           string
	Format          func(float64) string
	// Limits change the color from there on, for example 70 and 90.
	Warning, Danger float64
	Size            float64 // width; 0 means 180
}

// Gauge shows a value on a half circle. Its name in stylesheets is "gauge".
func Gauge(p GaugeProps) ui.Node { return ui.ComponentWithProps(gauge, p) }

func gauge(ctx ui.Context, p GaugeProps) ui.Node {
	if p.Min == p.Max {
		p.Min, p.Max = 0, 100
	}
	if p.Size == 0 {
		p.Size = 180
	}
	if p.Format == nil {
		p.Format = func(v float64) string { return FormatNumber(v, (p.Max-p.Min)/100) }
	}
	color := palette(ctx, 0)
	for _, l := range []struct {
		at   float64
		name string
	}{{p.Warning, "warning"}, {p.Danger, "danger"}} {
		if l.at != 0 && p.Value >= l.at {
			if c, ok := ui.ThemeColor(ctx, l.name); ok {
				color = c
			}
		}
	}
	return ui.Canvas(ui.BoxProps{Name: "gauge", Style: ui.Style{Width: ui.Px(p.Size), Height: ui.Px(p.Size * 0.62)}}, func(c *ui.Painter) {
		w := p.Size / 11
		cx, r := c.Width/2, c.Width/2-w/2-1
		cy := r + w/2 + 1
		var track, arc ui.Path
		track.Arc(cx, cy, r, 180, 360)
		c.Stroke(&track, w, c.Color.Fade(0.12))
		if share := max(0, min(1, (p.Value-p.Min)/(p.Max-p.Min))); share > 0 {
			arc.Arc(cx, cy, r, 180, 180+180*share)
			c.Stroke(&arc, w, color)
		}
		c.Text(cx, cy-p.Size*0.12, p.Format(p.Value), ui.TextOptions{Size: p.Size / 7, Weight: 700, Align: ui.AlignCenter, Middle: true})
		if p.Label != "" {
			c.Text(cx, cy+p.Size*0.01, p.Label, ui.TextOptions{Size: 12, Align: ui.AlignCenter, Color: c.Token("muted-foreground")})
		}
	})
}
