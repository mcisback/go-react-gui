# The same application with five frameworks

A window with a text and a button that counts, made with GoReactGUI, Electron, Tauri, Wails and Fyne. The numbers in the
[README](../../README.md#the-same-application-measured) come from here.

```sh
./build.sh /tmp/comparison       # builds all of them; the comment in the script says what is necessary
./measure.py /tmp/comparison     # needs Xvfb
```

- All are built for release and without debug information, with the settings that their documentation recommends. The profile for Rust is
  the one that Tauri recommends for small applications.
- `measure.py` waits until the content is visible, not only the window. It counts the memory of all processes, and what they share only once.
- It works on Linux only, on a virtual display that draws in software. With a graphics card, or on another system, the numbers are different.
- The versions are fixed in `build.sh`, the `go.mod` files and `Cargo.toml`.

You see something that is unfair to one of them? Please open an issue.
