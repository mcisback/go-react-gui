# Contributing

- [Setup](#setup)
- [Tests](#tests)
- [Where things are](#where-things-are)
- [Adding a widget](#adding-a-widget)
- [Adding a style property](#adding-a-style-property)
- [Adding a theme](#adding-a-theme)
- [Changing the drawing contract](#changing-the-drawing-contract)
- [Style of the code](#style-of-the-code)
- [Commits](#commits)

## Setup

Go 1.25 or newer is all you need. The race detector also needs a C compiler.

```sh
git clone https://github.com/mcisback/go-react-gui
cd go-react-gui
go test ./...
go run ./examples/showcase
```

Read [Architecture](docs/architecture.md) before larger changes.

## Tests

```sh
go vet ./... && go test ./...
go test -race ./...
go run ./greg styles build -check themes examples
```

These need no display. The following open real windows:

```sh
GOREACTGUI_GUI=conformance go test -v -run Conformance ./backend/ebitengine
GOREACTGUI_GUI=conformance go test -v -run Conformance ./backend/sdl
```

Whether windows open in front of other applications can only be tested with another application. It is
part of CI on Windows and macOS:

```sh
go build -o fronttest.exe ./internal/fronttest
bash internal/fronttest/front.sh ./fronttest.exe front
bash internal/fronttest/front.sh ./fronttest.exe behind -behind
```

The conformance suite also writes to the clipboard. On a server, use `xvfb-run -s "-screen 0 1280x900x24" …`.

| Variable | |
| --- | --- |
| `GOREACTGUI_GUI=conformance` | run the conformance suite in windows |
| `GOREACTGUI_GUI=loop` | run the benchmarks that need the GPU |
| `GOREACTGUI_SASS=/path/to/sass` | compare the built-in Sass compiler with Dart Sass |

The tests of [greg](docs/greg.md) in `internal/greg` create real projects from the templates and use all generated code. They
take about ten seconds; `go test -short` leaves them out. To try a changed greg by hand:

```sh
go run ./greg new /tmp/Try -framework .
```

Behavior of components and widgets is tested in `ui`, through the headless backend: such tests
survive changes inside. Test packages below `internal` directly only for what is hard to reach from
there, such as line breaking.

If you touch evaluation, layout, styles or drawing, compare the benchmarks before and after:

```sh
go test -run xxx -bench . -count 5 ./ui ./style ./internal/layout
```

The numbers in the README are measured. Update them with your measurement, or leave them alone.

## Where things are

| Task | Place |
| --- | --- |
| a widget | `ui/widgets.go`, or a file of its own |
| hooks, reconciliation | `internal/runtime` |
| input, focus, painting, scrolling | `internal/scene` |
| frames, windows, popups | `internal/engine` |
| sizes and positions | `internal/layout` |
| selectors, cascade, themes at run time | `style` |
| what SCSS is accepted, and error messages | `internal/stylecompiler` |
| the look of the themes | `themes/scss` |
| turning commands into triangles, blur | `backend/mesh` |

## Adding a widget

1. **Try it as a component** with the public API first. If that works well, it may belong into
   [recipes](docs/recipes.md) instead. The framework itself should contain what needs access to its
   inside, or what nearly everyone needs.
2. Write it in `ui`, as a function that returns a `Node`. With hooks, it is a component behind
   `ComponentWith`, like `TextField`.
3. Give it a name for stylesheets, and parts for what is inside. Mark the outer box as composite, so
   that `::part()` works. If it cannot work without certain layout properties, set them in
   `Computed.setDefaults` in `style/computed.go`.
4. Add rules to `themes/scss/core/_base.scss` for what it needs to be usable, and to `_controls.scss`
   for the design. Look at it in the blank theme, too.
5. Run `go generate ./themes`.
6. Test it in `ui`: mouse, keyboard, disabled, controlled value.
7. Show it in `examples/showcase`, and describe it in [widgets](docs/widgets.md) and
   [styling](docs/styling.md#styling-elements).

## Adding a style property

1. Add a `Prop` and its name in `style/sheet.go`, and a field in `Computed`.
2. Handle it in `apply`, `Copy`, `Same` and `Mix` in `style/computed.go`; in `AffectsLayout`, if it
   moves anything; and in `inherit`, if it is inherited.
3. Parse it in `internal/stylecompiler`. Reject what is not supported, with a message that says what
   to do instead.
4. Use it in `internal/scene` or `internal/layout`.
5. Test the parser, the cascade and the effect, and add it to the
   [table](docs/styling.md#properties).

## Adding a theme

1. Copy the folder of a similar one in `themes/scss`. Start with its variables; most themes need few
   rules beyond that.
2. Add an entry file such as `themes/mytheme.scss`, a function in `themes/themes.go` and a line in
   `All`.
3. Run `go generate ./themes`, not an installed `greg`, because the tool contains the sources
   of the themes.
4. `go test ./internal/stylecompiler ./ui ./examples/...` checks that all tokens are there, that
   text has enough contrast, and that nothing overflows.
5. Look at it in light and dark mode: `go run ./examples/showcase -theme mytheme -mode dark`.

Do not copy logos, icons or fonts of other products.

## Changing the drawing contract

`backend` is public, and backends may live elsewhere. Add new kinds of commands, optional interfaces or
capabilities instead of changing existing ones, and describe them in the comments and in
[Writing a backend](docs/backends.md). Every new command needs a check in `backend/backendtest` that
compares pixels, and must pass on both backends.

`internal/scene`, `ui` and `style` must not import a backend. CI checks that.

## Style of the code

- `gofmt`, and no new dependency without a good reason. CGO is not an option.
- Comments say what the code cannot: reasons, limits, surprises. Exported names have one.
- Errors tell the reader what to do.
- Nothing fails silently. What a backend cannot do is an error or a documented fallback.
- Write documentation for people who do not know the framework yet. Go and SCSS blocks in the
  documentation are compiled by `go test ./docs`; see [`docs_test.go`](docs/docs_test.go) for how to
  declare what an excerpt leaves out.

## Commits

One commit per feature or fix, each of which builds and passes the tests. The first line says what
the commit does, in the imperative: "Add TextField", not "Added" or "Changes".

Contributions are published under the [MIT license](LICENSE) of the project. If you add a dependency,
check its license and add it to [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).
