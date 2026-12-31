# Charts

```go
import "github.com/mcisback/go-react-gui/charts"
```

- [Chart](#chart): [lines](#lines) · [bars](#bars) · [areas](#areas) · [points](#points) · [prices](#prices) ·
  [times and long series](#times-and-long-series)
- [Pie](#pie) · [Heatmap](#heatmap) · [Gauge](#gauge)
- [Good to know](#good-to-know)

For a tiny line in a text, see [Sparkline](feedback.md#sparkline).

<!-- given: var months = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"} -->

## Chart

One component for lines, areas, bars, points and prices. Each `Series` has a `Kind`, so they can be mixed.

### Lines

<!-- show: chart-lines 520x300 -->
<img src="../images/widgets/chart-lines.png" width="520" alt="Two lines and a limit">

```go
return charts.Chart(charts.ChartProps{
	Title:  "Revenue",
	Labels: months,
	Series: []charts.Series{
		{Name: "2027", Y: []float64{42, 48, 45, 58, 63, 71}, Dots: true},
		{Name: "2026", Y: []float64{35, 38, 41, 40, 46, 52}},
	},
	Y:          charts.Axis{Format: func(v float64) string { return fmt.Sprintf("$%.0fk", v) }},
	References: []charts.Reference{{Value: 60, Label: "Goal"}},
	Style:      ui.Style{Height: ui.Px(260)},
})
```

### Bars

Next to each other, on top of each other with `Stacked`, or sideways with `Horizontal`.

<!-- show: chart-bars 560x260 -->
<img src="../images/widgets/chart-bars.png" width="560" alt="Stacked bars, and horizontal ones">

```go
return ui.Grid(ui.GridProps{Columns: 2, Gap: 16},
	charts.Chart(charts.ChartProps{
		Labels:  []string{"Q1", "Q2", "Q3", "Q4"},
		Stacked: true,
		Style:   ui.Style{Height: ui.Px(220)},
		Series: []charts.Series{
			{Name: "Europe", Kind: charts.Bars, Y: []float64{32, 41, 38, 52}},
			{Name: "Asia", Kind: charts.Bars, Y: []float64{24, 28, 35, 39}},
		},
	}),
	charts.Chart(charts.ChartProps{
		Labels:     []string{"Go", "Rust", "Python"},
		Horizontal: true,
		Style:      ui.Style{Height: ui.Px(220)},
		Series: []charts.Series{
			{Name: "Used", Kind: charts.Bars, Y: []float64{64, 31, 70}},
		},
	}),
)
```

### Areas

<!-- show: chart-areas 520x260 -->
<img src="../images/widgets/chart-areas.png" width="520" alt="Two areas on top of each other">

```go
return charts.Chart(charts.ChartProps{
	Title:   "Visitors",
	Labels:  months,
	Stacked: true,
	Style:   ui.Style{Height: ui.Px(220)},
	Series: []charts.Series{
		{Name: "Search", Kind: charts.Area, Y: []float64{20, 24, 28, 27, 33, 38}},
		{Name: "Direct", Kind: charts.Area, Y: []float64{14, 13, 16, 18, 17, 21}},
	},
})
```

### Points

With `X` and `Y`, a series compares two measures. `Sizes` makes the points differently large.

<!-- show: chart-points 440x260 -->
<img src="../images/widgets/chart-points.png" width="440" alt="Points of different sizes">

```go
return charts.Chart(charts.ChartProps{
	X:        charts.Axis{Title: "Height"},
	Y:        charts.Axis{Title: "Weight"},
	NoLegend: true,
	Style:    ui.Style{Height: ui.Px(220)},
	Series: []charts.Series{{
		Name:  "People",
		Kind:  charts.Points,
		X:     []float64{158, 163, 170, 174, 181, 186},
		Y:     []float64{52, 61, 66, 72, 79, 91},
		Sizes: []float64{4, 6, 5, 9, 7, 12},
	}},
})
```

### Prices

<!-- show: chart-candles 460x260 -->
<img src="../images/widgets/chart-candles.png" width="460" alt="Candles">

```go
return charts.Chart(charts.ChartProps{
	Title:    "ACME",
	Labels:   months,
	NoLegend: true,
	Style:    ui.Style{Height: ui.Px(220)},
	Series: []charts.Series{{
		Name: "ACME",
		Kind: charts.Candles,
		Candles: []charts.Candle{
			{Open: 50, High: 56, Low: 48, Close: 54},
			{Open: 54, High: 55, Low: 49, Close: 50},
			{Open: 50, High: 58, Low: 50, Close: 57},
			{Open: 57, High: 61, Low: 55, Close: 60},
			{Open: 60, High: 62, Low: 54, Close: 55},
			{Open: 55, High: 64, Low: 54, Close: 63},
		},
	}},
})
```

### Times and long series

For times, set `Time` on the axis, and turn them into numbers with `charts.Seconds`. With `Zoom`, the mouse wheel shows a part, dragging moves it, and a double
click shows everything again.

<!-- show: chart-time 560x240 -->
<img src="../images/widgets/chart-time.png" width="560" alt="A long line over a week">

```go
data := ui.UseMemo(ctx, "data", func() (s charts.Series) { // made once
	start := time.Date(2027, 1, 4, 0, 0, 0, 0, time.Local)
	for i := range 20_000 {
		s.X = append(s.X, charts.Seconds(start.Add(time.Duration(i)*30*time.Second)))
		s.Y = append(s.Y, 20+5*math.Sin(float64(i)/460)+math.Sin(float64(i)*1.7))
	}
	s.Name, s.Width = "Temperature", 1.5
	return s
}, ui.Once())
return charts.Chart(charts.ChartProps{
	X:        charts.Axis{Time: true},
	Zoom:     true,
	NoLegend: true,
	Series:   []charts.Series{data},
	Style:    ui.Style{Height: ui.Px(200)},
})
```

A million values are fine: the chart draws only as many as the width can show, without losing peaks. Points are the exception; use some ten thousand at
most.

All options: [`Chart`](../reference/charts.md#chart), [`Series`](../reference/charts.md#series), [`Axis`](../reference/charts.md#axis).

## Pie

`Hole` makes a ring, with a text in the `Center`.

<!-- show: pie 420x220 -->
<img src="../images/widgets/pie.png" width="420" alt="A ring with four parts">

```go
return charts.Pie(charts.PieProps{
	Hole:   0.62,
	Center: "$84k",
	Slices: []charts.Slice{
		{Label: "Rent", Value: 32},
		{Label: "Food", Value: 21},
		{Label: "Travel", Value: 17},
		{Label: "Other", Value: 14},
	},
})
```

Up to about five parts are easy to read. For more, or to compare them exactly, use bars.

## Heatmap

A table of colors.

<!-- show: heatmap 460x220 -->
<img src="../images/widgets/heatmap.png" width="460" alt="Colored cells for days and hours">

```go
return charts.Heatmap(charts.HeatmapProps{
	Rows:    []string{"Mon", "Tue", "Wed"},
	Columns: []string{"6", "9", "12", "15", "18", "21"},
	Numbers: true,
	Values: [][]float64{
		{2, 14, 31, 28, 19, 5},
		{4, 18, 35, 30, 22, 7},
		{3, 12, 27, 33, 25, 9},
	},
	Style: ui.Style{Height: ui.Px(180)},
})
```

## Gauge

A value between two limits. From `Warning` and `Danger` on, it changes its color.

<!-- show: gauge 260x160 -->
<img src="../images/widgets/gauge.png" width="260" alt="An arc at 78 percent">

```go
return ui.Row(ui.StackProps{}, charts.Gauge(charts.GaugeProps{
	Value:   78,
	Warning: 70,
	Danger:  90,
	Label:   "Memory",
	Format:  func(v float64) string { return fmt.Sprintf("%.0f %%", v) },
}))
```

## Good to know

- **Height:** charts fill the width. Give them a height with `Style`.
- **Changed data:** pass a new slice, or append to the old one. Changes inside of the same slice are not noticed.
- **Gaps:** `math.NaN()` leaves one.
- **Colors** are the tokens `--chart-1` to `--chart-8` of the theme; see [Styling](../styling.md#tokens). `Series.Color` sets another one.
- **Clicks:** `OnSelect` tells which value the user has clicked on. With the keyboard, the arrow keys go through the values.
- **Export:** `charts.WriteCSV` writes the data of a chart.
- **Distributions:** `charts.Histogram(values, 10)` counts values in 10 ranges, and returns labels and numbers for bars.
