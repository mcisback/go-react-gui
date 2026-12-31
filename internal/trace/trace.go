// Package trace reports what happens in an application: what the user does, which functions handle it,
// and what that changes. It costs nothing unless somebody listens.
package trace

import (
	"bytes"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"
)

// Kinds of records.
const (
	Input   = "input"   // the user did something
	Call    = "call"    // a function of the application was called because of that
	State   = "state"   // a state changed
	Emit    = "emit"    // a controller sent an event
	Async   = "async"   // work in the background started, ended or was canceled
	Render  = "render"  // components were evaluated
	Mounted = "mounted" // a controller appeared
	Removed = "removed" // a controller disappeared
	Problem = "error"   // something went wrong
)

// Record is one thing that happened.
type Record struct {
	N     int `json:"n"`               // counts the records
	Cause int `json:"cause,omitempty"` // the N of what led to it, or 0
	// Time is when it happened.
	Time time.Time `json:"time"`
	Kind string    `json:"kind"` // input, call, state, emit, async, render, mounted, removed or error
	// Name is what the user did, such as "click" or "key Enter", or the name of the function, state,
	// event or controller.
	Name string `json:"name"`
	// Target is the element concerned, such as button "Log in".
	Target string `json:"target,omitempty"`
	// Path are the components of the application around it: App > LoginForm.
	Path string `json:"path,omitempty"`
	// Prop is the property that led to a call, such as OnClick.
	Prop string `json:"prop,omitempty"`
	// From and To are the old and the new value of a state. Value is that of an event.
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
	Value string `json:"value,omitempty"`
	// By is the function of the application that did it.
	By string `json:"by,omitempty"`
	// At is the file and line where it did that.
	At string `json:"at,omitempty"`
	// Note says more in words, for example who caught an event.
	Note string `json:"note,omitempty"`
	// Took is how long work in the background took, in milliseconds.
	Took float64 `json:"ms,omitempty"`
}

// Tracer reports the records of one application.
type Tracer struct {
	report func(Record)

	mu    sync.Mutex
	n     int
	top   *frame      // of the UI thread
	roots map[int]int // from a record to the first one that led to it
	last  int         // the root of the last record
	names []string    // of evaluated components
}

// frame is something that is going on.
type frame struct {
	n      int     // of its record
	lazy   *Record // not reported yet, because nothing has followed from it so far
	secret bool    // the values of what follows are not shown
	parent *frame
}

var (
	tracers atomic.Int32
	threads sync.Map // number of a goroutine to its *Tracer
)

// New returns a tracer, or nil if report is nil. All methods work with nil.
func New(report func(Record)) *Tracer {
	if report == nil {
		return nil
	}
	tracers.Add(1)
	return &Tracer{report: report, roots: map[int]int{}}
}

// Close ends tracing.
func (t *Tracer) Close() {
	if t != nil {
		tracers.Add(-1)
	}
}

// goroutine returns the number of the current goroutine.
func goroutine() uint64 {
	var buf [40]byte
	b := buf[:runtime.Stack(buf[:], false)]
	b = bytes.TrimPrefix(b, []byte("goroutine "))
	n, _ := strconv.ParseUint(string(b[:max(0, bytes.IndexByte(b, ' '))]), 10, 64)
	return n
}

// Enter notes that the current goroutine is the UI thread of the application, until leave is called.
func (t *Tracer) Enter() (leave func()) {
	if t == nil {
		return nothing
	}
	g := goroutine()
	before, had := threads.Swap(g, t)
	return func() {
		if had {
			threads.Store(g, before)
		} else {
			threads.Delete(g)
		}
	}
}

// Here returns the tracer whose UI thread this is, or nil.
func Here() *Tracer {
	if tracers.Load() == 0 {
		return nil
	}
	t, _ := threads.Load(goroutine())
	found, _ := t.(*Tracer)
	return found
}

