package style

import (
	"slices"
	"strings"
	"sync"
)

// Mode selects between the light and dark variant of a theme.
type Mode uint8

const (
	// System follows the operating system, or is light if that is unknown.
	System Mode = iota
	Light
	Dark
)

// Window is what media queries refer to.
type Window struct {
	Width, Height float64
}

// Theme is the appearance of an application: stylesheets, and settings that can be
// changed at any time. Its methods can be called from any goroutine. Windows update
// themselves without losing any state.
type Theme struct {
	name string

	mu        sync.Mutex
	sheets    []*Sheet
	overrides map[string]override
	mode      Mode
	density   string
	tokens    map[string]Value
	system    Mode // Light, Dark or System if unknown
	reduced   *bool
	contrast  bool
	version   uint64
	listeners map[int]func()
	nextID    int
	edits     edits // of the inspector, which is not part of normal builds

	// The following belong to the UI thread.
	cacheVersion uint64
	candidates   map[identity]*candidateSet
	scopes       map[scopeKey]*scopeKey
	computed     map[computeKey][]*cached
	roots        map[rootKey]*Computed
	media        []Media
	seen         map[*Sheet]bool
	missing      map[string]bool
	Warn         func(string) // receives problems such as unknown tokens; may be nil
}

type override struct {
	sheets  []*Sheet
	replace bool
}

// NewTheme returns a theme that consists of the given sheets, the first of which has the
// lowest priority.
func NewTheme(name string, sheets ...*Sheet) *Theme {
	return &Theme{name: name, sheets: sheets, listeners: map[int]func(){}, version: 1}
}

// Name returns the name of the theme.
func (t *Theme) Name() string { return t.name }

// Clone returns an independent copy with the same settings.
func (t *Theme) Clone() *Theme {
	t.mu.Lock()
	defer t.mu.Unlock()
	c := NewTheme(t.name, slices.Clone(t.sheets)...)
	c.mode, c.density, c.system, c.reduced, c.contrast = t.mode, t.density, t.system, t.reduced, t.contrast
	for k, v := range t.tokens {
		c.setToken(k, v)
	}
	for k, o := range t.overrides {
		c.setOverride(k, override{slices.Clone(o.sheets), o.replace})
	}
	return c
}

func (t *Theme) change(fn func()) *Theme {
	t.mu.Lock()
	fn()
	t.version++
	listeners := make([]func(), 0, len(t.listeners))
	for _, l := range t.listeners {
		listeners = append(listeners, l)
	}
	t.mu.Unlock()
	for _, l := range listeners {
		l()
	}
	return t
}

// Subscribe calls fn after every change until stop is called.
func (t *Theme) Subscribe(fn func()) (stop func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	id := t.nextID
	t.nextID++
	t.listeners[id] = fn
	return func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		delete(t.listeners, id)
	}
}

// Version changes whenever the theme does.
func (t *Theme) Version() uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.version
}

// Extend adds a stylesheet with a higher priority than those before.
func (t *Theme) Extend(s *Sheet) *Theme { return t.change(func() { t.sheets = append(t.sheets, s) }) }

// ReplaceSheet exchanges a stylesheet of the theme or of an override, for reloading
// during development.
func (t *Theme) ReplaceSheet(old, new *Sheet) *Theme {
	return t.change(func() {
		swap := func(list []*Sheet) {
			for i := range list {
				if list[i] == old {
					list[i] = new
				}
			}
		}
		swap(t.sheets)
		for _, o := range t.overrides {
			swap(o.sheets)
		}
	})
}

// OverrideComponent adds a stylesheet for all components that use ui.Scoped with the
// given name. It has a higher priority than the component's own stylesheet.
func (t *Theme) OverrideComponent(name string, s *Sheet) *Theme {
	return t.change(func() {
		o := t.overrides[name]
		o.sheets = append(slices.Clone(o.sheets), s)
		t.setOverride(name, o)
	})
}

// ReplaceComponent is like OverrideComponent, but the component's own stylesheet is not
// used at all.
func (t *Theme) ReplaceComponent(name string, s *Sheet) *Theme {
	return t.change(func() { t.setOverride(name, override{[]*Sheet{s}, true}) })
}

func (t *Theme) setOverride(name string, o override) {
	if t.overrides == nil {
		t.overrides = map[string]override{}
	}
	t.overrides[name] = o
}

func (t *Theme) setToken(name string, v Value) {
	if t.tokens == nil {
		t.tokens = map[string]Value{}
	}
	t.tokens["--"+strings.TrimPrefix(name, "--")] = v
}

// SetColor changes a color token such as "primary", in light and dark mode. Its shades for hovered and pressed controls,
// such as "primary-hover" and "primary-active", follow it unless they are set, too.
func (t *Theme) SetColor(token string, c Color) *Theme {
	return t.change(func() {
		t.setToken(token, Value{Kind: KindColor, RGBA: uint32(c.R)<<24 | uint32(c.G)<<16 | uint32(c.B)<<8 | uint32(c.A)})
	})
}

// SetLength changes a token such as "radius" to a length in logical units.
func (t *Theme) SetLength(token string, v float64) *Theme {
	return t.change(func() { t.setToken(token, Value{Kind: KindPx, Num: float32(v)}) })
}

// ResetToken undoes SetColor and SetLength.
func (t *Theme) ResetToken(token string) *Theme {
	return t.change(func() { delete(t.tokens, "--"+strings.TrimPrefix(token, "--")) })
}

// SetMode switches between light, dark and system appearance.
func (t *Theme) SetMode(m Mode) *Theme { return t.change(func() { t.mode = m }) }

// Mode returns the mode that was set.
func (t *Theme) Mode() Mode {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.mode
}

// IsDark reports whether the theme currently appears dark.
func (t *Theme) IsDark() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.isDark()
}

func (t *Theme) isDark() bool { return t.mode == Dark || t.mode == System && t.system == Dark }

// SetDensity selects a class of :root, by which the built-in themes adjust the size of
// controls: "compact", "comfortable", which is the default, or "spacious".
func (t *Theme) SetDensity(d string) *Theme { return t.change(func() { t.density = d }) }

// SetReducedMotion turns transitions off and lets animations jump to their end. No
// system setting is read for this at present.
func (t *Theme) SetReducedMotion(on bool) *Theme { return t.change(func() { t.reduced = &on }) }

// ReducedMotion reports whether motion should be avoided.
func (t *Theme) ReducedMotion() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.reducedMotion()
}

func (t *Theme) reducedMotion() bool { return t.reduced != nil && *t.reduced }

// SetHighContrast activates the rules for "prefers-contrast: more".
func (t *Theme) SetHighContrast(on bool) *Theme { return t.change(func() { t.contrast = on }) }

// SetSystemMode tells the theme what the operating system uses.
func (t *Theme) SetSystemMode(m Mode) {
	t.mu.Lock()
	same := t.system == m
	t.mu.Unlock()
	if !same {
		t.change(func() { t.system = m })
	}
}
