package widgets

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// AlertProps configures an Alert.
type AlertProps struct {
	ID         string
	CSSClasses []string
	Tone       Tone
	Title      string
	Text       string
	Action     ui.Node // for example a button
	OnClose    func()  // shows a button for closing
}

// Alert shows a message in the flow of the page. In stylesheets it is an element with the
// class "alert" and that of its tone.
func Alert(p AlertProps) ui.Node {
	return ui.RowWithProps(ui.StackProps{ID: p.ID, CSSClasses: classes("alert "+string(p.Tone), p.CSSClasses)},
		ui.Icon(ui.IconProps{Icon: p.Tone.icon(), Size: 18, Style: ui.Style{AlignSelf: ui.AlignStart, Margin: ui.Edges{Top: 1}}}),
		ui.ColumnWithProps(ui.StackProps{Gap: 2, Style: ui.Style{Grow: 1, Shrink: 1, Basis: ui.Px(0)}},
			when(p.Title != "", text("strong", p.Title)), when(p.Text != "", ui.Text(p.Text))),
		p.Action, when(p.OnClose != nil, closeButton(p.OnClose)))
}

func closeButton(fn func()) ui.Node {
	return ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, CSSClasses: []string{"icon-button", "close"}, Label: "Close", OnClick: fn}, icon(icons.X, 14))
}

// Badge shows a short mark. In stylesheets it has the class "badge" and that of its tone.
func Badge(s string, tone Tone) ui.Node {
	return ui.RowWithProps(ui.StackProps{CSSClasses: classes("badge "+string(tone), nil)}, ui.Text(s))
}

// ChipProps configures a Chip.
type ChipProps struct {
	CSSClasses []string
	Text       string
	Icon       *icons.Icon
	Selected   bool
	OnClick    func()
	OnRemove   func() // shows a button for removing it
}

// Chip shows a small object, such as a filter or a selected value. Its name in stylesheets
// is "chip".
func Chip(p ChipProps) ui.Node {
	b := ui.BoxProps{Name: "chip", CSSClasses: p.CSSClasses, State: selected(p.Selected)}
	if p.OnClick != nil {
		b.Focusable, b.Cursor = true, ui.CursorPointer
		b.OnClick = func(e *ui.PointerEvent) { e.StopPropagation(); trace.Called("OnClick", p.OnClick)() }
	}
	return ui.BoxWithProps(b, icon(p.Icon, 12), ui.Text(p.Text), when(p.OnRemove != nil, closeButton(p.OnRemove)))
}

// ProgressBarProps configures a ProgressBar.
type ProgressBarProps struct {
	ID         string
	CSSClasses []string
	Value      float64 // from 0 to 1
	// Indeterminate shows that something is going on, but not how much is left.
	Indeterminate bool
	Tone          Tone
}

// ProgressBar shows how much of something is done. Its name in stylesheets is "progress"; its
// part is bar.
func ProgressBar(p ProgressBarProps) ui.Node {
	own, width := string(p.Tone), max(0, min(1, p.Value))*100
	text := fmt.Sprintf("%.0f %%", width)
	if p.Indeterminate {
		own, width, text = own+" indeterminate", 40, ""
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "progress", Value: text, ID: p.ID, CSSClasses: classes(own, p.CSSClasses), Composite: true},
		ui.BoxWithProps(ui.BoxProps{Part: "bar", Style: ui.Style{Width: ui.Percent(width)}}))
}

// CircularProgress shows progress from 0 to 1 as a ring, with children in its middle. Its
// name in stylesheets is "ring"; the color of the text is that of the ring.
func CircularProgress(value, size float64, children ...ui.Node) ui.Node {
	value = max(0, min(1, value))
	return ui.Canvas(ui.BoxProps{Name: "ring", Value: fmt.Sprintf("%.0f %%", value*100), Style: ui.Style{Width: ui.Px(size), Height: ui.Px(size)}}, func(c *ui.Painter) {
		w := max(2, size/10)
		r := (size - w) / 2
		track, arc := ui.Path{}, ui.Path{}
		track.Circle(size/2, size/2, r)
		c.Stroke(&track, w, c.Color.Fade(0.15))
		if value > 0 {
			arc.Arc(size/2, size/2, r, -90, -90+360*value)
			c.Stroke(&arc, w, c.Color)
		}
	}, children...)
}

