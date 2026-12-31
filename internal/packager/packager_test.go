package packager

import (
	"bytes"
	"debug/macho"
	"debug/pe"
	"encoding/xml"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/internal/appicon"
)

func TestDefaults(t *testing.T) {
	for _, c := range []struct{ path, name, id string }{
		{"github.com/me/my-notes", "My Notes", "com.github.me.my-notes"},
		{"github.com/me/notes/v2", "Notes", "com.github.me.notes"},
		{"example.com/notes/cmd/Editor_App", "Editor App", "com.example.notes.cmd.editor-app"},
		{"shopping", "Shopping", "local.shopping"},
	} {
		if name, id := nameOf(c.path), IDOf(c.path); name != c.name || id != c.id || !idPattern.MatchString(id) {
			t.Errorf("%s: %q, %q", c.path, name, id)
		}
	}
}

// program writes a small program and changes into its folder.
func program(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	for name, text := range map[string]string{
		"go.mod":       "module example.com/hello-world\n\ngo 1.25\n",
		"main.go":      "package main\n\nfunc main() { println(\"hello\") }\n",
		"lib/lib.go":   "package lib\n",
		"bad/icon.png": "not an image",
		"bad/main.go":  "package main\n\nfunc main() {}\n",
	} {
		os.MkdirAll(filepath.Dir(name), 0o755)
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMistakes(t *testing.T) {
	program(t)
	for want, o := range map[string]Options{
		"not a program":            {Package: "./lib"},
		"bad":                      {Package: "./bad"},
		"no-such":                  {Package: ".", Icon: "no-such.png"},
		"identifier":               {Package: ".", ID: "notes"},
		"version":                  {Package: ".", Version: "v1"},
		"name of a file":           {Package: ".", Name: "a/b"},
		"not supported":            {Package: ".", OS: "plan9"},
		"instead of its files":     {Package: "main.go"},
		"must be a single package": {Package: "./..."},
	} {
		if _, err := prepare(o); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
	// Nothing is replaced that this tool has not made.
	os.MkdirAll("dist/Hello World.app/Contents", 0o755)
	if _, err := Build(Options{Package: ".", OS: "darwin"}); err == nil || !strings.Contains(err.Error(), "not made by this tool") {
		t.Errorf("replaced a foreign folder: %v", err)
	}
	if left, _ := os.ReadDir("dist"); len(left) != 1 {
		t.Errorf("files are left: %v", left)
	}
}

func TestWindows(t *testing.T) {
	program(t)
	for _, arch := range []string{"amd64", "arm64"} {
		file, err := Build(Options{Package: ".", OS: "windows", Arch: arch, Version: "1.2.3", Name: "Größe"})
		if err != nil {
			t.Fatal(err)
		}
		if file != filepath.Join("dist", "Größe.exe") {
			t.Errorf("result: %s", file)
		}
		p, err := pe.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		header := p.OptionalHeader.(*pe.OptionalHeader64)
		if header.Subsystem != pe.IMAGE_SUBSYSTEM_WINDOWS_GUI {
			t.Error("opens a console")
		}
		s := p.Section(".rsrc")
		data, err := s.Data()
		if err != nil {
			t.Fatal(err)
		}
		if d := header.DataDirectory[2]; d.VirtualAddress != s.VirtualAddress || d.Size != s.VirtualSize {
			t.Errorf("directory: %+v", d)
		}
		end := uint32(0)
		for _, x := range p.Sections {
			if x.VirtualAddress < end || x.VirtualAddress%header.SectionAlignment != 0 || x.Offset%header.FileAlignment != 0 {
				t.Errorf("%s is misplaced", x.Name)
			}
			end = x.VirtualAddress + x.VirtualSize
		}
		if header.SizeOfImage < end || header.SizeOfImage%header.SectionAlignment != 0 {
			t.Errorf("size %d, but sections end at %d", header.SizeOfImage, end)
		}

		// Follow the folders like Windows does.
		found := map[uint32]int{}
		var walk func(at uint32, path []uint32)
		walk = func(at uint32, path []uint32) {
			count := uint32(le.Uint16(data[at+12:])) + uint32(le.Uint16(data[at+14:]))
			last := uint32(0)
			for i := range count {
				id, next := le.Uint32(data[at+16+8*i:]), le.Uint32(data[at+20+8*i:])
				if id <= last {
					t.Error("entries are not sorted")
				}
				last = id
				if next&(1<<31) != 0 {
					walk(next&^(1<<31), append(path, id))
					continue
				}
				address, size := le.Uint32(data[next:]), le.Uint32(data[next+4:])
				content := data[address-s.VirtualAddress:][:size]
				found[path[0]]++
				switch path[0] {
				case typeIcon:
					if n := le.Uint32(content); n != 40 && !bytes.HasPrefix(content, []byte("\x89PNG")) {
						t.Errorf("icon %d is invalid", path[1])
					}
				case typeVersion:
					for _, text := range []string{"G\x00r\x00\xf6\x00\xdf\x00e\x00", "1\x00.\x002\x00.\x003\x00", "V\x00S\x00_\x00"} {
						if !bytes.Contains(content, []byte(text)) {
							t.Errorf("the description lacks %q", text)
						}
					}
				}
			}
		}
		walk(0, nil)
		if found[typeIcon] != len(appicon.IcoSizes) || found[typeGroupIcon] != 1 || found[typeVersion] != 1 {
			t.Errorf("found %v", found)
		}
		p.Close()

		all, _ := os.ReadFile(file)
		if _, err := addResources(all, nil); err == nil {
			t.Error("resources were added twice")
		}
		if arch == runtime.GOARCH && runtime.GOOS == "windows" {
			if out, err := exec.Command(file).CombinedOutput(); err != nil {
				t.Errorf("does not start: %v %s", err, out)
			}
		}
	}
	if _, err := addResources([]byte("MZ"), nil); err == nil {
		t.Error("accepted an invalid program")
	}
}

func TestDarwin(t *testing.T) {
	program(t)
	for range 2 { // the second one replaces the first
		root, err := Build(Options{Package: ".", OS: "darwin", Arch: "arm64", Name: "A & B", ID: "com.example.ab"})
		if err != nil {
			t.Fatal(err)
		}
		info, err := os.ReadFile(filepath.Join(root, "Contents", "Info.plist"))
		if err != nil {
			t.Fatal(err)
		}
		var plist struct {
			Keys   []string `xml:"dict>key"`
			Values []string `xml:"dict>string"`
		}
		if err := xml.Unmarshal(info, &plist); err != nil {
			t.Fatal(err)
		}
		values := map[string]string{}
		for i, v := range plist.Values {
			values[plist.Keys[i]] = v
		}
		if values["CFBundleName"] != "A & B" || values["CFBundleIdentifier"] != "com.example.ab" || values["CFBundleExecutable"] != "a-b" {
			t.Errorf("%v", values)
		}
		if _, err := os.Stat(filepath.Join(root, "Contents", "Resources", values["CFBundleIconFile"]+".icns")); err != nil {
			t.Error(err)
		}
		f, err := macho.Open(filepath.Join(root, "Contents", "MacOS", values["CFBundleExecutable"]))
		if err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}

func TestLinux(t *testing.T) {
	program(t)
	os.WriteFile("icon.png", appicon.PNG(image.NewNRGBA(image.Rect(0, 0, 64, 64))), 0o644)
	root, err := Build(Options{Package: ".", OS: "linux"})
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		return // no shell
	}
	home := filepath.Join(t.TempDir(), "my & home|1")
	run := func(args ...string) string {
		install := exec.Command(filepath.Join(root, "install.sh"), args...)
		install.Env = append(os.Environ(), "HOME="+home)
		out, err := install.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return string(out)
	}
	run()
	const id = "com.example.hello-world"
	prefix := filepath.Join(home, ".local")
	entry, err := os.ReadFile(filepath.Join(prefix, "share", "applications", id+".desktop"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"Name=Hello World", `Exec="` + prefix + `/bin/hello-world"`, "Icon=" + id, "StartupWMClass=" + id} {
		if !strings.Contains(string(entry), "\n"+line+"\n") {
			t.Errorf("%s is missing:\n%s", line, entry)
		}
	}
	data, err := os.ReadFile(filepath.Join(prefix, "share", "icons", "hicolor", "48x48", "apps", id+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if img, err := appicon.Decode(data); err != nil || appicon.Fills(img) {
		t.Errorf("icon.png of the program was not used: %v", err)
	}
	if runtime.GOOS == "linux" {
		if out, err := exec.Command(filepath.Join(prefix, "bin", "hello-world")).CombinedOutput(); string(out) != "hello\n" {
			t.Errorf("%v %s", err, out)
		}
	}
	run("--remove")
	filepath.WalkDir(prefix, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !strings.HasSuffix(path, "cache") {
			t.Errorf("%s was not removed", path)
		}
		return nil
	})
}
