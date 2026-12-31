# Architecture

This page is for people who work on the framework. To use it, read
[Components, state and effects](components.md) instead.

- [Packages](#packages)
- [A frame](#a-frame)
- [An example: a click](#an-example-a-click)
- [Decisions](#decisions)
- [Backend: Ebitengine](#backend-ebitengine-2107)
- [Backend: SDL](#backend-sdl-3422)

## Packages

```text
ui                              public API: components, hooks, styles, widgets, Run
├── internal/engine             lifecycle of a frame, windows and popups; implements backend.Application
│   ├── internal/runtime        component identity, reconciliation, hooks, scheduling
│   └── internal/scene          retained boxes, text and images; painting; input; textures
│       ├── internal/layout     flexbox-like layout
│       ├── internal/text       fonts, shaping, line breaking
│       └── internal/glyph      texture with drawn glyphs
└── backend                     public contract: commands, events, host interfaces
    ├── backend/ebitengine      a single window, written in Go; the only package that imports Ebitengine
    ├── backend/sdl             default backend: several windows, native popups and dialogs, Wayland
    ├── backend/headless        records output and simulates input, for tests
    ├── backend/backendtest     conformance suite for all backends
    └── backend/mesh            commands to triangles, for use by backends
style                           stylesheets as Go data, matching and computing styles
widgets                         ready-made components, made with the public functions of ui
charts, files                   charts, and components for looking at folders
icons                           icons as paths
themes                          the built-in themes; sources in themes/scss
greg                            the command line tool, in internal/greg: templates, generators, "greg dev"
├── internal/stylecompiler      SCSS to Go
└── internal/packager           applications to install
cmd/goreactgui                  the former name of greg
internal/docgen, docshots       the reference and the pictures of the documentation
internal/tutorial               follows the tutorials in tests
geom                            points, sizes and rectangles
```

Dependencies point downwards only. `runtime` knows nothing about boxes: it drives
a `Host` interface that `scene` implements. `layout` knows nothing about components.
The core uses the contract in `backend` but no implementation: `ui` mentions
SDL, or Ebitengine where SDL is not included, only in `default_backend*.go`. The build tag
`nodefaultbackend` removes that, and CI checks that nothing else depends on a backend. All tests in `ui` run on the headless backend.

The original outline had separate packages for reconciler, scheduler and events.
The first two operate on the same private data as the runtime, and event dispatch
on the same tree as the scene, so splitting them would only have exported internals.

## A frame

`Engine.Frame` runs once per displayed frame. Every step is skipped if nothing it
depends on has changed.

1. **Input** is applied to the scene. Handlers typically set state, which marks the
   owning component as dirty.
2. **Evaluation.** Dispatched functions run, then dirty components are evaluated,
   parents first. The new nodes are reconciled with the retained instances.
3. **Commit.** Changed child lists are passed to the scene. Then effects run: all
   cleanups first, then the new effects, children before parents. If they set
   state, steps 2 and 3 repeat before anything is shown, up to ten times.
4. **Styles** are computed for elements whose names, states, surroundings or theme
   changed, and running animations advance.
5. **Layout**, if any layout style, text or child list changed.
6. **Painting** creates a new list of drawing commands if anything visible changed.
7. **Drawing.** The backend receives the complete list, turns it into triangles and
   submits them. It keeps the list and can draw it again without asking.

Between several input events in one frame, steps 2 to 5 run as well, so that an
event is never delivered to something an earlier event removed.

## An example: a click

What happens when somebody clicks "Increment" in the counter:

1. The backend reports two events, `EventPointerButton` down and up, and calls `View.Frame`.
2. `scene.PointerDown` finds the nodes at the position and marks them as pressed. If a rule contains
   `:active`, the button gets a new style.
3. `scene.PointerUp` calls `OnClick`, first of the button and then of the boxes around it, until one
   stops the event. The handler of the application calls `count.Update`.
4. `Update` swaps the value and calls `Instance.Invalidate`, which adds the component to the list of
   the runtime and wakes the window.
5. `Runtime.Flush` evaluates `Counter`. `reconcileChildren` finds the same instances as before and
   updates each with its new props.
6. The scene compares the props of each node. Only the text differs, so it marks that node for layout
   and the scene for painting.
7. `scene.UpdateLayout` measures what changed. Sizes of all other nodes come from their caches.
8. `scene.Paint` writes the complete list of commands. The new digit is drawn into the glyph
   texture if it was not there yet.
9. The backend draws the list.

After that, nothing is dirty, and following frames end after some comparisons.

## Decisions

**One retained command list per frame.** The backend gets a slice of plain values
(at most 136 bytes each) through a single call. There is no begin, submit and end, because
backends with callbacks such as Ebitengine decide themselves when to draw. Keeping the
list also lets them repaint an uncovered window without involving the framework.

**Textures belong to the framework, their GPU copies to the backend.** `scene` counts the
nodes that show a bitmap and creates or destroys its texture accordingly.

**Text belongs to the framework.** It is shaped with go-text and drawn into one texture per
window, so that it looks and wraps the same everywhere and backends need no font code. The
texture also contains a white spot for shapes. Most windows are therefore drawn with a
single draw call. Glyphs are drawn at four horizontal positions within a pixel, which keeps
small text evenly spaced.

**One component tree, several windows.** `SubWindow` and `Popup` are portals: nodes whose
children belong to another scene. The runtime does not know about them, so state, context
and effects simply work across windows. The engine compares the portals in the tree with the
open views after every evaluation and opens or closes what differs. A popup becomes a window
of the system if the backend can do that, and otherwise a scene that is painted on top of its
parent. The same code routes the events in both cases.

**Explicit hook ids.** Without call-order rules, hooks can be conditional, and
mistakes such as a repeated id can be named precisely. State lives until the
component is removed; an effect ends when an evaluation no longer reaches it.

**State is stored in atomics.** `Get` always returns the latest value, also on
other goroutines and right after `Set`. `Update` uses compare-and-swap, so it holds
no lock while calling application code. The price is that a background update
during an evaluation can show one component a newer value than another; both are
evaluated again before the next frame, so this does not last. Use `Dispatch` to
make several updates appear together.

**Component identity** is the function's entry point plus the type of its props.
Finding the entry point is the one place where evaluation relies on `reflect`.
Closures created by the same function literal therefore count as the same component,
which is what makes locally defined components work.

**Three kinds of invalidation.** A dirty component, a dirty layout node and a dirty
picture are tracked separately. Hovering a button only repaints. An evaluation whose
result is identical does not even do that.

**Layout** measures (cached per node, no side effects) and then arranges. Width is
offered to children as an upper bound, so text wraps; height is unbounded unless
fixed, so content is never squeezed silently. Items do not shrink by default. Text
is the exception: it gives way in rows, but never loses lines in columns.

**Shapes as triangles.** Edges are antialiased by a one-pixel transparent rim
instead of shaders or multisampling.

**Styles live in the scene.** Components only name their elements. Hovering, transitions,
breakpoints and theme changes therefore never evaluate components, and state survives a change of
the theme by itself. Theme and style scope reach the elements as a context that the
runtime hands to its host, without extra boxes in the layout.

**Compiled stylesheets are Go literals.** They need no decoding at startup, tools show their
differences, and the linker drops themes that are not used.

**Effects are built from triangles.** `mesh.Compositor` implements layers and blur with nothing but
textured triangles and additive blending, for every backend that provides the few methods of
`mesh.Device`. Blur is a separated gaussian on a reduced picture. Its result agrees with the exact
curve within the tolerance of the conformance suite, on both backends.

**Scrolling moves boxes after the layout.** The scene places the content and the thumb of a scrolling
box itself, so turning the wheel neither evaluates components nor lays anything out.
`scene.Scroller` holds the position.

**Custom drawing becomes triangles.** `ui.Painter` turns lines, curves and areas into one mesh with
smooth edges, which is a command like any other. Icons use the same way instead of textures: they need
no cache, and are sharp at every size and while they are transformed.

**Large collections.** `ui.VirtualList` learns from the scene which part is visible, and evaluates rows only when
that moves by several of them. If the layout leads to further updates, the engine repeats both within the
same frame, so nobody sees an empty row.

**A text field is a component around an editable text.** `ui.TextField` keeps the caret, the selection
and the history, and decides what keys do. The scene knows where characters are: it paints caret and
selection, and finds the character under the pointer. The caret stops blinking after some seconds,
so that a window with a focused field becomes idle, too.

**Idle windows.** While something happens, frames follow the display's refresh rate.
After 30 quiet frames the backend switches to a mode that blocks until an event
arrives; `Wake` interrupts it from any goroutine. That mode is marked as deprecated in
Ebitengine 2, which recommends skipping draws instead, but skipping alone kept
using 7.5 % of a core in our test, against 0 % for blocking. If the mode ever
disappears, only `host.pace` has to change.

## Backend: Ebitengine 2.10.7

Verified in its source and by building:

- Builds with `CGO_ENABLED=0` for Windows, macOS and Linux, on amd64; also for
  macOS and Linux on arm64. System libraries are loaded at run time.
- It opens one window per process and can run only once.
- Key repeats are not reported; the backend generates them.
- `inpututil` and `IsMouseButtonPressed` treat a button as pressed for the whole tick
  in which it went down, even if it was released again. `edges` accounts for it.
- Skipping draws also skips presenting. Without a compositor, uncovered parts of the
  window then keep stale contents, so the backend repaints when it is woken up.

For text fields, `exp/textinput.Composer` offers IME sessions on Windows, macOS and
Linux (through XIM). The package is experimental, so it should stay inside the
backend. Ebitengine has no accessibility tree, which needs separate, CGO-free code
for each operating system.

It has no clipboard API either. The backend uses `golang.design/x/clipboard`, which is
pure Go on all three systems. Reading can depend on another application responding, so
the backend gives up after a second instead of freezing the window. On X11 the library
cannot transfer large texts in parts, so the backend reports an error for them.

## Backend: SDL 3.4.22

The binding covers only the functions in use and is part of this repository. The existing
Go bindings bundle SDL 3.4.0, which crashed on one of two Wayland compositors in our tests.

- With XInput2, SDL reports each click twice under X11 window managers that use clicks to
  focus windows. The backend turns XInput2 off, which costs smooth scrolling and touch there.
- Windows and macOS do not return to the event loop while the user resizes a window. The
  backend draws from an event callback during that time. This has not been tried yet.
- Only the main window waits for the display when presenting. Otherwise several windows
  would slow each other down.
- Message boxes block all windows, so the backend first lets the system redraw whatever a
  closed menu covered.
- Wayland refuses menus and clipboard changes that do not follow from user input.