// Spinner shows that something is going on. It turns only if the theme allows motion. Its
// name in stylesheets is "spinner".
func Spinner(size float64) ui.Node {
	return ui.Canvas(ui.BoxProps{Name: "spinner", Style: ui.Style{Width: ui.Px(size), Height: ui.Px(size)}}, func(c *ui.Painter) {
		w := max(1.5, size/9)
		p := ui.Path{}
		p.Arc(size/2, size/2, (size-w)/2, 0, 270)
		c.Stroke(&p, w, c.Color)
	})
}

// Skeleton stands in for content that is being loaded. Its name in stylesheets is
// "skeleton".
func Skeleton(width ui.Dimension, height float64) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{Name: "skeleton", Style: ui.Style{Width: width, Height: ui.Px(height)}})
}

// SkeletonText stands in for some lines of text.
func SkeletonText(lines int) ui.Node {
	var out []ui.Node
	for i := range lines {
		width := ui.Percent(100)
		if i == lines-1 && lines > 1 {
			width = ui.Percent(60)
		}
		out = append(out, Skeleton(width, 12))
	}
	return ui.ColumnWithProps(ui.StackProps{Gap: 8, Align: ui.AlignStart}, out...)
}

// EmptyStateProps configures an EmptyState.
type EmptyStateProps struct {
	Icon   *icons.Icon
	Title  string
	Text   string
	Action ui.Node
}

// EmptyState explains why there is nothing to see, and what to do. Its name in stylesheets
// is "emptystate".
func EmptyState(p EmptyStateProps) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{Name: "emptystate", Composite: true},
		icon(p.Icon, 32), part("title", p.Title), when(p.Text != "", part("text", p.Text)), p.Action)
}

// Toast is a message that appears at the edge of the window for some time.
type Toast struct {
	Tone  Tone
	Title string
	Text  string
	// Duration is how long it is visible; 0 means five seconds, and a negative one until
	// the user closes it.
	Duration time.Duration
	// Action is the label of a button, such as "Undo", which calls OnAction.
	Action   string
	OnAction func()
}

type shownToast struct {
	Toast
	id  int
	end time.Time // zero if it stays
}

type toastList struct {
	next  int
	shown []shownToast
}

// Toasts shows messages in the Toaster around a component. It can be used from any
// goroutine.
type Toasts struct{ list ui.State[*toastList] }

var toastContext = ui.NewContext("toaster", Toasts{})

// UseToasts returns the Toasts of the nearest Toaster.
func UseToasts(ctx ui.Context) Toasts { return ui.UseContext(ctx, toastContext) }

// Show shows a message and returns its number, for Dismiss. Without a Toaster, nothing
// happens and the number is 0.
func (t Toasts) Show(m Toast) (id int) {
	if t == (Toasts{}) {
		return 0
	}
	if m.Duration == 0 {
		m.Duration = 5 * time.Second
	}
	s := shownToast{Toast: m}
	if m.Duration > 0 {
		s.end = time.Now().Add(m.Duration)
	}
	t.list.Update(func(l *toastList) *toastList {
		s.id = l.next + 1
		id = s.id
		return &toastList{s.id, append(slices.Clone(l.shown), s)}
	})
	return id
}

// Dismiss removes a message.
func (t Toasts) Dismiss(id int) {
	if t == (Toasts{}) {
		return
	}
	t.list.Update(func(l *toastList) *toastList {
		return &toastList{l.next, slices.DeleteFunc(slices.Clone(l.shown), func(s shownToast) bool { return s.id == id })}
	})
}

// ToasterProps configures a Toaster.
type ToasterProps struct {
	// Placement is one of the corners or edges of the window; by default the bottom right
	// corner.
	Placement ui.Placement
	// Max is how many messages are visible at once, the newest ones; 0 means 4.
	Max int
}

