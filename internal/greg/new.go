package greg

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/mcisback/go-react-gui/internal/appicon"
	"github.com/mcisback/go-react-gui/internal/packager"
)

const newHelp = `
  greg new TodoList
  greg new TodoList -template sidebar -theme windows11 -module github.com/me/todo-list

Creates a folder with a small application that runs: code, styles, a test, an icon and the
settings for packages. Without a name, greg asks for everything. "greg new ." uses the current
folder, which must be empty.

templates:
  starter   one page with a component of its own (the default)
  sidebar   a sidebar with pages, settings and messages
  blank     almost nothing

flags:
  -template name       see above
  -theme name          the look; "greg themes" lists them
  -module path         the path of the Go module, such as github.com/me/todo-list
  -framework version   of GoReactGUI, or the folder with a copy of its source
  -no-git              do not create a Git repository`

var projectTemplates = []string{"starter", "sidebar", "blank"}

func (c *cli) new(args []string) error {
	f := c.flags()
	kind, theme := f.String("template", "starter", ""), f.String("theme", "default", "")
	module, source := f.String("module", "", ""), f.String("framework", "", "")
	noGit := f.Bool("no-git", false, "")
	args, err := parse(f, args)
	if err != nil {
		return err
	}
	if len(args) == 0 && interactive() {
		if args, err = c.askNew(kind, theme); err != nil {
			return err
		}
	}
	if len(args) != 1 {
		return c.usagef("Give the application a name.")
	}
	if !strings.Contains(" "+strings.Join(projectTemplates, " ")+" ", " "+*kind+" ") {
		return c.usagef("There is no template %q.", *kind)
	}
	var look string
	for _, t := range builtinThemes {
		if t.name == *theme {
			look = t.call
		}
	}
	if look == "" {
		return fmt.Errorf("there is no theme %q; \"greg themes\" lists them", *theme)
	}
	root, err := filepath.Abs(args[0])
	if err != nil {
		return err
	}
	name := filepath.Base(root)
	if len(words(name)) == 0 {
		return c.usagef("%q cannot be the name of an application.", args[0])
	}
	if *module == "" {
		if *module = moduleName(name); *module == "" {
			return c.usagef("Go modules need a name with plain letters. Add one: -module my-app")
		}
	}
	if entries, err := os.ReadDir(root); err == nil {
		for _, e := range entries {
			if e.Name() != ".git" {
				return fmt.Errorf("the folder %s is not empty", args[0])
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := exec.LookPath("go"); err != nil {
		return goError(exec.ErrNotFound, "")
	}
	version := published()
	replace := ""
	if *source != "" {
		version = *source
		if info, err := os.Stat(*source); err == nil && info.IsDir() {
			if replace, err = filepath.Abs(*source); err != nil {
				return err
			}
		}
	}
	if version == "" {
		version = "latest"
	}

	fmt.Fprintf(c.out, "Creating %s\n\n", c.paint(c.out, bold, title(name)))
	_, missing := os.Stat(root)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	// This also checks the path of the module, before there are any files.
	if _, err := goOutput(root, "mod", "init", *module); err != nil {
		if missing != nil {
			os.Remove(root) // it is empty
		}
		return err
	}
	if err := os.Chdir(root); err != nil {
		return err
	}
	c.root = root
	outside := workspace(root)
	leaveWorkspace(root)
	data := struct{ Title, Module, ID, Theme, Template string }{title(name), *module, packager.IDOf(*module), look, *kind}
	files := map[string][]byte{"icon.png": appicon.Default}
	for _, from := range []string{"common", *kind} {
		for _, file := range templateFiles(from) {
			content, err := render(path.Join("new", from, file), data)
			if err != nil {
				return err
			}
			if file == "gitignore" {
				file = ".gitignore"
			}
			files[filepath.FromSlash(file)] = content
		}
	}
	if err := c.write(files, false); err != nil {
		return err
	}
	if _, err := c.projectStyles(); err != nil {
		return err
	}

	fmt.Fprintln(c.out, "\nGetting GoReactGUI …")
	steps := [][]string{{"get", framework + "/ui@" + version}, {"get", "-tool", toolPath + "@" + version}, {"mod", "tidy"}}
	if replace != "" {
		steps = [][]string{{"mod", "edit", "-replace", framework + "=" + replace}, {"get", framework + "/ui"}, {"get", "-tool", toolPath}, {"mod", "tidy"}}
	}
	for i, s := range steps {
		if _, err := goOutput(root, s...); err != nil {
			var missing strings.Builder
			for _, s := range steps[i:] {
				fmt.Fprintf(&missing, "    go %s\n", strings.Join(s, " "))
			}
			return fmt.Errorf("go %s: %w\n\nThe files of the project are complete, but GoReactGUI could not be added. This needs the internet, unless\nGo has downloaded it before. When the problem is solved, finish with:\n\n    cd %s\n%s", strings.Join(s, " "), err, quoted(args[0]), missing.String())
		}
	}
	if !*noGit {
		c.git(root)
	}

	fmt.Fprintf(c.out, "\n%s\n\n", c.paint(c.out, green, "Ready. Next:"))
	if args[0] != "." {
		fmt.Fprintf(c.out, "    cd %s\n", quoted(args[0]))
	}
	fmt.Fprintf(c.out, "    greg dev\n\nThen change something in app.go or styles/app.scss.\n")
	if outside != "" {
		c.note("\nThe workspace %s does not contain the project, which only greg ignores.\nFor the go command and your editor, add it: go work use %s", outside, quoted(args[0]))
	}
	return nil
}

// quoted returns a path as it has to be typed in a shell.
func quoted(path string) string {
	if strings.ContainsAny(path, " &()$;'\"") {
		return `"` + path + `"`
	}
	return path
}

// moduleName makes the path of a module from the name of an application: café is cafe. It returns
// "" if there are no letters that Go accepts.
func moduleName(name string) string {
	plain := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1 // an accent
		}
		return r
	}, norm.NFD.String(strings.ReplaceAll(kebab(name), "ß", "ss")))
	if strings.ContainsFunc(plain, func(r rune) bool { return r > 127 }) {
		return ""
	}
	if reserved(plain) {
		return plain + "-app"
	}
	return plain
}