// Add reports a record. Its cause is what happens at the moment on the UI thread, unless it is set.
func (t *Tracer) Add(r Record) (n int) {
	if t == nil {
		return 0
	}
	here := Here() == t
	t.mu.Lock()
	defer t.mu.Unlock()
	if r.Cause == 0 && here {
		r.Cause = t.realize(t.top)
	}
	return t.add(r)
}

func (t *Tracer) add(r Record) int {
	t.n++
	r.N, r.Time = t.n, time.Now()
	t.last = r.N
	if root, ok := t.roots[r.Cause]; ok {
		t.last = root
	}
	t.roots[r.N] = t.last
	delete(t.roots, r.N-5000)
	t.report(r)
	return r.N
}

// realize reports what was waiting for a consequence, and returns the number of the frame.
func (t *Tracer) realize(f *frame) int {
	if f == nil {
		return 0
	}
	if f.lazy != nil {
		r := *f.lazy
		f.lazy = nil
		r.Cause = t.realize(f.parent)
		f.n = t.add(r)
	}
	return f.n
}

// Begin reports a record that is the cause of everything until end is called.
func (t *Tracer) Begin(r Record) (end func()) {
	if t == nil {
		return nothing
	}
	return t.push(&frame{n: t.Add(r)})
}

// BeginLazy is like Begin, but reports the record only if another one follows from it.
func (t *Tracer) BeginLazy(r Record) (end func()) {
	if t == nil {
		return nothing
	}
	return t.push(&frame{lazy: &r})
}

// Within makes the record n the cause of everything until end is called.
func (t *Tracer) Within(n int) (end func()) {
	if t == nil {
		return nothing
	}
	return t.push(&frame{n: n})
}

func nothing() {}

// Hide keeps the values of everything that the current record causes out of the trace.
func (t *Tracer) Hide() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.top != nil {
		t.top.secret = true
	}
}

// Hidden reports whether values are not shown at the moment.
func (t *Tracer) Hidden() bool {
	if Here() != t {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for f := t.top; f != nil; f = f.parent {
		if f.secret {
			return true
		}
	}
	return false
}

func (t *Tracer) push(f *frame) (end func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	f.parent = t.top
	t.top = f
	return func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.top = f.parent
	}
}

// Calling reports that a function of the application is called because of a property. Functions of the
// framework are left out.
func Calling(prop string, fn any) (end func()) {
	t := Here()
	if t == nil {
		return nothing
	}
	name, at := Function(fn)
	if name == "" {
		return nothing
	}
	r := Record{Kind: Call, Name: name, Prop: prop, At: at}
	switch prop {
	case "OnPointerMove", "OnPointerEnter", "OnPointerLeave", "OnScroll", "OnOver", "OnKeyDown", "OnKeyUp", "OnShortcut":
		return t.BeginLazy(r) // they are called all the time
	}
	return t.Begin(r)
}

// Called returns fn, or while there is a trace, a function that also reports the call:
//
//	trace.Called("OnMove", p.OnMove)(from, to)
func Called[F any](prop string, fn F) F {
	if t := Here(); t == nil {
		return fn
	}
	v := reflect.ValueOf(fn)
	return reflect.MakeFunc(v.Type(), func(args []reflect.Value) []reflect.Value {
		defer Calling(prop, fn)()
		return v.Call(args)
	}).Interface().(F)
}

// Rendered notes that a component was evaluated. Flushed reports all of them together.
func (t *Tracer) Rendered(component string) {
	if t != nil && !Framework(component) {
		t.names = append(t.names, Short(component))
	}
}

// Flushed reports the components that were evaluated since the last call.
func (t *Tracer) Flushed() {
	if t == nil || len(t.names) == 0 {
		return
	}
	var out []string
	count := map[string]int{}
	for _, n := range t.names {
		if count[n]++; count[n] == 1 {
			out = append(out, n)
		}
	}
	for i, n := range out {
		if c := count[n]; c > 1 {
			out[i] += " ×" + strconv.Itoa(c)
		}
	}
	t.names = t.names[:0]
	t.mu.Lock()
	last := t.last
	t.mu.Unlock()
	t.Add(Record{Kind: Render, Name: strings.Join(out, ", "), Cause: last})
}

