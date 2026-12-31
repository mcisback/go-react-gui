// Docshots makes the pictures in docs/images/widgets from the examples in docs/widgets. An example
// with a picture has a comment before it:
//
//	<!-- show: slider 360x70 click=60,38 -->
//
// It contains the size of the window and what the user does: click, right (click), move, type and
// key. The pictures of the tutorials show the projects that result from following them. The
// program needs X11 and the programs Xvfb, xdotool, xrdb and import (ImageMagick):
//
//	go run ./internal/docshots widgets [name ...]
//	go run ./internal/docshots tutorials [name ...]
//	go run ./internal/docshots themes [name ...]
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mcisback/go-react-gui/internal/tutorial"
	"github.com/mcisback/go-react-gui/themes"
)

type shot = tutorial.Shot

// only are the names of the wanted pictures; none means all.
var only []string

// problem reports an error without ending the program at once, because other pictures are being taken.
func problem(format string, args ...any) {
	log.Printf(format, args...)
	failed.Store(true)
}

var failed atomic.Bool

func wanted(name string) bool { return len(only) == 0 || slices.Contains(only, name) }

var (
	blocks = regexp.MustCompile("(?ms)^(?:```(\\w*)\\n(.*?)^```|<!-- given:(.*?)-->|<!-- show: (\\S+) (\\d+)x(\\d+)(.*?) ?-->)")
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 || !slices.Contains([]string{"widgets", "tutorials", "themes"}, os.Args[1]) {
		log.Fatal("usage: go run ./internal/docshots widgets|tutorials|themes [name ...]")
	}
	only = os.Args[2:]
	if os.Args[1] == "themes" {
		themePictures()
		return
	}
	pages, err := filepath.Glob("docs/" + os.Args[1] + "/*.md")
	if err != nil || len(pages) == 0 {
		log.Fatal("run it in the root of the repository")
	}
	if os.Args[1] == "widgets" {
		pages = append(pages, "docs/drag-and-drop.md") // is not only about one component
	}
	temp, err := os.MkdirTemp("", "docshots-")
	if err != nil {
		log.Fatal(err)
	}
	queue := make(chan func(display int))
	var wait sync.WaitGroup
	for i := range 6 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for job := range queue {
				job(500 + i)
			}
		}()
	}
	if os.Args[1] == "tutorials" {
		follow(pages, temp, queue)
		close(queue)
		wait.Wait()
		finish(temp)
	}
	for _, page := range pages {
		text, err := os.ReadFile(page)
		if err != nil {
			log.Fatal(err)
		}
		program, shots := collect(string(text))
		shots = slices.DeleteFunc(shots, func(s shot) bool { return !wanted(s.Name) })
		if len(shots) == 0 {
			continue
		}
		binary := build(temp, strings.TrimSuffix(filepath.Base(page), ".md"), program)
		if binary == "" {
			continue
		}
		for _, s := range shots {
			queue <- func(display int) {
				if err := take(display, "widgets", s, nil, binary, s.Name, s.Width, s.Height); err != nil {
					problem("%s: %v", s.Name, err)
				}
			}
		}
	}
	close(queue)
	wait.Wait()
	finish(temp)
}

// themePictures shows each built-in theme in light and dark mode for docs/themes.md, and some of them together for the
// README.
func themePictures() {
	temp, err := os.MkdirTemp("", "docshots-")
	if err != nil {
		log.Fatal(err)
	}
	binary := filepath.Join(temp, "sheet")
	if out, err := exec.Command("go", "build", "-o", binary, "./internal/themesheet").CombinedOutput(); err != nil {
		log.Fatalf("%v\n%s", err, out)
	}
	const folder = "docs/images/themes/"
	if err := os.MkdirAll(folder, 0o755); err != nil {
		log.Fatal(err)
	}
	fileOf := func(name string) string { return strings.ReplaceAll(strings.ToLower(name), " ", "-") }
	convert := func(args ...string) {
		target := args[len(args)-1]
		args = append(args[:len(args)-1:len(args)-1], "-strip")
		if strings.Contains(strings.Join(args, " "), "glass") {
			args = append(args, target)
		} else { // Few colors are enough for a plain interface, and make small files.
			args = append(args, "+dither", "-colors", "255", "PNG8:"+target)
		}
		if out, err := exec.Command("convert", args...).CombinedOutput(); err != nil {
			problem("%v %s", err, out)
		}
	}
	displays := make(chan int, 6)
	for i := range cap(displays) {
		displays <- 500 + i
	}
	var wait sync.WaitGroup
	for _, t := range themes.All() {
		if !wanted(fileOf(t.Name)) {
			continue
		}
		wait.Add(1)
		go func() {
			defer wait.Done()
			display := <-displays
			defer func() { displays <- display }()
			for _, mode := range []string{"light", "dark"} {
				if err := take(display, "themes", shot{Name: fileOf(t.Name) + "-" + mode, Width: "860", Height: "600"}, nil, binary, "-theme", t.Name, "-mode", mode); err != nil {
					problem("%s: %v", t.Name, err)
					return
				}
			}
		}()
	}
	wait.Wait()
	if len(only) == 0 {
		args := []string{}
		for i, name := range []string{
			"default-light", "macos-tahoe-light", "windows-11-dark", "material-3-light", "material-3-expressive-dark", "liquid-glass-light",
			"breeze-light", "carbon-dark", "ant-design-light", "mantine-dark", "primer-light", "adwaita-light",
		} {
			if i%3 == 0 {
				args = append(args, "(")
			}
			args = append(args, folder+name+".png")
			if i%3 == 2 {
				args = append(args, "+append", ")")
			}
		}
		convert(append(args, "-append", "-resize", "1500x", "docs/images/themes.png")...)
	}
	for _, t := range themes.All() {
		if name := folder + fileOf(t.Name); wanted(fileOf(t.Name)) {
			convert(name+"-light.png", name+"-dark.png", "+append", "-resize", "1500x", name+".png")
			os.Remove(name + "-light.png")
			os.Remove(name + "-dark.png")
		}
	}
	finish(temp)
}

