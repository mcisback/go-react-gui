package charts

import (
	"math"
	"time"

	"github.com/mcisback/go-react-gui/ui"
)

func (d *data) draw(c *ui.Painter) {
	p := d.p
	f := &d.memory.frame
	size := 11.0
	muted, grid := c.Token("muted-foreground"), c.Token("border")
	if !muted.IsSet() {
		muted = c.Color
	}
	label := ui.TextOptions{Size: size, Color: muted}

	f.horizontal = p.Horizontal && d.categories
	f.x0, f.x1 = d.fullX[0], d.fullX[1]
	if d.view[0] != d.view[1] && !f.horizontal {
		f.x0, f.x1 = d.view[0], d.view[1]
	}

	// The range of the values, of what is visible.
	lo, hi := math.Inf(1), math.Inf(-1)
	include := func(v float64) {
		if v == v && !math.IsInf(v, 0) {
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	samples := make([]sample, len(p.Series))
	from, to := 0, d.count
	if !f.horizontal {
		from, to = max(0, int(math.Floor(f.x0))), min(d.count, int(math.Ceil(f.x1))+1)
	}
	for i := range p.Series {
		s := &p.Series[i]
		if !d.shown(i) {
			continue
		}
		switch s.Kind {
		case Candles:
			for _, k := range s.Candles[min(from, len(s.Candles)):min(to, len(s.Candles))] {
				include(k.Low)
				include(k.High)
			}
		case Points:
			for j := range s.len() {
				if x := s.x(j); x >= f.x0 && x <= f.x1 {
					include(s.Y[j])
				}
			}
		case Bars:
			include(0)
			if !p.Stacked {
				for _, v := range s.Y[min(from, len(s.Y)):min(to, len(s.Y))] {
					include(v)
				}
			}
		default:
			samples[i] = d.reduce(i, f.x0, f.x1, math.Floor(c.Width))
			if s.Kind == Area {
				include(0)
			}
			if !(p.Stacked && s.Kind == Area) {
				include(samples[i].lo)
				include(samples[i].hi)
			}
		}
	}
	if p.Stacked {
		for _, kind := range []Kind{Bars, Area} {
			for j := from; j < to; j++ {
				up, down := 0.0, 0.0
				for i := range p.Series {
					if s := &p.Series[i]; s.Kind == kind && d.shown(i) && j < len(s.Y) && s.Y[j] == s.Y[j] {
						if s.Y[j] > 0 || kind == Area {
							up += s.Y[j]
						} else {
							down += s.Y[j]
						}
					}
				}
				include(up)
				include(down)
			}
		}
	}
	for _, r := range p.References {
		include(r.Value)
	}
	if !(hi >= lo) {
		lo, hi = 0, 1
	}
	wanted := max(2, int(c.Height/48))
	if f.horizontal {
		wanted = max(2, int(c.Width/90))
	}
	if p.Y.Min != p.Y.Max {
		f.y0, f.y1 = p.Y.Min, p.Y.Max
	} else {
		f.y0, f.y1 = round(lo, hi, wanted)
	}
	yTicks, step := ticks(f.y0, f.y1, wanted)
	formatTick := func(v float64) string {
		if p.Y.Format != nil {
			return p.Y.Format(v)
		}
		return FormatNumber(v, step)
	}

	// Margins follow from the labels.
	left, right, top, bottom := 2.0, 10.0, 8.0, 4.0
	if p.Y.Title != "" && !p.Y.Hidden && !f.horizontal {
		top += size + 8
	}
	textHeight := size * 1.6
	if f.horizontal {
		widest := 0.0
		if !p.X.Hidden {
			for _, l := range p.Labels {
				w, _ := c.MeasureText(l, label)
				widest = max(widest, w)
			}
			widest = min(widest, c.Width*0.4) + 8
		}
		left += widest
		if !p.Y.Hidden {
			bottom += textHeight
		}
		right += 10
	} else {
		if !p.Y.Hidden {
			widest := 0.0
			for _, v := range yTicks {
				w, _ := c.MeasureText(formatTick(v), label)
				widest = max(widest, w)
			}
			left += widest + 8
		}
		if !p.X.Hidden {
			bottom += textHeight
		}
	}
	if p.X.Title != "" && !p.X.Hidden {
		bottom += textHeight
	}
	f.x, f.y, f.w, f.h = left, top, c.Width-left-right, c.Height-top-bottom
	if f.w < 10 || f.h < 10 {
		return
	}

	if f.horizontal {
		d.drawHorizontal(c, yTicks, formatTick, label, grid)
		return
	}

	for _, v := range yTicks {
		y := math.Floor(f.py(v)) + 0.5
		if !p.Y.NoGrid {
			c.Line(f.x, y, f.x+f.w, y, 1, grid)
		}
		if !p.Y.Hidden {
			o := label
			o.Align, o.Middle = ui.AlignEnd, true
			c.Text(f.x-8, y, formatTick(v), o)
		}
	}
	if p.Y.Title != "" && !p.Y.Hidden {
		c.Text(0, 0, p.Y.Title, label)
	}
	if p.X.Title != "" && !p.X.Hidden {
		o := label
		o.Align = ui.AlignCenter
		c.Text(f.x+f.w/2, c.Height-textHeight, p.X.Title, o)
	}
	d.drawXLabels(c, label, grid)

	c.Clip(ui.Rect{X: f.x - 1, Y: f.y - 6, W: f.w + 2, H: f.h + 12}, func() {
		d.drawStackedAreas(c)
		for i := range p.Series {
			if p.Series[i].Kind == Area && !p.Stacked && d.shown(i) {
				d.drawLine(c, i, samples[i].points, true)
			}
		}
		d.drawBars(c, from, to)
		for i := range p.Series {
			s := &p.Series[i]
			if !d.shown(i) {
				continue
			}
			switch s.Kind {
			case Candles:
				d.drawCandles(c, s, from, to)
			case Line:
				d.drawLine(c, i, samples[i].points, false)
			case Points:
				for j := range s.len() {
					x := s.x(j)
					if x < f.x0 || x > f.x1 || s.Y[j] != s.Y[j] {
						continue
					}
					radius := 3.5
					if s.Width > 0 {
						radius = s.Width
					}
					if j < len(s.Sizes) {
						radius = s.Sizes[j]
					}
					c.Circle(f.px(x), f.py(s.Y[j]), radius, d.colors[i].WithAlpha(0.7))
				}
			}
		}
		for _, r := range p.References {
			color, text := r.Color, r.Color
			if !color.IsSet() {
				if color = c.Token("danger"); !color.IsSet() {
					color = c.Color
				}
				if text = c.Token("danger-text"); !text.IsSet() {
					text = color
				}
			}
			y := f.py(r.Value)
			for x := f.x; x < f.x+f.w; x += 8 {
				c.Line(x, y, min(x+4, f.x+f.w), y, 1.5, color)
			}
			if r.Label != "" {
				c.Text(f.x+f.w-4, y-size*1.5, r.Label, ui.TextOptions{Size: size, Color: text, Align: ui.AlignEnd})
			}
		}
	})
	d.drawSpot(c, muted)
}

func (d *data) drawXLabels(c *ui.Painter, label ui.TextOptions, grid ui.Color) {
	p, f := d.p, &d.memory.frame
	if p.X.Hidden {
		return
	}
	label.Align = ui.AlignCenter
	y := f.y + f.h + 6
	text := func(x float64, s string) {
		w, _ := c.MeasureText(s, label)
		// The outer ones stay inside.
		c.Text(max(w/2, min(x, c.Width-w/2)), y, s, label)
	}
	if d.categories {
		widest := 0.0
		name := func(i int) string { return d.formatX(float64(i), i) }
		first, last := max(0, int(math.Ceil(f.x0))), min(d.count-1, int(math.Floor(f.x1)))
		for i, step := first, max(1, (last-first)/50); i <= last; i += step {
			w, _ := c.MeasureText(name(i), label)
			widest = max(widest, w)
		}
		band := f.w / (f.x1 - f.x0)
		every := max(1, int(math.Ceil((widest+10)/band)))
		for i := (first + every - 1) / every * every; i <= last; i += every {
			text(f.px(float64(i)), name(i))
		}
		return
	}
	var at []float64
	format := p.X.Format
	if p.X.Time {
		var layout string
		at, layout = timeTicks(f.x0, f.x1, max(2, int(f.w/90)), zone(p.X))
		if format == nil {
			format = func(v float64) string { return time.Unix(int64(v), 0).In(zone(p.X)).Format(layout) }
		}
	} else {
		var step float64
		at, step = ticks(f.x0, f.x1, max(2, int(f.w/80)))
		if format == nil {
			format = func(v float64) string { return FormatNumber(v, step) }
		}
	}
	end := math.Inf(-1)
	for _, v := range at {
		x := f.px(v)
		if !p.X.NoGrid {
			c.Line(math.Floor(x)+0.5, f.y, math.Floor(x)+0.5, f.y+f.h, 1, grid.Fade(0.6))
		}
		s := format(v)
		if w, _ := c.MeasureText(s, label); x-w/2 > end+6 {
			text(x, s)
			end = x + w/2
		}
	}
}

func (d *data) drawLine(c *ui.Painter, i int, values []ui.Point, area bool) {
	s, f := &d.p.Series[i], &d.memory.frame
	width := s.Width
	if width == 0 {
		width = 2
	}
	color := d.colors[i]
	base := f.py(max(f.y0, min(0, f.y1)))
	var run []ui.Point
	flush := func() {
		if len(run) == 1 {
			c.Circle(run[0].X, run[0].Y, width, color)
		} else if len(run) > 1 {
			if area {
				c.Area(run, base, color.WithAlpha(0.35), color.WithAlpha(0.04))
			}
			c.Polyline(run, width, color)
		}
		run = nil
	}
	for _, v := range values {
		if v.Y != v.Y || math.IsInf(v.Y, 0) { // a gap
			flush()
			continue
		}
		run = append(run, ui.Point{X: f.px(v.X), Y: f.py(v.Y)})
	}
	dots := s.Dots && float64(len(values))*12 < f.w
	points := run
	flush()
	if dots {
		for _, q := range points {
			c.Circle(q.X, q.Y, width+1.5, color)
		}
	}
}

func (d *data) drawStackedAreas(c *ui.Painter) {
	p, f := d.p, &d.memory.frame
	if !p.Stacked {
		return
	}
	sum := make([]float64, d.count)
	for i := range p.Series {
		s := &p.Series[i]
		if s.Kind != Area || !d.shown(i) {
			continue
		}
		var path ui.Path
		var line []ui.Point
		for j := range min(len(s.Y), len(sum)) {
			v := s.Y[j]
			if v != v {
				v = 0
			}
			x := f.px(float64(j))
			line = append(line, ui.Point{X: x, Y: f.py(sum[j] + v)})
			if j == 0 {
				path.MoveTo(x, f.py(sum[j]+v))
			} else {
				path.LineTo(x, f.py(sum[j]+v))
			}
		}
		for j := len(line) - 1; j >= 0; j-- {
			path.LineTo(line[j].X, f.py(sum[j]))
			if v := s.Y[j]; v == v {
				sum[j] += v
			}
		}
		if len(line) > 1 {
			path.Close()
			c.Fill(&path, d.colors[i].WithAlpha(0.45))
			c.Polyline(line, 1.5, d.colors[i])
		}
	}
}

// bar returns the place of a bar in its band, from 0 to 1.
func (d *data) bar(position int) (at, width float64) {
	const share = 0.76
	n := float64(max(1, d.bars))
	return -share/2 + share/n*float64(position), share / n * 0.94
}

func (d *data) drawBars(c *ui.Painter, from, to int) {
	p, f := d.p, &d.memory.frame
	up, down := make([]float64, max(0, to-from)), make([]float64, max(0, to-from))
	position := 0
	for i := range p.Series {
		s := &p.Series[i]
		if s.Kind != Bars || !d.shown(i) {
			continue
		}
		at, width := d.bar(position)
		if !p.Stacked {
			position++
		}
		for j := from; j < min(to, len(s.Y)); j++ {
			v := s.Y[j]
			if v != v || v == 0 {
				continue
			}
			a, b := 0.0, v
			if p.Stacked {
				sum := &up[j-from]
				if v < 0 {
					sum = &down[j-from]
				}
				a, b = *sum, *sum+v
				*sum = b
			}
			x := f.px(float64(j) + at)
			y0, y1 := f.py(max(a, b)), f.py(min(a, b))
			w := max(1, width/(f.x1-f.x0)*f.w)
			radius := min(3, w/4)
			if p.Stacked {
				radius = 0
			}
			color := d.colors[i]
			if d.at.on && d.at.index != j {
				color = color.WithAlpha(0.6)
			}
			c.Rect(ui.Rect{X: x, Y: y0, W: w, H: max(1, y1-y0)}, radius, color)
		}
	}
}

func (d *data) drawCandles(c *ui.Painter, s *Series, from, to int) {
	f := &d.memory.frame
	rise, fall := c.Token("success"), c.Token("danger")
	if !rise.IsSet() {
		rise = c.Color
	}
	if !fall.IsSet() {
		fall = c.Color
	}
	w := max(1, 0.7/(f.x1-f.x0)*f.w)
	for j := from; j < min(to, len(s.Candles)); j++ {
		k := s.Candles[j]
		color := rise
		if k.Close < k.Open {
			color = fall
		}
		x := f.px(float64(j))
		c.Rect(ui.Rect{X: math.Floor(x), Y: f.py(k.High), W: 1, H: f.py(k.Low) - f.py(k.High)}, 0, color)
		y0, y1 := f.py(max(k.Open, k.Close)), f.py(min(k.Open, k.Close))
		c.Rect(ui.Rect{X: x - w/2, Y: y0, W: w, H: max(1, y1-y0)}, 0, color)
	}
}

func (d *data) drawHorizontal(c *ui.Painter, yTicks []float64, format func(float64) string, label ui.TextOptions, grid ui.Color) {
	p, f := d.p, &d.memory.frame
	px := func(v float64) float64 { return f.x + (v-f.y0)/(f.y1-f.y0)*f.w }
	for _, v := range yTicks {
		x := math.Floor(px(v)) + 0.5
		if !p.Y.NoGrid {
			c.Line(x, f.y, x, f.y+f.h, 1, grid)
		}
		if !p.Y.Hidden {
			o := label
			o.Align = ui.AlignCenter
			c.Text(x, f.y+f.h+6, format(v), o)
		}
	}
	band := f.h / float64(max(1, d.count))
	for i := range d.count {
		y := f.y + (float64(i)+0.5)*band
		if !p.X.Hidden && i < len(p.Labels) {
			o := label
			o.Align, o.Middle = ui.AlignEnd, true
			c.Clip(ui.Rect{W: f.x, H: c.Height}, func() { c.Text(f.x-8, y, p.Labels[i], o) })
		}
		up, down, position := 0.0, 0.0, 0
		for j := range p.Series {
			s := &p.Series[j]
			if !d.shown(j) || i >= len(s.Y) || s.Kind != Bars {
				continue
			}
			at, width := d.bar(position)
			if !p.Stacked {
				position++
			}
			v := s.Y[i]
			if v != v {
				continue
			}
			a, b := 0.0, v
			if p.Stacked {
				sum := &up
				if v < 0 {
					sum = &down
				}
				a, b = *sum, *sum+v
				*sum = b
			}
			color := d.colors[j]
			if d.at.on && d.at.index != i {
				color = color.WithAlpha(0.6)
			}
			radius := 3.0
			if p.Stacked {
				radius = 0
			}
			c.Rect(ui.Rect{X: px(min(a, b)), Y: y + at*band, W: max(1, px(max(a, b))-px(min(a, b))), H: max(1, width*band)}, radius, color)
		}
	}
}

// drawSpot marks the value that the user points at.
func (d *data) drawSpot(c *ui.Painter, line ui.Color) {
	f, at := &d.memory.frame, d.at
	if !at.on || at.series >= len(d.p.Series) {
		return
	}
	s := &d.p.Series[at.series]
	if at.index >= s.len() {
		return
	}
	x := s.x(at.index)
	if x < f.x0 || x > f.x1 {
		return
	}
	if s.Kind != Points {
		cx := math.Floor(f.px(x)) + 0.5
		c.Line(cx, f.y, cx, f.y+f.h, 1, line.Fade(0.6))
	}
	background := c.Token("background")
	for i := range d.p.Series {
		o := &d.p.Series[i]
		if !d.shown(i) || o.Kind == Bars || o.Kind == Candles || o.Kind == Points && i != at.series || o.Kind == Area && d.p.Stacked {
			continue
		}
		j := at.index
		if !d.categories && i != at.series {
			n := o.len()
			if n == 0 || s.Kind == Points {
				continue
			}
			j = nearest(o.X[:n], x)
		}
		if j < o.len() && o.Y[j] == o.Y[j] {
			c.Circle(f.px(o.x(j)), f.py(o.Y[j]), 5.5, background)
			c.Circle(f.px(o.x(j)), f.py(o.Y[j]), 4, d.colors[i])
		}
	}
}
