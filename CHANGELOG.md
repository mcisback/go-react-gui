# Changelog

Versions follow [Semantic Versioning](https://semver.org). Before 1.0, a new minor version (0.2, 0.3, …)
may change the API; changes that break applications are listed here.

## 0.1.0 (2026-12-31)

The first release. It is a preview: the framework is tested automatically on Windows, macOS and Linux,
but has hardly been used by hand yet.

### What it contains

- **Components** with typed props, state, effects, memos, refs, context and keyed lists. State can be
  changed from any goroutine. A panic in a component is contained.
- **Widgets:** `Text`, `Button`, `TextField`, `Checkbox`, `Switch`, `Radio`, `Image`, `ScrollView`,
  `Row`, `Column`, `Box`, `Popup`, `SubWindow` and more.
- **Layout** like flexbox.
- **Themes:** Shadcn in four gray tones, Bootstrap 4, Bulma, macOS, Windows 11 and a blank one, each
  light and dark, with density, accent color and reduced motion.
- **Stylesheets** in SCSS, compiled to Go by the tool `goreactgui`, with private stylesheets for
  components, media queries, transitions, keyframes, gradients, shadows and blur.
- **Input:** pointer capture, keyboard focus, shortcuts for the whole window, clipboard.
- **Two backends:** SDL 3, the default, with several windows, native dialogs and Wayland; and Ebitengine,
  with one window. Neither needs CGO.
- **Tests without a display,** through the backend `headless`.
- **Documentation** and nine example applications.

### Known gaps

- No accessibility: screen readers see nothing.
- No text area, dropdown, tabs or tables; no virtualized lists.
- The built-in fonts cover Latin, Greek and Cyrillic. System fonts and color emoji are not supported.
- Absolute positioning, wrapping lines and grids are missing.

The README has the [complete list](README.md#limitations).
