# Writing a backend

A backend opens the window, reports input and draws. It implements the interfaces
of the public package [`backend`](../backend), can live in its own repository, and is
selected in one place:

<!-- given: func App(ctx ui.Context) ui.Node { return nil } -->
<!-- given: var custom struct{ New func() backend.Backend } -->

```go
ui.Run(ui.WindowOptions{Title: "App", Backend: custom.New()}, App)
```

Components, layout, styling and application code do not change. Without the
`Backend` field, the framework uses SDL. To leave SDL out of the binary
altogether, build with `-tags nodefaultbackend`.

Three implementations serve as examples: [`backend/sdl`](../backend/sdl) owns its event loop
and supports everything, [`backend/ebitengine`](../backend/ebitengine) is driven by callbacks,
and [`backend/headless`](../backend/headless) shows the bookkeeping without any graphics.

## Steps

1. Implement `Backend`: `Name`, `Capabilities` and `Run`.
2. In `Run`, open the window and enter the native loop.
3. Implement `Host`, the object that is handed to the application: images (`Textures`),
   the window (`Window`) and `Wake`.
4. Translate native input to `Event` values.
5. Draw `Command` values.
6. Run the conformance suite.

## Lifecycle

<!-- given: var app backend.Application -->
<!-- given: var host backend.Host -->
<!-- given: var input backend.Input -->
<!-- given: var closed, contentsLost bool -->
<!-- given: func draw([]backend.Command) {} -->
<!-- given: func present() {} -->
<!-- given: func waitForInputOrWake() {} -->
<!-- given: func setCursor(backend.Cursor) {} -->

```go
app.Start(host) // once, when the window and the GPU can be used
for !closed {
	out := app.Frame(&input)
	if out.Changed || contentsLost {
		draw(out.Commands)
		present()
	}
	setCursor(out.Cursor)
	waitForInputOrWake() // or for the next refresh of the display
}
app.Stop() // once, on every way out after Start
```

- The backend owns the loop. If a library insists on callbacks, as Ebitengine does,
  call `Frame` from its update callback and draw in its draw callback.
- `Start`, `Frame`, `Stop` and all methods of `Host` run on one goroutine. Only `Wake` may
  come from others, at any time, and must not get lost: if it is called just before
  the loop goes to sleep, the loop must not sleep.
- `Frame` is cheap if nothing happened (about 10 ns), but a backend that blocks while
  idle uses no power at all. After activity, keep going at the refresh rate for a moment.
- After `CloseWindow` or a click on the close button, finish the frame and return `nil`
  from `Run`.

## Coordinates and drawing

- Everything is in logical units, with the origin at the top left and y pointing down.
  Multiply by the scale of the display and draw at the physical resolution.
- Round the *edges* of rectangles to physical pixels, not position and size.
- Colors are sRGB with straight alpha, blended source-over in sRGB space, not linearly.
- Commands are drawn in order. `KindClip` replaces the previous clip instead of
  intersecting it, so no stack is needed. Each frame starts without a clip.
- The framework shapes text and draws glyphs into a texture. `KindText` is a list of
  rectangles to copy from it, pixel by pixel and without filtering. A backend never deals
  with fonts.
- Shapes name the same texture, whose top-left corner is white, so that shapes and text
  can be drawn together. Backends may ignore that.
- `KindStroke` and `KindFill` can have a `Gradient`.
- `KindHole` stands directly before a `KindShadow` and is the shape in which that shadow is not drawn, because the element
  above it is translucent. A backend that skips it draws the shadow there, too.
- `KindBackdrop` blurs what is behind an element, and bends it like a lens in a rim as wide as `Bend`. `mesh.Compositor`
  does both.
- `KindMesh` is a list of triangles with a color per corner. Custom drawing, icons and curves use it.
- Skip commands of an unknown `Kind`; later versions may add some.

The comments in [`backend/command.go`](../backend/command.go) define each command.
Package [`backend/mesh`](../backend/mesh) does most of the work. `mesh.Compositor` turns the list of
commands into triangles with vertex colors and texture coordinates, in as few draw calls as
possible, and implements layers, blur and transformations. A backend implements `mesh.Device`: draw
textured triangles with premultiplied alpha, normally or additively, inside a clip rectangle, to
the window or to a texture. It needs no shaders of its own. A backend without render targets can
use `mesh.Builder` alone and leave `Capabilities.Layers` unset.

