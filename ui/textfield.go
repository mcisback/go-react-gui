package ui

import (
	"strings"
	"time"
	"unicode"

	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/internal/text"
	"github.com/mcisback/go-react-gui/internal/trace"
)

// TextFieldProps configures a TextField.
type TextFieldProps struct {
	ID         string
	CSSClasses []string

	// Value is the text. The field changes only if the application passes the new
	// value from OnChange back.
	Value       string
	Placeholder string // shown while the field is empty
	OnChange    func(string)
	OnSubmit    func() // on Enter
	OnFocus     func()
	OnBlur      func()

	// Password shows dots instead of the text and does not let it be copied.
	Password bool
	// Secret keeps what the user types out of traces, as Password does, but shows the text.
	Secret bool
	// ReadOnly lets the user select and copy the text, but not change it.
	ReadOnly bool
	// Prefix and Suffix are shown inside the field, for example icons or buttons.
	Prefix, Suffix Node

	MaxLength int  // in characters; 0 means no limit
	Invalid   bool // :invalid in stylesheets
	Disabled  bool
	AutoFocus bool         // take the focus when the field appears
	SelectAll bool         // with AutoFocus, select the whole text, so that typing replaces it
	Handle    *FocusHandle // see UseFocus
	Style     Style
}

// TextField is a line of text that the user can edit, with selection, clipboard and undo.
// Its name in stylesheets is "input"; its parts are viewport, value and placeholder.
func TextField(p TextFieldProps) Node {
	return ComponentWithProps(textField, fieldProps{TextFieldProps: p})
}

// TextAreaProps configures a TextArea.
type TextAreaProps struct {
	TextFieldProps
	// Rows is the height in lines; 0 means 4. With AutoGrow, the area gets higher with
	// each line break, up to MaxRows if that is set.
	Rows, MaxRows int
	AutoGrow      bool
	// Tab inserts a tab instead of moving the focus.
	Tab bool
}

// TextArea is a text of several lines that the user can edit. Long lines wrap. Enter begins
// another line, and Ctrl+Enter, or ⌘ on macOS, calls OnSubmit. Its name in stylesheets is
// "textarea"; its parts are the same as those of a TextField.
func TextArea(p TextAreaProps) Node {
	set(&p.Rows, 4)
	return ComponentWithProps(textField, fieldProps{p.TextFieldProps, true, &p})
}

type fieldProps struct {
	TextFieldProps
	multi bool
	area  *TextAreaProps
}

// line is an edited text with a caret and a selection between anchor and caret.
type line struct {
	text          []rune
	anchor, caret int
}

func (l line) selected() (from, to int) { return min(l.anchor, l.caret), max(l.anchor, l.caret) }

func (l line) clamp() line {
	l.anchor, l.caret = max(0, min(l.anchor, len(l.text))), max(0, min(l.caret, len(l.text)))
	return l
}

// replace puts s in place of the selection.
func (l line) replace(s []rune) line {
	from, to := l.selected()
	text := make([]rune, 0, len(l.text)-(to-from)+len(s))
	text = append(append(append(text, l.text[:from]...), s...), l.text[to:]...)
	return line{text, from + len(s), from + len(s)}
}

// move moves the caret and, unless the selection is extended, the anchor with it.
func (l line) move(to int, extend bool) line {
	l.caret = to
	if !extend {
		l.anchor = to
	}
	return l.clamp()
}

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }

// word returns the start of the word before i, or the end of the one after it.
func (l line) word(i int, back bool) int {
	if back {
		for i > 0 && !isWord(l.text[i-1]) {
			i--
		}
		for i > 0 && isWord(l.text[i-1]) {
			i--
		}
		return i
	}
	for i < len(l.text) && !isWord(l.text[i]) {
		i++
	}
	for i < len(l.text) && isWord(l.text[i]) {
		i++
	}
	return i
}

// wordAt selects the word around i.
func (l line) wordAt(i int) line {
	from, to := i, i
	for from > 0 && isWord(l.text[from-1]) {
		from--
	}
	for to < len(l.text) && isWord(l.text[to]) {
		to++
	}
	return line{l.text, from, to}
}

// composed is what an input method is working on, and the characters in it that the user is choosing.
type composed struct {
	text     string
	from, to int
}

