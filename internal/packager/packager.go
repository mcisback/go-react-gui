// Package packager builds applications in the form in which they are installed: as an application
// bundle for macOS, a program with an icon for Windows, and a folder with a menu entry for Linux.
package packager

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"unicode"

	"github.com/mcisback/go-react-gui/internal/appicon"
)

// Options describes the application. Only Package is required.
type Options struct {
	Package string // the main package, such as "."
	Name    string // shown to users; the default is the name of the package
	ID      string // such as com.example.notes; the default is made from the import path
	Version string // such as 1.2.3
	Icon    string // the default is icon.png in the package, or else the logo of GoReactGUI
	OS      string // darwin, windows or linux
	Arch    string // for Go, or Universal for both kinds of Macs
	Output  string // a folder
	Tags    string // for go build
	LDFlags string // for go build
}

// app is an application whose options are complete.
type app struct {
	Options
	program string // the name of the file
	icon    image.Image
	builtin bool // the icon is the default one
}

func (a *app) icons(sizes []int) []*image.NRGBA {
	return appicon.Sizes(a.icon, a.builtin, a.OS, sizes...)
}

var (
	idPattern      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*(\.[A-Za-z0-9][A-Za-z0-9-]*)+$`)
	versionPattern = regexp.MustCompile(`^\d{1,5}(\.\d{1,5}){0,2}$`)
	majorPattern   = regexp.MustCompile(`^v\d+$`)
)

// Build builds and packages the application. It returns the path of the result.
func Build(o Options) (string, error) {
	a, err := prepare(o)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(a.Output, 0o777); err != nil {
		return "", err
	}
	// Everything is made in a temporary folder next to the result, so that a failure leaves an
	// earlier package as it is.
	temp, err := os.MkdirTemp(a.Output, ".package-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temp)
	program := filepath.Join(temp, "program")
	if err := a.compile(program); err != nil {
		return "", err
	}
	var name string
	switch a.OS {
	case "darwin":
		name, err = a.bundle(temp, program)
	case "windows":
		name, err = a.windows(temp, program)
	default:
		name, err = a.linux(temp, program)
	}
	if err != nil {
		return "", err
	}
	result := filepath.Join(a.Output, name)
	return result, replace(filepath.Join(temp, name), result)
}

// prepare fills in the defaults and checks everything that does not need the compiler.
func prepare(o Options) (*app, error) {
	a := &app{Options: o}
	a.OS, a.Arch = cmp.Or(a.OS, runtime.GOOS), cmp.Or(a.Arch, runtime.GOARCH)
	a.Output, a.Version = cmp.Or(a.Output, "dist"), cmp.Or(a.Version, "1.0.0")
	if a.OS != "darwin" && a.OS != "windows" && a.OS != "linux" {
		return nil, fmt.Errorf("packages for %q are not supported, only for darwin, windows and linux", a.OS)
	}
	if !versionPattern.MatchString(a.Version) {
		return nil, fmt.Errorf("the version %q must consist of up to three numbers, such as 1.2.3", a.Version)
	}
	if err := CheckTags(a.Tags); err != nil {
		return nil, err
	}
	list := exec.Command("go", "list", "-f", "{{.Name}}\n{{.ImportPath}}\n{{.Dir}}", "-tags", a.Tags, "--", a.Package)
	arch := a.Arch
	if arch == Universal {
		arch = "arm64"
	}
	list.Env = append(os.Environ(), Target(a.OS, arch)...)
	list.Stderr = os.Stderr
	out, err := list.Output()
	if err != nil {
		return nil, fmt.Errorf("go list %s: %w", a.Package, err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 3 {
		return nil, fmt.Errorf("%s must be a single package", a.Package)
	}
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	if lines[0] != "main" {
		return nil, fmt.Errorf("%s is not a program, but the package %s", a.Package, lines[0])
	}
	importPath, dir := lines[1], lines[2]
	if importPath == "command-line-arguments" {
		return nil, errors.New("give the folder of the program instead of its files")
	}

	if a.Name == "" {
		a.Name = nameOf(importPath)
	}
	if strings.ContainsFunc(a.Name, func(r rune) bool { return unicode.IsControl(r) || strings.ContainsRune(`/\:*?"<>|`, r) }) ||
		strings.Trim(a.Name, ". ") != a.Name {
		return nil, fmt.Errorf("the name %q cannot be the name of a file", a.Name)
	}
	if a.program = words(a.Name); a.program == "" {
		a.program = cmp.Or(words(nameOf(importPath)), "app")
	}
	if a.ID == "" {
		a.ID = IDOf(importPath)
	}
	if !idPattern.MatchString(a.ID) {
		return nil, fmt.Errorf("the identifier %q must look like com.example.notes, with letters, digits and hyphens", a.ID)
	}

	data := appicon.Default
	file := a.Icon
	if file == "" {
		file = filepath.Join(dir, "icon.png")
		if _, err := os.Stat(file); errors.Is(err, fs.ErrNotExist) {
			file = ""
		}
	}
	if a.builtin = file == ""; !a.builtin {
		if data, err = os.ReadFile(file); err != nil {
			return nil, err
		}
	}
	if a.icon, err = appicon.Decode(data); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return a, nil
}

