package ebitengine

import (
	"io/fs"
	"path"
	"runtime"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/mcisback/go-react-gui/backend"
)

// Ebitengine does not report key repeats, so they are generated here.
const (
	repeatDelay    = 400 * time.Millisecond
	repeatInterval = 35 * time.Millisecond
)

// scrollUnit is the distance to scroll per unit reported by Ebitengine: a notch of
// the wheel, or on macOS ten points of a trackpad gesture.
func scrollUnit() float64 {
	if runtime.GOOS == "darwin" {
		return 10
	}
	return 40
}

var buttons = [...]struct {
	native ebiten.MouseButton
	button backend.MouseButton
}{
	{ebiten.MouseButtonLeft, backend.ButtonPrimary},
	{ebiten.MouseButtonRight, backend.ButtonSecondary},
	{ebiten.MouseButtonMiddle, backend.ButtonMiddle},
}

type heldKey struct {
	native ebiten.Key
	repeat time.Time // when to repeat next
}

// input turns Ebitengine's per-frame state into events.
type input struct {
	events  []backend.Event // reused every frame
	started bool
	x, y    float64
	down    [len(buttons)]bool // as last reported
	held    []heldKey
	changed []ebiten.Key
	runes   []rune
}

func (in *input) poll(scale float64, now time.Time) []backend.Event {
	in.events = in.events[:0]
	x, y := ebiten.CursorPositionF()
	if x, y = x/scale, y/scale; !in.started || x != in.x || y != in.y {
		in.started, in.x, in.y = true, x, y
		in.add(backend.Event{Kind: backend.EventPointerMove, X: x, Y: y})
	}
	for i, m := range buttons {
		for _, down := range edges(in.down[i],
			inpututil.IsMouseButtonJustPressed(m.native),
			inpututil.IsMouseButtonJustReleased(m.native),
			// Not IsMouseButtonPressed, which stays true for the whole frame
			// of a press even if the button was released again within it.
			inpututil.MouseButtonPressDuration(m.native) > 0) {
			in.down[i] = down
			in.add(backend.Event{Kind: backend.EventPointerButton, Button: m.button, Down: down})
		}
	}
	if paths := droppedFiles(ebiten.DroppedFiles()); len(paths) > 0 {
		for _, p := range paths {
			in.add(backend.Event{Kind: backend.EventDropFile, Text: p})
		}
		in.add(backend.Event{Kind: backend.EventDrop, X: x, Y: y})
	}
	if dx, dy := ebiten.Wheel(); dx != 0 || dy != 0 {
		in.add(backend.Event{Kind: backend.EventScroll, DX: -dx * scrollUnit(), DY: -dy * scrollUnit()})
	}
	in.pollKeys(now)
	if in.runes = ebiten.AppendInputChars(in.runes[:0]); len(in.runes) > 0 {
		in.events = insertText(in.events, string(in.runes))
	}
	return in.events
}

// droppedFiles returns the paths of the files and folders that the user dropped on the window.
//
// Ebitengine puts them into a file system that begins at the folder which contains all of them. If they
// come from several folders, for example from the results of a search, it also contains the folders
// between, which were not dropped themselves. Those are made up, so the system knows nothing about them.
func droppedFiles(dropped fs.FS) (paths []string) {
	if dropped == nil {
		return nil
	}
	var visit func(folder string)
	visit = func(folder string) {
		entries, _ := fs.ReadDir(dropped, folder)
		for _, e := range entries {
			file, ok := e.(ebiten.AbsPather)
			if !ok {
				continue
			}
			name := path.Join(folder, e.Name())
			if e.IsDir() {
				if info, err := fs.Stat(dropped, name); err == nil && info.Sys() == nil {
					visit(name)
					continue
				}
			}
			paths = append(paths, file.AbsPath())
		}
	}
	visit(".")
	return paths
}

// insertText adds entered text to the events of a frame. Ebitengine does not tell in which
// order keys and characters came. Somebody who types fast, or whose computer is slow, can
// press Enter in the same frame as the last letter, which must not get lost then.
func insertText(events []backend.Event, text string) []backend.Event {
	at := slices.IndexFunc(events, func(e backend.Event) bool {
		if e.Kind != backend.EventKey || !e.Down {
			return false
		}
		switch e.Key {
		case backend.KeyEnter, backend.KeyNumpadEnter, backend.KeyTab, backend.KeyEscape:
			return true
		}
		return false
	})
	if at < 0 {
		at = len(events)
	}
	return slices.Insert(events, at, backend.Event{Kind: backend.EventText, Text: text})
}

func (in *input) add(e backend.Event) { in.events = append(in.events, e) }

func (in *input) pollKeys(now time.Time) {
	in.changed = inpututil.AppendJustPressedKeys(in.changed[:0])
	in.changed = inpututil.AppendJustReleasedKeys(in.changed)
	for _, h := range in.held {
		if inpututil.KeyPressDuration(h.native) == 0 {
			in.changed = append(in.changed, h.native)
		}
	}
	if len(in.changed) == 0 && len(in.held) == 0 {
		return
	}
	mods := modifiers()
	// Modifiers have low numbers in no useful order, but a key that changes
	// together with them already sees them in mods.
	slices.Sort(in.changed)
	for _, k := range slices.Compact(in.changed) {
		if int(k) >= len(keys) || keys[k] == backend.KeyUnknown {
			continue
		}
		at := slices.IndexFunc(in.held, func(h heldKey) bool { return h.native == k })
		for _, down := range edges(at >= 0,
			inpututil.IsKeyJustPressed(k), inpututil.IsKeyJustReleased(k), inpututil.KeyPressDuration(k) > 0) {
			in.add(backend.Event{Kind: backend.EventKey, Key: keys[k], Down: down, Mods: mods})
			if at >= 0 {
				in.held = slices.Delete(in.held, at, at+1)
				at = -1
			}
			if down {
				at = len(in.held)
				in.held = append(in.held, heldKey{k, now.Add(repeatDelay)})
			}
		}
	}
	for i := range in.held {
		if h := &in.held[i]; now.After(h.repeat) {
			h.repeat = now.Add(repeatInterval)
			in.add(backend.Event{Kind: backend.EventKey, Key: keys[h.native], Down: true, Repeat: true, Mods: mods})
		}
	}
}

func modifiers() (m backend.Modifiers) {
	for _, k := range [...]struct {
		key ebiten.Key
		mod backend.Modifiers
	}{
		{ebiten.KeyShift, backend.ModShift}, {ebiten.KeyControl, backend.ModControl},
		{ebiten.KeyAlt, backend.ModAlt}, {ebiten.KeyMeta, backend.ModMeta},
	} {
		if ebiten.IsKeyPressed(k.key) {
			m |= k.mod
		}
	}
	return m
}

// edges reconstructs the presses (true) and releases (false) of a button or key
// during one frame from its state before and after and from what happened in
// between. Quick clicks often start and end within a single frame.
func edges(was, pressed, released, is bool) []bool {
	switch {
	case was != is:
		if is {
			return onlyDown
		}
		return onlyUp
	case pressed && released:
		if was {
			return upDown
		}
		return downUp
	}
	return nil
}

// Shared, so that input does not allocate.
var (
	onlyDown = []bool{true}
	onlyUp   = []bool{false}
	downUp   = []bool{true, false}
	upDown   = []bool{false, true}
)