// fieldMemory is what a text field remembers without having to be evaluated.
type fieldMemory struct {
	editor      *scene.Editor
	placeholder scene.Editor
	undo, redo  []line
	value       string // that the history leads to
	typing      bool   // the last change was typed, so that the next one belongs to it
	dragging    bool
	clicks      int
	clicked     time.Time
	at          int
	x           float64 // to return to while moving through lines
	keepX       bool
}

const (
	maxUndo = 100
	blinks  = 20 // even, so that the caret is visible in the end
)

func textField(ctx Context, p fieldProps) Node {
	window := UseWindow(ctx)
	still := false
	if t := UseContext(ctx, themeContext); t != nil {
		still = t.theme.ReducedMotion()
	}
	m := UseRef(ctx, "memory", &fieldMemory{editor: &scene.Editor{}}).Current
	own := UseFocus(ctx, "handle")
	if p.Handle == nil {
		p.Handle = own
	}
	selection := UseState(ctx, "selection", [2]int{}) // anchor, caret
	focused := UseState(ctx, "focused", false)
	composing := UseState(ctx, "composing", composed{}) // by an input method; not part of the value yet
	caret := UseState(ctx, "caret", true)

	sel := selection.Get()
	if p.Value != m.value {
		// The application replaced the text, so the history does not fit anymore. A caret at the end stays there.
		if end := len([]rune(m.value)); end > 0 && sel[1] >= end {
			end = len([]rune(p.Value))
			sel = [2]int{end, end}
			UseEffect(ctx, "end", func() func() { selection.Set(sel); return nil }, On(p.Value))
		}
		m.undo, m.redo, m.typing, m.value = nil, nil, false, p.Value
	}
	now := line{[]rune(p.Value), sel[0], sel[1]}.clamp()

	UseEffect(ctx, "autofocus", func() func() {
		if p.AutoFocus {
			p.Handle.Focus()
			if p.SelectAll {
				selection.Set([2]int{0, len([]rune(p.Value))})
			}
		}
		return nil
	}, Once())
	UseEffect(ctx, "blink", func() func() {
		caret.Set(true)
		if !focused.Get() || still {
			return nil
		}
		done := make(chan struct{})
		go func() {
			tick := time.NewTicker(530 * time.Millisecond)
			defer tick.Stop()
			// After a while without input it stays visible, so that an idle window
			// has nothing to draw.
			for range blinks {
				select {
				case <-done:
					return
				case <-tick.C:
					caret.Update(func(on bool) bool { return !on })
				}
			}
		}()
		return func() { close(done) }
	}, On(focused.Get(), still, p.Value, sel, composing.Get()))

	show := func(l line) {
		selection.Set([2]int{l.anchor, l.caret})
		m.keepX = false
		m.editor.Reveal()
	}
	selectOnly := func(l line) { m.typing = false; show(l) }
	apply := func(l line) {
		show(l)
		if s := string(l.text); s != p.Value && p.OnChange != nil {
			m.value = s
			trace.Called("OnChange", p.OnChange)(s)
		}
	}
	change := func(l line, typing bool) {
		if string(l.text) == p.Value || p.ReadOnly {
			selectOnly(l)
			return
		}
		if !typing || !m.typing {
			m.undo = append(m.undo, now)
			if len(m.undo) > maxUndo {
				m.undo = m.undo[1:]
			}
		}
		m.redo, m.typing, m.clicks = nil, typing, 0
		apply(l)
	}
	insert := func(s string, typing bool) {
		s = strings.Map(func(r rune) rune {
			switch {
			case p.multi && (r == '\n' || r == '\t'):
				return r
			case r == '\n' || r == '\t':
				return ' '
			case unicode.IsControl(r):
				return -1
			}
			return r
		}, s)
		r := []rune(s)
		if p.MaxLength > 0 {
			from, to := now.selected()
			r = r[:max(0, min(len(r), p.MaxLength-len(now.text)+to-from))]
		}
		if len(r) > 0 {
			change(now.replace(r), typing)
		}
	}
	// restore takes a step from one history and leaves the present in the other.
	restore := func(from, to *[]line) {
		if n := len(*from); n > 0 && !p.ReadOnly {
			l := (*from)[n-1]
			*from, *to = (*from)[:n-1], append(*to, now)
			m.typing = false
			apply(l)
		}
	}
	from, to := now.selected()

	key := func(e *KeyEvent) {
		shift := e.Mods.Has(ModShift)
		byWord := e.Mods.Has(ModAlt) || e.Mods.Has(ModControl)
		if e.Mods.Primary() && !e.Mods.Has(ModAlt) {
			switch e.Key {
			case KeyA:
				selectOnly(line{now.text, 0, len(now.text)})
			case KeyC, KeyX:
				if from == to || p.Password {
					return
				}
				if window.WriteClipboard(string(now.text[from:to])) == nil && e.Key == KeyX {
					change(now.replace(nil), false)
				}
			case KeyV:
				if s, err := window.ReadClipboard(); err == nil {
					s = strings.ReplaceAll(s, "\r\n", "\n")
					if !p.multi {
						s = strings.TrimRight(s, "\n")
					}
					insert(s, false)
				}
			case KeyZ:
				if len(m.undo) == 0 && !shift || len(m.redo) == 0 && shift {
					return // may be a shortcut of the application
				}
				if shift {
					restore(&m.redo, &m.undo)
				} else {
					restore(&m.undo, &m.redo)
				}
			case KeyY:
				if len(m.redo) == 0 {
					return
				}
				restore(&m.redo, &m.undo)
			case KeyHome:
				selectOnly(now.move(0, shift))
			case KeyEnd:
				selectOnly(now.move(len(now.text), shift))
			case KeyEnter, KeyNumpadEnter:
				if !p.multi || p.OnSubmit == nil {
					return
				}
				trace.Called("OnSubmit", p.OnSubmit)()
			default:
				goto plain
			}
			e.StopPropagation()
			return
		}
	plain:
		switch e.Key {
		case KeyArrowLeft, KeyArrowRight:
			back := e.Key == KeyArrowLeft
			target := text.Next(now.text, now.caret)
			switch {
			case byWord:
				target = now.word(now.caret, back)
			case from != to && !shift && back:
				target = from
			case from != to && !shift:
				target = to
			case back:
				target = text.Previous(now.text, now.caret)
			}
			selectOnly(now.move(target, shift))
		case KeyHome:
			start, _ := m.editor.Line(now.caret)
			selectOnly(now.move(start, shift))
		case KeyEnd:
			_, end := m.editor.Line(now.caret)
			selectOnly(now.move(end, shift))
		case KeyArrowUp, KeyArrowDown, KeyPageUp, KeyPageDown:
			if !p.multi {
				return
			}
			lines := 1
			if e.Key == KeyPageUp || e.Key == KeyPageDown {
				lines = m.editor.PageLines()
			}
			if e.Key == KeyArrowUp || e.Key == KeyPageUp {
				lines = -lines
			}
			if !m.keepX {
				m.x = m.editor.X(now.caret)
			}
			selectOnly(now.move(m.editor.Vertical(now.caret, lines, m.x), shift))
			m.keepX = true
		case KeyTab:
			if !p.multi || !p.area.Tab || e.Mods != 0 || p.ReadOnly {
				return
			}
			insert("\t", false)
		case KeyBackspace, KeyDelete:
			back := e.Key == KeyBackspace
			l := now
			if from == to {
				switch {
				case byWord:
					l.anchor = l.word(l.caret, back)
				case back:
					l.anchor = text.Previous(l.text, l.caret)
				default:
					l.anchor = text.Next(l.text, l.caret)
				}
				if l = l.clamp(); l.anchor == l.caret {
					return // there is nothing to delete, so others may use the key
				}
			}
			change(l.replace(nil), false)
		case KeyEnter, KeyNumpadEnter:
			if p.multi {
				if p.ReadOnly {
					return
				}
				insert("\n", false)
				break
			}
			if p.OnSubmit == nil || e.Repeat {
				return
			}
			trace.Called("OnSubmit", p.OnSubmit)()
		default:
			return
		}
		e.StopPropagation()
	}

	var state StyleState
	if p.Invalid {
		state = StateInvalid
	}
	if p.ReadOnly {
		state |= StateReadOnly
	}
	// What is being composed is shown in place of the selection.
	edit := scene.Edit{
		Editor: m.editor, Multi: p.multi, From: from, To: to, At: now.caret,
		Active: focused.Get(), Caret: caret.Get() && !p.ReadOnly,
	}
	onScreen := now
	if c := composing.Get(); c.text != "" && focused.Get() && !p.ReadOnly {
		onScreen = now.replace([]rune(c.text))
		edit.MarkFrom, edit.MarkTo = from, onScreen.caret
		edit.From, edit.To, edit.At = from+c.from, from+c.to, from+c.to
	}
	var placeholder Node
	if len(onScreen.text) == 0 && p.Placeholder != "" {
		// An inactive Edit keeps it on one line.
		placeholder = runtime.Primitive(scene.TextKind, &scene.TextProps{
			Meta: scene.Meta{Part: "placeholder"}, Text: p.Placeholder, Edit: scene.Edit{Editor: &m.placeholder},
		}, nil)
	}
	text := p.Value
	if edit.MarkTo > 0 {
		text = string(onScreen.text)
	}
	if p.Password {
		text = strings.Repeat("•", len(onScreen.text))
	}
	value := runtime.Primitive(scene.TextKind, &scene.TextProps{
		Meta: scene.Meta{Part: "value"}, Text: text, Edit: edit,
	}, nil)
	name := "input"
	content := []Node{p.Prefix, box(&BoxProps{
		Part: "viewport", Style: Style{Direction: DirectionRow, Grow: 1, Shrink: 1, Basis: Px(0), Clip: true},
	}, false, []Node{value, placeholder}), p.Suffix}
	if p.multi {
		name = "textarea"
		rows := p.area.Rows
		if p.area.AutoGrow {
			rows = max(rows, strings.Count(p.Value, "\n")+1)
			if p.area.MaxRows > 0 {
				rows = min(rows, p.area.MaxRows)
			}
		}
		height := Px(float64(rows) * areaLine(ctx))
		view := Style{Height: height, Basis: height}
		content = []Node{ScrollViewWithProps(ScrollProps{CSSClasses: []string{"viewport"}, Style: view},
			Stack(value, placeholder))}
	}
	return box(&BoxProps{
		Name: name, ID: p.ID, CSSClasses: p.CSSClasses, State: state, Style: p.Style, secret: p.Password || p.Secret,
		Focusable: true, Disabled: p.Disabled, Handle: p.Handle,
		OnFocus: func() {
			focused.Set(true)
			if !p.multi {
				selectOnly(line{now.text, 0, len(now.text)}) // a click changes that
			}
			if p.OnFocus != nil {
				trace.Called("OnFocus", p.OnFocus)()
			}
		},
		OnBlur: func() {
			focused.Set(false)
			m.typing, m.dragging = false, false
			if p.OnBlur != nil {
				trace.Called("OnBlur", p.OnBlur)()
			}
		},
		OnText: func(e *TextEvent) { insert(e.Text, true); e.StopPropagation() },
		OnCompose: func(e *ComposeEvent) {
			composing.Set(composed{e.Text, e.From, e.To})
			m.editor.Reveal()
			e.StopPropagation()
		},
		OnKeyDown: key,
		OnPointerDown: func(e *PointerEvent) {
			if e.Button != ButtonPrimary {
				return
			}
			i := m.editor.IndexAtPointer()
			if t := time.Now(); t.Sub(m.clicked) < 400*time.Millisecond && i == m.at {
				m.clicks++
			} else {
				m.clicks = 1
			}
			m.clicked, m.at, m.dragging = time.Now(), i, m.clicks == 1
			switch m.clicks {
			case 1:
				selectOnly(now.move(i, false))
			case 2:
				selectOnly(now.wordAt(i))
			default:
				selectOnly(line{now.text, 0, len(now.text)})
			}
		},
		OnPointerMove: func(*PointerEvent) {
			if m.dragging {
				selectOnly(now.move(m.editor.IndexAtPointer(), true))
			}
		},
		OnPointerUp: func(*PointerEvent) { m.dragging = false },
		OnClick:     func(e *PointerEvent) { e.StopPropagation() },
	}, true, content)
}

// areaLine returns the height of a line in a TextArea.
func areaLine(ctx Context) float64 {
	t := UseTheme(ctx).Typography
	if t.Size == 0 {
		return 20
	}
	return t.Size * max(1, t.LineHeight)
}