## Ownership

| Resource | Owner | Lifetime |
| --- | --- | --- |
| Command list | framework | Unchanged until the next call of `Frame`. May be drawn repeatedly, must not be modified. |
| `Input` and its events | backend | May be reused as soon as `Frame` returns. |
| Textures | framework | From `CreateTexture` to `DestroyTexture`. One for glyphs per window, and one per bitmap and window, created when first visible and destroyed when no component shows the bitmap anymore. They are valid only in the window whose `Host` created them. |
| GPU copies, render targets | backend | Release them when the window closes, including textures that still exist. |

`DestroyTexture` is called during `Frame`, or during `Stop`. A texture is not used by the
commands that this frame returns, but may be in use by those of the previous one. If the
GPU loses textures, set `Input.TexturesLost`; the framework then creates them again under
new handles.

## Several windows and popups

These are optional. A `Host` that is a `WindowOpener` can open further windows, each with
its own `Application`, `Host`, frames and textures, all on the same UI thread:

- `OpenWindow` returns errors immediately but calls `Start` only after the current frame.
- `Wake` of a host asks for a frame of that window. The framework wakes other windows when
  a change concerns them.
- The close button only sends `EventCloseRequest`. The application answers with
  `CloseWindow`, or not at all. Closing a window closes the ones opened from it.
- Windows open in front of those of other applications and get the focus, unless `WindowOptions.BehindCurrentWindows`
  is set. They are not pinned there. [`internal/fronttest`](../internal/fronttest) checks that.
- `WindowOptions.Icon` makes the icon in the sizes that the backend asks for. If it is nil, leave the icon to
  the system: it knows that of the package. [`internal/icontest`](../internal/icontest) checks the result.
- Popups (`WindowOptions.Popup`) have no decorations and a transparent background, and are
  positioned relative to their parent. The framework decides when to dismiss them, for
  which it needs `EventFocusLost` when the whole application loses the focus. Without the
  `Popups` capability it draws popups inside the window itself.

`Dialogs`, `TextInput`, `SystemMenu` and `Raiser` are optional as well. So is `WindowFinder`: a `Host` that knows where the windows are lets the
user drag something from one to another. Return nil if the system does not tell.

## Input

- Report events in the order in which they happened. A click may begin and end within one
  frame; both events must be there.
- While a button is held, keep reporting moves outside of the window.
- `Key` stands for a position on a US keyboard. Report repeats with `Repeat` set.
- Characters are reported separately as `EventText`, after layout, dead keys and input
  methods had their say.
- If the backend can show what an input method is working on, it reports that as `EventCompose`, and an
  empty one at the end. `SetTextInput(false, …)` directly followed by `true` means that the input method starts anew.
- If the user drags files of another application over the window, report `EventDragOver` for each movement, and then either
  `EventDragLeave`, or `EventDropFile` for each path and `EventDrop`. Set the capability `FileDrop`. A backend that only
  learns of the drop leaves the first one out.
- Scrolling is positive towards the end of the content. One notch of a wheel is about
  40 units.

## Capabilities

Report only what works. `Clipboard`, `Dialogs` and `OffscreenRender` must match whether the
host implements `Clipboard`, `Dialogs` and `Capturer`; the conformance suite checks that. The framework
refuses images that are larger than `MaxTextureSize` with an error, and applications see
`ui.ErrUnsupported` where something is missing. `CustomShaders` is informative: the
contract has no operations for it yet.

## Conformance

<!-- given: var t *testing.T -->

```go
for _, r := range backendtest.Check(custom.New()) {
	if r.Err != nil {
		t.Errorf("%s: %v", r.Name, r.Err)
	}
}
```

The suite opens windows for about two seconds. It checks the lifecycle, `Wake` while
idle, textures, window functions, and further windows and popups if supported. If the host is a `Capturer`, it
also compares the pixels of every command, which makes implementing it worthwhile. Native
input cannot be simulated portably, so try `examples/input` by hand as well.

Many window libraries only work on the main goroutine, where tests do not run. Call
`Check` from `TestMain` in that case, like
[`backend/ebitengine/main_test.go`](../backend/ebitengine/main_test.go).