func finish(temp string) {
	os.RemoveAll(temp)
	if failed.Load() {
		os.Exit(1)
	}
	os.Exit(0)
}

// collect turns the examples of a page into a program that shows one of them.
func collect(page string) (program string, shots []shot) {
	var declared, cases strings.Builder
	var next *shot
	for _, m := range blocks.FindAllStringSubmatch(page, -1) {
		switch {
		case m[4] != "":
			next = &shot{Name: m[4], Width: m[5], Height: m[6], Actions: m[7]}
		case m[3] != "":
			fmt.Fprintf(&declared, "%s\n", m[3])
		case m[1] == "go" && next != nil:
			if strings.Contains(m[2], "\nfunc ") || strings.HasPrefix(m[2], "func ") {
				// Declarations; the last component is the example.
				fmt.Fprintf(&declared, "%s\n", m[2])
				names := regexp.MustCompile(`(?m)^func (\w+)\(ctx ui\.Context\) ui\.Node`).FindAllStringSubmatch(m[2], -1)
				name := names[len(names)-1][1]
				if strings.Contains(m[2], "func Shell(") {
					name = "Shell"
				}
				fmt.Fprintf(&cases, "case %q:\nreturn ui.Component(%s)\n", next.Name, name)
			} else {
				fmt.Fprintf(&cases, "case %q:\nreturn ui.Component(func(ctx ui.Context) ui.Node {\n%s\n})\n", next.Name, m[2])
			}
			shots = append(shots, *next)
			next = nil
		}
	}
	return `package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"slices"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/backend/ebitengine"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/charts"
	"github.com/mcisback/go-react-gui/files"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

var _, _, _, _, _, _, _ = fmt.Sprint, image.Rect, color.Black, math.Sin, strings.Join, time.Now, log.Print
var _, _, _, _ = icons.Search, charts.Line, files.Roots, slices.Clone[[]int]
var _, _ = widgets.Neutral, headless.New

` + unique(declared.String()) + `

func example(name string) ui.Node {
	switch name {
	` + cases.String() + `
	}
	panic(name)
}

func main() {
	width, _ := strconv.Atoi(os.Args[2])
	height, _ := strconv.Atoi(os.Args[3])
	// This backend draws popups inside of the window, so they get their shadows without a compositor.
	err := ui.Run(ui.WindowOptions{Backend: ebitengine.New(), Title: "docshot", Width: width, Height: height, Theme: themes.Default().SetMode(ui.ThemeLight).SetReducedMotion(true)}, func(ctx ui.Context) ui.Node {
		window := ui.UseWindow(ctx)
		ui.UseEffect(ctx, "place", func() func() { window.SetPosition(0, 0); return nil }, ui.Once())
		return ui.ColumnWithProps(ui.StackProps{Grow: 1, Padding: 20}, example(os.Args[1]))
	})
	if err != nil {
		log.Fatal(err)
	}
}
`, shots
}