// Toaster shows the messages of the components inside. Place one around the application.
// Each message is a "toast" in stylesheets, with the class of its tone.
func Toaster(children ...ui.Node) ui.Node { return ToasterWithProps(ToasterProps{}, children...) }

// ToasterWithProps is a Toaster with properties, such as the corner for the messages.
func ToasterWithProps(p ToasterProps, children ...ui.Node) ui.Node {
	return ui.ComponentWithProps(toaster, toasterProps{p, children})
}

type toasterProps struct {
	ToasterProps
	children []ui.Node
}

func toaster(ctx ui.Context, p toasterProps) ui.Node {
	list := ui.UseState(ctx, "list", &toastList{})
	t := Toasts{list}
	l := list.Get()
	// A single timer waits for the message that ends first.
	ui.UseEffect(ctx, "timer", func() func() {
		var first time.Time
		for _, s := range l.shown {
			if !s.end.IsZero() && (first.IsZero() || s.end.Before(first)) {
				first = s.end
			}
		}
		if first.IsZero() {
			return nil
		}
		timer := time.AfterFunc(time.Until(first), func() {
			now := time.Now()
			list.Update(func(l *toastList) *toastList {
				return &toastList{l.next, slices.DeleteFunc(slices.Clone(l.shown), func(s shownToast) bool {
					return !s.end.IsZero() && !s.end.After(now)
				})}
			})
		})
		return func() { timer.Stop() }
	}, ui.On(l))

	var popup ui.Node
	if len(l.shown) > 0 {
		if p.Placement < ui.PlaceFill {
			p.Placement = ui.PlaceBottomRight
		}
		if p.Max <= 0 {
			p.Max = 4
		}
		var rows []ui.Node
		for _, s := range l.shown[max(0, len(l.shown)-p.Max):] {
			var action ui.Node
			if s.Action != "" {
				action = ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Outlined, CSSClasses: []string{"sm"}, Text: s.Action, OnClick: func() {
					t.Dismiss(s.id)
					call("OnAction", s.OnAction)
				}})
			}
			var mark ui.Node
			if s.Tone != Neutral {
				mark = icon(s.Tone.icon(), 18)
			}
			rows = append(rows, ui.Keyed(s.id, ui.BoxWithProps(ui.BoxProps{Name: "toast", CSSClasses: classes(string(s.Tone), nil), Composite: true},
				mark,
				ui.ColumnWithProps(ui.StackProps{Gap: 2, Style: ui.Style{Grow: 1, Shrink: 1, Basis: ui.Px(0)}},
					when(s.Title != "", part("title", s.Title)), when(s.Text != "", part("text", s.Text))),
				action, closeButton(func() { t.Dismiss(s.id) }))))
		}
		popup = ui.Popup(ui.PopupProps{Inside: true, Persistent: true, Placement: p.Placement, Gap: 16},
			ui.ColumnWithProps(ui.StackProps{Gap: 8}, rows...))
	}
	return toastContext.Provide(t, ui.Fragment(p.children...), ui.Keyed("toasts", popup))
}

// Sparkline draws a small line through values, without axes. Its name in stylesheets is
// "sparkline"; the color of the text is that of the line.
func Sparkline(values []float64, style ui.Style) ui.Node {
	if style.Height == (ui.Dimension{}) {
		style.Height = ui.Px(32)
	}
	return ui.Canvas(ui.BoxProps{Name: "sparkline", Style: style}, func(c *ui.Painter) {
		if len(values) < 2 {
			return
		}
		lo, hi := slices.Min(values), slices.Max(values)
		if hi == lo {
			hi, lo = hi+1, lo-1
		}
		points := make([]ui.Point, 0, min(len(values), int(c.Width)+2))
		stride := max(1, int(math.Ceil(float64(len(values))/max(1, c.Width))))
		for i := 0; i < len(values); i += stride {
			points = append(points, ui.Point{
				X: float64(i) / float64(len(values)-1) * c.Width,
				Y: 2 + (hi-values[i])/(hi-lo)*(c.Height-4),
			})
		}
		c.Area(points, c.Height, c.Color.Fade(0.25), c.Color.Fade(0))
		c.Polyline(points, 1.5, c.Color)
	})
}