const module = "github.com/mcisback/go-react-gui/"

// Framework reports whether a function belongs to the framework itself.
func Framework(function string) bool {
	rest, ok := strings.CutPrefix(function, module)
	if !ok {
		return false
	}
	for _, p := range [...]string{"ui.", "widgets.", "files.", "charts.", "icons.", "style.", "themes.", "geom.", "devstyles.", "internal/", "backend/"} {
		if strings.HasPrefix(rest, p) {
			return true
		}
	}
	return false
}

// Short returns the name of a function without the path of its package, and without the package at all if it is
// main, or if it only repeats the name because a component has a package of its own: LoginForm, not loginform.LoginForm.
func Short(function string) string {
	s := function[strings.LastIndexByte(function, '/')+1:]
	s = strings.TrimSuffix(strings.TrimPrefix(s, "main."), "-fm") // -fm is a method used as a value
	s = strings.NewReplacer("(*", "", ")", "", "[...]", "").Replace(s)
	if pkg, name, ok := strings.Cut(s, "."); ok {
		if pkg = strings.TrimSuffix(pkg, "component"); pkg != "" && len(name) >= len(pkg) && strings.EqualFold(name[:len(pkg)], pkg) {
			if next, _ := utf8.DecodeRuneInString(name[len(pkg):]); !unicode.IsLower(next) {
				return name
			}
		}
	}
	return s
}

// Function returns the name of a function and where it is. The name is empty if it belongs to the
// framework.
func Function(fn any) (name, at string) {
	v := reflect.ValueOf(fn)
	if v.Kind() != reflect.Func || v.IsNil() {
		return "", ""
	}
	f := runtime.FuncForPC(v.Pointer())
	if f == nil || Framework(f.Name()) {
		return "", ""
	}
	file, line := f.FileLine(v.Pointer())
	if strings.HasPrefix(file, "<") {
		return Short(f.Name()), "" // the compiler made it for a method; only the name says which
	}
	return Short(f.Name()), Place(file, line)
}

// Caller returns the innermost function of the application that is running, and the line.
func Caller() (name, at string) {
	var pcs [64]uintptr
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs[:])])
	for {
		f, more := frames.Next()
		if f.Function == module+"internal/engine.(*View).Frame" {
			return "", "" // what called that did not do it
		}
		if f.Function != "" && !Framework(f.Function) && !standard(f.Function) {
			return Short(f.Function), Place(f.File, f.Line)
		}
		if !more {
			return "", ""
		}
	}
}

// standard reports whether a function belongs to one of the packages of the standard library that call
// functions of others.
func standard(function string) bool {
	pkg := function
	if i := strings.LastIndexByte(pkg, '/'); i >= 0 {
		pkg = pkg[:i+1+strings.IndexByte(pkg[i+1:], '.')]
	} else if i := strings.IndexByte(pkg, '.'); i >= 0 {
		pkg = pkg[:i]
	}
	return slices.Contains([]string{"runtime", "reflect", "sync", "slices", "maps", "sort", "testing", "strings", "bytes", "context", "time", "iter"}, pkg) || strings.HasPrefix(pkg, "internal/")
}

// folders are the current folder and, if its path contains links, where that really is.
var folders = sync.OnceValue(func() (out []string) {
	if d, err := filepath.Abs("."); err == nil {
		out = append(out, d)
		if r, err := filepath.EvalSymlinks(d); err == nil && r != d {
			out = append(out, r)
		}
	}
	return out
})

// Place returns a file and line, relative to the current folder if the file is in it.
func Place(file string, line int) string {
	for _, f := range folders() {
		if rel, err := filepath.Rel(f, file); err == nil && filepath.IsLocal(rel) {
			file = rel
			break
		}
	}
	return filepath.ToSlash(file) + ":" + strconv.Itoa(line)
}