// unique removes declarations that a later one repeats.
func unique(code string) string {
	parts := regexp.MustCompile(`(?m)^ ?(?:type|func|var) `).FindAllStringIndex(code, -1)
	last := map[string]int{}
	var chunks, names []string
	for i, p := range parts {
		end := len(code)
		if i+1 < len(parts) {
			end = parts[i+1][0]
		}
		chunk := code[p[0]:end]
		name := regexp.MustCompile(`^\s*(\w+) (\w+)`).FindString(chunk)
		chunks, names = append(chunks, chunk), append(names, strings.TrimSpace(name))
		last[strings.TrimSpace(name)] = i
	}
	var b strings.Builder
	for i, c := range chunks {
		if last[names[i]] == i {
			b.WriteString(c)
		}
	}
	return b.String()
}

// build compiles a program as if it was part of this repository.
func build(temp, name, program string) string {
	source := filepath.Join(temp, name+".go")
	if err := os.WriteFile(source, []byte(program), 0o644); err != nil {
		log.Fatal(err)
	}
	wd, _ := os.Getwd()
	overlay, _ := json.Marshal(map[string]any{"Replace": map[string]string{filepath.Join(wd, "internal", "docshots", "page_"+name, "main.go"): source}})
	file := filepath.Join(temp, name+".json")
	if err := os.WriteFile(file, overlay, 0o644); err != nil {
		log.Fatal(err)
	}
	binary := filepath.Join(temp, name)
	if out, err := exec.Command("go", "build", "-overlay", file, "-o", binary, "./internal/docshots/page_"+name).CombinedOutput(); err != nil {
		problem("%s: %v\n%s", name, err, out)
		return ""
	}
	return binary
}

// follow takes the pictures of the tutorials.
func follow(pages []string, temp string, queue chan func(display int)) {
	greg := filepath.Join(temp, "greg")
	if out, err := exec.Command("go", "build", "-o", greg, "./greg").CombinedOutput(); err != nil {
		log.Fatalf("%v\n%s", err, out)
	}
	repo, _ := os.Getwd()
	for i, page := range pages {
		text, err := os.ReadFile(page)
		if err != nil {
			log.Fatal(err)
		}
		folder := filepath.Join(temp, fmt.Sprint("tutorial", i))
		os.Mkdir(folder, 0o755)
		number := 0
		err = tutorial.Follow(string(text), tutorial.Options{
			Greg: greg, Framework: repo, Folder: folder,
			Check: func(string) error { return nil },
			Take: func(dir string, s shot) error {
				if !wanted(s.Name) {
					return nil
				}
				number++
				binary := filepath.Join(folder, fmt.Sprint("app", number))
				if err := buildProject(greg, dir, binary, s); err != nil {
					return err
				}
				home := filepath.Join(folder, fmt.Sprint("home", number), "ada")
				os.MkdirAll(home, 0o755)
				// Something to see for the file manager.
				for name, text := range map[string]string{
					"Documents/letter.txt": "Dear Ada,\n\nthank you for the engine.\n\nCharles\n", "Documents/plan.md": "# Plan\n",
					"Pictures/readme.txt": "Empty", "Music/list.txt": "Bach\n", "shopping.txt": "Milk\nBread\nSomething sweet\n", "ideas.md": "# Ideas\n",
				} {
					os.MkdirAll(filepath.Dir(filepath.Join(home, name)), 0o755)
					os.WriteFile(filepath.Join(home, name), []byte(text), 0o644)
				}
				queue <- func(display int) {
					if err := take(display, "tutorials", s, []string{"HOME=" + home, "XDG_CONFIG_HOME=" + home}, binary); err != nil {
						problem("%s: %v", s.Name, err)
					}
				}
				return nil
			},
		})
		if err != nil {
			problem("%s: %v", page, err)
		}
	}
}

// buildProject compiles a project so that its window has the size of the picture. It uses the
// backend that draws popups inside of the window, unless the actions contain "windows".
func buildProject(greg, dir, binary string, s shot) error {
	file := filepath.Join(dir, "main.go")
	original, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	defer os.WriteFile(file, original, 0o644)
	code := string(original)
	for _, size := range [][2]string{{"Width", s.Width}, {"Height", s.Height}, {"MinWidth", "0"}, {"MinHeight", "0"}} {
		p := regexp.MustCompile(`\b` + size[0] + `:(\s+)\d+`)
		if !p.MatchString(code) {
			return fmt.Errorf("%s: main.go has no %s", s.Name, size[0])
		}
		code = p.ReplaceAllString(code, size[0]+":${1}"+size[1])
	}
	if !strings.Contains(s.Actions, "windows") {
		code = strings.Replace(code, "ui.Run(ui.WindowOptions{\n", "ui.Run(ui.WindowOptions{\nBackend: ebitengine.New(),\n", 1)
		code = strings.Replace(code, "import (\n", "import (\n\"github.com/mcisback/go-react-gui/backend/ebitengine\"\n", 1)
	}
	if err := os.WriteFile(file, []byte(code), 0o644); err != nil {
		return err
	}
	cmd := exec.Command(greg, "build", "-o", binary)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", s.Name, err, out)
	}
	return nil
}

