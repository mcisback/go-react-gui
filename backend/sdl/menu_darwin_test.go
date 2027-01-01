package sdl

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/mcisback/go-react-gui/backend"
)

var menuResult = errors.New("the check did not run")

func init() {
	onMainThread = append(onMainThread, func() {
		a := &menuApp{}
		err := New().Run(backend.WindowOptions{Title: "Menu", Width: 300, Height: 200}, a)
		menuResult = errors.Join(append(a.problems, err)...)
		if a.step < len(a.steps()) {
			menuResult = errors.Join(menuResult, fmt.Errorf("it ended at step %d", a.step))
		}
	})
}

// CI runs everything with Conformance in its name in a window.
func TestConformanceSystemMenu(t *testing.T) {
	if os.Getenv("GOREACTGUI_GUI") != "conformance" {
		t.Skip("needs GOREACTGUI_GUI=conformance and a display")
	}
	if menuResult != nil {
		t.Error(menuResult)
	}
}

// menuApp does one step in each frame.
type menuApp struct {
	w        *window
	step     int
	began    time.Time
	late     time.Duration // spent waiting for the focus
	problems []error
	opened   int // how often "Open" was chosen
	keys     int // how often the application got Cmd+S
	saved    int
}

func (a *menuApp) Start(h backend.Host) { a.w, a.began = h.(*window), time.Now() }
func (a *menuApp) Stop()                {}

func (a *menuApp) expect(ok bool, format string, args ...any) {
	if !ok {
		a.problems = append(a.problems, fmt.Errorf(format, args...))
	}
}

func text(s objc.ID) string {
	p := objc.Send[*byte](s, objc.RegisterName("UTF8String"))
	return strings.Clone(goString(p))
}

func titles() (out []string) {
	bar := send(application(), "mainMenu")
	for i := range objc.Send[int](bar, objc.RegisterName("numberOfItems")) {
		item := send(bar, "itemAtIndex:", i)
		out = append(out, text(send(send(item, "submenu"), "title")))
	}
	return out
}

func (a *menuApp) steps() []func() {
	menu := []backend.MenuItem{
		{Label: "Größe", Items: []backend.MenuItem{
			{Label: "Open", Run: func() { a.opened++ }}, {Separator: true},
			{Label: "Save", Key: backend.KeyS, Mods: backend.ModMeta, Checked: true, Run: func() { a.saved++ }},
			{Label: "More", Items: []backend.MenuItem{{Label: "Never", Disabled: true}}},
		}},
		{Label: "Help", Items: []backend.MenuItem{{Label: "About"}}},
	}
	return []func(){
		func() {
			before := titles()
			a.w.SetSystemMenu(menu)
			now := titles()
			a.expect(len(now) == len(before)+2 && len(now) > 2 && now[1] == "Größe" && now[2] == "Help", "menus %q, before %q", now, before)
			file := send(send(send(application(), "mainMenu"), "itemAtIndex:", 1), "submenu")
			a.expect(objc.Send[int](file, objc.RegisterName("numberOfItems")) == 4, "the first menu is not complete")
			save := send(file, "itemAtIndex:", 2)
			a.expect(text(send(save, "keyEquivalent")) == "s" && objc.Send[int](save, objc.RegisterName("state")) == 1, "Save: key %q", text(send(save, "keyEquivalent")))
			never := send(send(send(file, "itemAtIndex:", 3), "submenu"), "itemAtIndex:", 0)
			a.expect(!objc.Send[bool](never, objc.RegisterName("isEnabled")), "a disabled item can be chosen")
			send(file, "performActionForItemAtIndex:", 0)
			a.expect(a.opened == 1, "Open was called %d times", a.opened)
		},
		func() {
			// Cmd+S, as from the keyboard.
			menus.keys = 0
			window := objc.ID(api.GetPointerProperty(api.GetWindowProperties(a.w.ptr), "SDL.window.cocoa.window", 0))
			const keyDown, command, codeOfS = 10, 1 << 20, 1
			type point struct{ X, Y float64 }
			for kind := keyDown; kind <= keyDown+1; kind++ {
				e := send(objc.ID(objc.GetClass("NSEvent")), "keyEventWithType:location:modifierFlags:timestamp:windowNumber:context:characters:charactersIgnoringModifiers:isARepeat:keyCode:",
					uint(kind), point{}, uint(command), float64(0), objc.Send[int](window, objc.RegisterName("windowNumber")), objc.ID(0), nsString("s"), nsString("s"), false, uint16(codeOfS))
				send(application(), "postEvent:atStart:", e, false)
			}
		},
		func() {
			a.expect(a.keys == 1 && a.saved == 0, "Cmd+S reached the application %d times, and ran the item %d times; the menu noticed it %d times, keyboard focus %v, active %v",
				a.keys, a.saved, menus.keys, api.GetKeyboardFocus() != 0, objc.Send[bool](application(), objc.RegisterName("isActive")))
			a.w.SetSystemMenu(menu[1:])
			a.w.SetSystemMenu(menu[1:])
			now := titles()
			a.expect(len(now) > 1 && now[1] == "Help" && strings.Count(strings.Join(now, "|"), "Help") == 1, "after a change: %q", now)
			a.w.SetSystemMenu(nil)
			a.expect(!strings.Contains(strings.Join(titles(), "|"), "Help"), "the menus are left: %q", titles())
		},
	}
}

func (a *menuApp) Frame(in *backend.Input) backend.Output {
	for _, e := range in.Events {
		if e.Kind == backend.EventKey && e.Key == backend.KeyS && e.Down {
			a.keys++
		}
	}
	// Some time between the steps, in which events arrive.
	if steps := a.steps(); time.Since(a.began)-a.late > time.Duration(a.step+1)*500*time.Millisecond {
		if a.step == len(steps) {
			a.w.CloseWindow()
			return backend.Output{}
		}
		if a.step == 1 && api.GetKeyboardFocus() == 0 && time.Since(a.began) < 10*time.Second {
			a.w.raise() // keys only arrive in the window that has the focus
			a.late = time.Since(a.began)
			a.w.Wake()
			return backend.Output{Changed: true}
		}
		steps[a.step]()
		a.step++
	}
	a.w.Wake()
	return backend.Output{Changed: true}
}