// nameOf returns the name for an import path: github.com/me/my-notes/v2 is "My Notes".
func nameOf(importPath string) string {
	base := path.Base(importPath)
	if dir := path.Dir(importPath); majorPattern.MatchString(base) && dir != "." {
		base = path.Base(dir)
	}
	parts := strings.FieldsFunc(base, func(r rune) bool { return r == '-' || r == '_' || r == '.' })
	for i, p := range parts {
		r := []rune(p)
		parts[i] = string(unicode.ToUpper(r[0])) + string(r[1:])
	}
	return strings.Join(parts, " ")
}

// IDOf returns the identifier for an import path: github.com/me/notes is com.github.me.notes.
func IDOf(importPath string) string {
	parts := strings.Split(importPath, "/")
	if last := len(parts) - 1; last > 0 && majorPattern.MatchString(parts[last]) {
		parts = parts[:last]
	}
	var id []string
	if host := strings.Split(parts[0], "."); len(host) > 1 {
		for i := len(host) - 1; i >= 0; i-- {
			id = append(id, host[i])
		}
		parts = parts[1:]
	} else {
		id = []string{"local"}
	}
	id = append(id, parts...)
	clean := id[:0]
	for _, p := range id {
		if p = words(p); p != "" {
			clean = append(clean, p)
		}
	}
	return strings.Join(clean, ".")
}

// words turns a text into lower-case letters and digits with hyphens between them.
func words(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	}), "-")
}

// Target returns the variables with which the go command compiles for a system. Applications need
// no C compiler. For another system, the one of this computer would only fail, so it is not used
// unless CC names a suitable one.
func Target(goos, arch string) []string {
	env := []string{"GOOS=" + goos, "GOARCH=" + arch}
	if (goos != runtime.GOOS || arch != runtime.GOARCH) && os.Getenv("CC") == "" {
		env = append(env, "CGO_ENABLED=0")
	}
	return env
}

// Universal is an application for Macs with Apple silicon and with Intel processors.
const Universal = "universal"

// Compile calls build for the processors of the target, and joins the results if there are two.
func Compile(goos, arch, to string, build func(to string, env []string) error) error {
	if arch != Universal {
		return build(to, Target(goos, arch))
	}
	if goos != "darwin" {
		return fmt.Errorf("only applications for macOS can be universal")
	}
	var parts [][]byte
	for _, arch := range []string{"amd64", "arm64"} {
		part := to + "-" + arch
		if err := build(part, Target(goos, arch)); err != nil {
			return err
		}
		data, err := os.ReadFile(part)
		if err != nil {
			return err
		}
		os.Remove(part)
		parts = append(parts, data)
	}
	whole, err := join(parts)
	if err != nil {
		return err
	}
	return os.WriteFile(to, whole, 0o755)
}

func (a *app) compile(to string) error {
	flags := "-s -w -X github.com/mcisback/go-react-gui/ui.packagedID=" + a.ID
	if a.OS == "windows" {
		flags += " -H windowsgui" // no console
	}
	if a.LDFlags != "" {
		flags += " " + a.LDFlags
	}
	return Compile(a.OS, a.Arch, to, func(to string, env []string) error {
		build := exec.Command("go", "build", "-trimpath", "-tags", a.Tags, "-ldflags", flags, "-o", to, "--", a.Package)
		build.Env = append(os.Environ(), env...)
		build.Stdout, build.Stderr = os.Stderr, os.Stderr
		if err := build.Run(); err != nil {
			return fmt.Errorf("go build %s: %w", a.Package, err)
		}
		return nil
	})
}

// marker is in every folder that this package makes, so that it only ever replaces those.
const marker = ".goreactgui-package"

// replace moves a finished package to its place.
func replace(from, to string) error {
	old, err := os.Lstat(to)
	if err == nil && old.IsDir() {
		mark := filepath.Join(to, marker)
		if strings.HasSuffix(to, ".app") {
			mark = filepath.Join(to, "Contents", "Resources", marker)
		}
		if _, err := os.Stat(mark); err != nil {
			return fmt.Errorf("%s exists and was not made by this tool; move it away first", to)
		}
		if err := os.RemoveAll(to); err != nil {
			return err
		}
	}
	return os.Rename(from, to)
}

// tree writes files with their folders. Names use slashes.
func tree(root string, files map[string][]byte, executable ...string) error {
	for name, data := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return err
		}
	}
	for _, name := range executable {
		if err := os.Chmod(filepath.Join(root, filepath.FromSlash(name)), 0o755); err != nil {
			return err
		}
	}
	return nil
}

func (a *app) windows(temp, program string) (string, error) {
	data, err := os.ReadFile(program)
	if err != nil {
		return "", err
	}
	var version [4]uint16
	for i, s := range strings.Split(a.Version, ".") {
		n, err := strconv.ParseUint(s, 10, 16)
		if err != nil {
			return "", fmt.Errorf("the version %s has a number above 65535", a.Version)
		}
		version[i] = uint16(n)
	}
	name := a.Name + ".exe"
	data, err = addResources(data, resources(a.icons(appicon.IcoSizes), version, map[string]string{
		"FileDescription": a.Name, "ProductName": a.Name, "OriginalFilename": name, "InternalName": a.program,
		"FileVersion": a.Version, "ProductVersion": a.Version,
	}))
	if err != nil {
		return "", err
	}
	return name, os.WriteFile(filepath.Join(temp, name), data, 0o755)
}