// take shows a program on a virtual display with twice the resolution.
func take(display int, folder string, s shot, more []string, binary string, args ...string) error {
	screen := fmt.Sprint(":", display)
	server := exec.Command("Xvfb", screen, "-screen", "0", "2000x1500x24", "-noreset")
	if err := server.Start(); err != nil {
		return err
	}
	defer func() { server.Process.Kill(); server.Wait() }()
	time.Sleep(500 * time.Millisecond)
	var environment []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "WAYLAND_DISPLAY=") && !strings.HasPrefix(e, "DISPLAY=") {
			environment = append(environment, e)
		}
	}
	environment = append(append(environment, "DISPLAY="+screen), more...)
	run := func(input, name string, args ...string) error {
		cmd := exec.Command(name, args...)
		cmd.Env, cmd.Stdin = environment, strings.NewReader(input)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s: %w %s", name, err, out)
		}
		return nil
	}
	if err := run("Xft.dpi:\t192\n", "xrdb", "-nocpp", "-load", "-"); err != nil {
		return err
	}
	run("", "xsetroot", "-solid", "#cbd5e1") // the desktop between windows
	app := exec.Command(binary, args...)
	app.Env, app.Stderr = environment, os.Stderr
	if err := app.Start(); err != nil {
		return err
	}
	defer func() { app.Process.Kill(); app.Wait() }()
	run("", "xdotool", "mousemove", "1990", "1490")
	time.Sleep(1300 * time.Millisecond)
	first := "" // the main window
	if folder != "widgets" {
		// Without a window manager, the window has to be placed and to get the keyboard.
		script := `for w in $(xdotool search --onlyvisible --name .); do xdotool windowmove $w 0 0; xdotool windowfocus $w; done`
		if err := run("", "sh", "-c", script); err != nil {
			return err
		}
		time.Sleep(300 * time.Millisecond)
		id := exec.Command("sh", "-c", "xdotool search --onlyvisible --name . | tail -1")
		id.Env = environment
		out, _ := id.Output()
		first = strings.TrimSpace(string(out))
	}
	var width, height int
	fmt.Sscan(s.Width, &width)
	fmt.Sscan(s.Height, &height)
	for _, action := range strings.Fields(s.Actions) {
		what, where, _ := strings.Cut(action, "=")
		var x, y int
		fmt.Sscanf(where, "%d,%d", &x, &y)
		args := []string{"mousemove", fmt.Sprint(2 * x), fmt.Sprint(2 * y)}
		switch what {
		case "click":
			args = append(args, "sleep", "0.1", "click", "1")
		case "double":
			args = append(args, "sleep", "0.1", "click", "--repeat", "2", "--delay", "60", "1")
		case "right":
			args = append(args, "sleep", "0.1", "click", "3")
		case "hold": // press at the first position and move to the second one
			var toX, toY int
			fmt.Sscanf(where, "%d,%d,%d,%d", &x, &y, &toX, &toY)
			args = append(args, "sleep", "0.1", "mousedown", "1")
			for i := 1; i <= 8; i++ {
				args = append(args, "mousemove", fmt.Sprint(2*x+2*(toX-x)*i/8), fmt.Sprint(2*y+2*(toY-y)*i/8), "sleep", "0.04")
			}
		case "type":
			args = []string{"type", "--delay", "15", strings.ReplaceAll(where, "_", " ")}
		case "key":
			args = []string{"key", where}
		case "windows":
			continue
		case "crop": // more than the main window
			width, height = x, y
			continue
		case "wait":
			time.Sleep(time.Duration(x) * time.Millisecond)
			continue
		case "place": // the window that was opened last
			script := fmt.Sprintf(`w=$(xdotool search --onlyvisible --name . | grep -v "^%s$" | tail -1); xdotool windowmove $w %d %d windowraise $w`, first, 2*x, 2*y)
			if err := run("", "sh", "-c", script); err != nil {
				return err
			}
			time.Sleep(400 * time.Millisecond)
			continue
		}
		if err := run("", "xdotool", args...); err != nil {
			return err
		}
		time.Sleep(600 * time.Millisecond)
	}
	area := fmt.Sprintf("%dx%d+0+0", 2*width, 2*height)
	return run("", "import", "-window", "root", "-crop", area, "+repage", "-strip", "PNG24:"+filepath.Join("docs", "images", folder, s.Name+".png"))
}