// reserved reports whether a name has another meaning for Go, such as fmt or main.
func reserved(name string) bool {
	switch name {
	case "main", "go", "all", "std", "cmd", "tool", "work", "toolchain", "internal", "vendor", "testdata":
		return true
	}
	out, err := goOutput(".", "list", "std")
	return err == nil && slices.ContainsFunc(strings.Fields(out), func(p string) bool {
		first, _, _ := strings.Cut(p, "/")
		return first == name
	})
}

// askNew asks for everything that a new project needs.
func (c *cli) askNew(kind, theme *string) (args []string, err error) {
	p := c.prompter()
	name, err := p.input("What is the name of the application?", "TodoList")
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, errCanceled
	}
	i, err := p.choose("How should it begin?", []string{"starter: one page with a component of its own", "sidebar: a sidebar with pages, settings and messages", "blank: almost nothing"})
	if err != nil {
		return nil, err
	}
	*kind = projectTemplates[i]
	var looks []string
	for _, t := range builtinThemes {
		looks = append(looks, t.name+": "+t.about)
	}
	if i, err = p.choose("What should it look like?", looks); err != nil {
		return nil, err
	}
	*theme = builtinThemes[i].name
	return []string{name}, nil
}

// git creates a repository, unless the folder is in one already or Git is not installed.
func (c *cli) git(root string) {
	if _, err := exec.LookPath("git"); err != nil {
		return
	}
	inside := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	inside.Dir = root
	if inside.Run() == nil {
		return
	}
	create := exec.Command("git", "init", "-q")
	create.Dir = root
	if create.Run() == nil {
		c.done("created", "a Git repository")
	}
}
