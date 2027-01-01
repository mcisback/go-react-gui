# 12. Publishing

Your application works. Now others should be able to use it, without Go, without greg, and with a proper icon. This page goes from the project to files that you can put on a web site.

- [Step 1: a project to try it with](#step-1-a-project-to-try-it-with)
- [Step 2: name and version](#step-2-name-and-version)
- [Step 3: an icon](#step-3-an-icon)
- [Step 4: make the packages](#step-4-make-the-packages)
- [Step 5: try them](#step-5-try-them)
- [Step 6: let GitHub do it](#step-6-let-github-do-it)
- [Before you publish](#before-you-publish)
- [If greg package does not work](#if-greg-package-does-not-work)

## Step 1: a project to try it with

Take one of yours, or a new one:

<!-- run -->
```sh
greg new Postcard
cd Postcard
```

## Step 2: name and version

Open `greg.json`:

<!-- file: greg.json -->
```json
{
	"name": "Postcard",
	"id": "com.example.postcard",
	"version": "1.0.0"
}
```

| | |
| --- | --- |
| `name` | what people see in the Dock, in the menu and as the name of the file. It may contain spaces |
| `id` | the unmistakable name for the system, by custom your domain backwards. **Decide once, and never change it**: otherwise, systems take the next version for another application |
| `version` | up to three numbers. Increase it for every release |

## Step 3: an icon

Draw a picture with **1024 × 1024 pixels**, and save it as PNG. A simple shape on a plain background looks best, because the icon is often only as large as a fingernail. Then:

```sh
greg icon ~/Pictures/postcard.png
```

It becomes `icon.png` in the project. All other sizes are made from it, and on macOS it gets the usual round corners. Start `greg dev` and look at the Dock or the task bar.

## Step 4: make the packages

<!-- run -->
```sh
greg test                               # first make sure that it works
greg package -target macos              # all Macs, in one application
greg package -target windows            # Windows
greg package -target linux              # Linux
```

You can make all of them on your computer, whatever system it has; `-target all` does it at once, and [there are more targets](../greg.md#building-and-packaging). The folder `dist` now contains:

| | |
| --- | --- |
| `macos/Postcard.app` | an application for macOS. It is a folder, which the Finder shows as one file |
| `windows/Postcard.exe` | an application for Windows, with its icon inside |
| `linux/postcard-linux-amd64` | a folder with the program, a menu entry, icons and `install.sh` |

Each of them is about 10 MB, or 20 for all Macs together, and contains everything: your code, the fonts, the styles, and the graphics library.

Would you like a setup program for Windows, or a `.deb` for Linux? Add `-installer`; see [Installers](../packaging.md#installers).

To send them, make archives: `.zip` for Windows and macOS, `.tar.gz` for Linux. For macOS, use `ditto -c -k --keepParent Postcard.app Postcard.zip` on a Mac.

## Step 5: try them

Best on a computer without Go:

- **macOS:** drag `Postcard.app` into the folder *Applications*, and open it. An application from the internet is refused at first, because it is not signed. For yourself: right click, *Open*, or *System Settings → Privacy & Security → Open Anyway*.
- **Windows:** double click `Postcard.exe`. Windows may warn as well: *More info → Run anyway*.
- **Linux:** run `./install.sh` in the folder. The application appears in the menu. `./install.sh --remove` removes it.

**To avoid the warnings**, applications need a signature that proves who you are. [Signing your application](../signing.md) explains what it costs, whether you need it, and every step.

## Step 6: let GitHub do it

If your code is on GitHub, a workflow can test it on every change, and make the packages whenever you publish a version. Save this as `.github/workflows/release.yml`:

```yaml
name: Release
on:
  push:
    tags: ["v*"]
permissions:
  contents: write
jobs:
  packages:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go tool greg test
      - run: |
          version=${GITHUB_REF_NAME#v}
          go tool greg package -version "$version" -target macos,windows,linux
          cd dist
          (cd windows && zip -r ../Postcard-windows.zip Postcard.exe)
          (cd macos && zip -r ../Postcard-macos.zip Postcard.app)
          tar czf Postcard-linux.tar.gz -C linux postcard-linux-amd64
      - run: gh release create "$GITHUB_REF_NAME" dist/*.zip dist/*.tar.gz --generate-notes
        env:
          GH_TOKEN: ${{ github.token }}
```

Then publish a version:

```sh
git tag v1.0.0
git push origin v1.0.0
```

A few minutes later, there is a release with three files. `go tool greg` is the greg that your project has noted in `go.mod`, so nothing needs to be installed on the server.

## Before you publish

- [ ] `greg test` passes, and `greg doctor` finds no problems.
- [ ] The name, the identifier and the version in `greg.json` are right.
- [ ] You have tried the package itself, not only `greg dev`.
- [ ] The application saves its data in `os.UserConfigDir()`, not in the current folder. When it is opened from the Dock or the menu, the current folder is not the one you expect.
- [ ] It looks good in dark mode, and in a small window.
- [ ] You include [the licenses](../../THIRD_PARTY_LICENSES.md) of the software that it contains.

<!-- check -->

## If greg package does not work

`greg doctor` finds most problems. Without greg, Go alone makes a working program, only without an icon in the Explorer or the Finder:

```sh
go build -ldflags "-s -w" -o Postcard .                                          # this system
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o Postcard.exe .
GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w" -o Postcard-macos .
```

All details about packages are in [Icon and packaging](../packaging.md).

---

🎉 **Now others can use what you have made.** One more thing that many applications need is drag and drop: the last tutorial builds [a board with cards](13-board.md). After that, the [widget guide](../widgets/README.md) and the [recipes](../recipes.md) are the pages that you will need most. If you make something, we would love to see it: open an
[issue](https://github.com/mcisback/go-react-gui/issues) with a picture.
