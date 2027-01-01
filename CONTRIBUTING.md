# Contributing

- [Setup](#setup)
- [Tests](#tests)
- [Documentation](#documentation)
- [Where things are](#where-things-are)
- [Adding a widget](#adding-a-widget)
- [Adding a style property](#adding-a-style-property)
- [Adding a theme](#adding-a-theme)
- [Changing the drawing contract](#changing-the-drawing-contract)
- [Style of the code](#style-of-the-code)
- [Commits](#commits)
- [Releases](#releases)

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

Fuzz tests try arbitrary input: stylesheets, text, sizes, keys and clicks. `go test` runs only their examples. After changes of
the compiler, layout, text or input, let them search for a minute, one after the other:

```sh
go test ./internal/stylecompiler -run xxx -fuzz FuzzCompile -fuzztime 1m
go test ./internal/layout -run xxx -fuzz FuzzCompute -fuzztime 1m
go test ./internal/text -run xxx -fuzz FuzzLayout -fuzztime 1m
go test ./ui -run xxx -fuzz FuzzTextField -fuzztime 1m
go test ./ui -run xxx -fuzz FuzzStyles -fuzztime 1m
go test ./examples/gallery -run xxx -fuzz FuzzUse -fuzztime 1m
go test -tags goreactgui_inspector ./internal/stylecompiler -run xxx -fuzz FuzzDeclarations -fuzztime 1m
```

If one fails, it writes the input into `testdata`. Fix the cause, and add the input to the examples of the test with `f.Add`. If a
process ends without a message, it may have used up the memory: try again with `-parallel 2`.

`TestLongRun` in the gallery uses all pages again and again, and checks that memory does not grow. To let it run for hours:

```sh
GOREACTGUI_LONGRUN=3h go test ./examples/gallery -v -run LongRun -timeout 4h
```

What only a person can find out is in [Testing by hand](docs/testing-by-hand.md).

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

## Documentation

Tests make sure that the documentation is right:

- `docs` compiles all examples and stylesheets, checks links, and that every component has an example.
- `internal/tutorial` follows the tutorials step by step. Its comment explains the marks in the text.
- `internal/docgen` writes `docs/reference` from the comments in the code. After changes of the public API: `go run ./internal/docgen`.
- `internal/docshots` takes the pictures from the examples, on Linux with Xvfb, xdotool and ImageMagick:
  `go run ./internal/docshots widgets slider`, or `tutorials` instead of `widgets`. Look at them before you commit.

Write for people who have never seen the framework: short sentences, code that can be copied, and what to do if something does not work.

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
   `ComponentWithProps`, like `TextField`.
3. Give it a name for stylesheets, and parts for what is inside. Mark the outer box as composite, so
   that `::part()` works. If it cannot work without certain layout properties, set them in
   `Computed.setDefaults` in `style/computed.go`.
4. Add rules to `themes/scss/core/_base.scss` for what it needs to be usable, and to `_controls.scss`
   for the design. Look at it in the blank theme, too.
5. Run `go generate ./themes`.
6. Test it in `ui`: mouse, keyboard, disabled, controlled value.
7. Show it in `examples/gallery`, and describe it in the [widget guide](docs/widgets/README.md), with an example and a
   picture. Add its names to [styling](docs/styling.md#styling-elements).
8. Run `go run ./internal/docgen`. It fails if a property has no comment.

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
   rules beyond that. End it with `@include finish;`, which contains what holds in every theme: plain and invalid fields,
   and high contrast. Colors that belong to the main color follow it with `follow()` from `core/_accent.scss`, so that
   somebody who changes only the main color gets it everywhere, in dark mode, too.
2. Add an entry file such as `themes/mytheme.scss`, a function in `themes/themes.go` and a line in
   `All`.
3. Run `go generate ./themes`, not an installed `greg`, because the tool contains the sources
   of the themes.
4. `go test ./internal/stylecompiler ./internal/greg ./ui ./examples/...` checks that all tokens are there, that nothing
   overflows, and that every text of the gallery is readable: also under the pointer, after a click and in menus.
5. Look at it in light and dark mode, and with high contrast: `go run ./internal/themesheet -theme "My Theme" -mode dark -contrast`,
   and with `-page more` for menus and dialogs.
6. Add it to `builtinThemes` in `internal/greg/make.go` and to `docs/themes.md`, and make its picture: `go run ./internal/docshots themes mytheme`.

Do not copy logos, icons or fonts of other products.

## Working on the inspector

Everything that belongs to [the inspector](docs/inspector.md) is in files with the build tag `goreactgui_inspector`: the window in
`inspector`, and what it needs from inside in `inspect.go` of `internal/engine`, `internal/scene`, `internal/runtime`, `style` and `ui`. Without
the tag, `inspect_off.go` replaces the few places that the framework calls by nothing. Keep it that way: nothing without the tag may
mention the inspector, and `TestInspector` in `internal/greg` looks for traces of it in finished programs.

```sh
go test -tags goreactgui_inspector ./inspector ./ui
```

To see it with your changes, use a project whose `go.mod` replaces GoReactGUI with your copy of the repository
(`go mod edit -replace github.com/mcisback/go-react-gui=/path/to/it`), and run `go tool greg dev -inspector` there.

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

## Releases

Publish a release only from a commit of `main` for which CI has succeeded. Once a version is public, Go keeps it forever. The workflow
`release.yml` checks this again, waits if CI is still running, and adds the programs for downloads only then. If a runner was the
problem and not the code, run the failed jobs again, and then the workflow.

Contributions are published under the [MIT license](LICENSE) of the project. If you add a dependency,
check its license and add it to [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).
