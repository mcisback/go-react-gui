// Package docs checks the documentation: links lead somewhere, stylesheets compile, and
// the Go code matches the framework.
//
// A Go block is either a complete file, declarations, or statements inside of a component.
// It sees the declarations of the blocks before it on the same page. What a reader can
// guess is declared in a comment that is not displayed:
//
//	<!-- given: var open ui.State[bool] -->
package docs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/internal/stylecompiler"
)

func pages(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".md") {
			files = append(files, path)
		}
		return err
	})
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	return append(files, "../README.md", "../CONTRIBUTING.md", "../CHANGELOG.md")
}

// generated reports whether a page consists of declarations from the source code.
func generated(file string) bool { return strings.HasPrefix(filepath.ToSlash(file), "reference/") }

func read(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

var (
	blocks   = regexp.MustCompile("(?ms)^(?:```(\\w*)\\n(.*?)^```|<!-- given:(.*?)-->)")
	links    = regexp.MustCompile(`(?:\]\(([^)\s]+)\)|<img src="([^"]+)"|srcset="([^"]+)")`)
	indented = regexp.MustCompile("(?m)^[ \\t]+```")
	heading  = regexp.MustCompile(`(?m)^#+ (.*)$`)
	noise    = regexp.MustCompile(`[^\p{L}\p{N} _-]`)
)

func anchors(page string) map[string]bool {
	out := map[string]bool{}
	for _, m := range heading.FindAllStringSubmatch(blocks.ReplaceAllString(page, ""), -1) {
		out[strings.ReplaceAll(noise.ReplaceAllString(strings.ToLower(m[1]), ""), " ", "-")] = true
	}
	return out
}

func TestLinks(t *testing.T) {
	for _, file := range pages(t) {
		page := blocks.ReplaceAllString(read(t, file), "")
		for _, m := range links.FindAllStringSubmatch(page, -1) {
			m[1] += m[2] + m[3]
			if strings.Contains(m[1], "://") {
				continue
			}
			path, anchor, _ := strings.Cut(m[1], "#")
			target := file
			if path != "" {
				target = filepath.Join(filepath.Dir(file), path)
			}
			if _, err := os.Stat(target); err != nil {
				t.Errorf("%s: link to %s: %v", file, m[1], err)
			} else if anchor != "" && !anchors(read(t, target))[anchor] {
				t.Errorf("%s: there is no heading for %s", file, m[1])
			}
		}
	}
}

func TestStylesheets(t *testing.T) {
	for _, file := range pages(t) {
		for _, m := range blocks.FindAllStringSubmatch(read(t, file), -1) {
			if m[1] != "scss" {
				continue
			}
			src := strings.ReplaceAll(m[2], "{ … }", "{ gap: 1px }")
			if _, err := stylecompiler.Compile("example.scss", []byte(src), stylecompiler.Options{}); err != nil {
				t.Errorf("%s: %v\n%s", file, err, m[2])
			}
		}
	}
}

// packages are imported by every block that is not a complete file.
var packages = []string{
	"context", "embed", "encoding/json", "errors", "fmt", "image", "image/color", "image/png", "io", "log", "math", "net/http",
	"net/http/httptest", "os", "os/exec", "path/filepath", "runtime", "slices", "sort", "strconv", "strings", "sync", "testing", "time",
	"github.com/mcisback/go-react-gui/backend",
	"github.com/mcisback/go-react-gui/backend/backendtest",
	"github.com/mcisback/go-react-gui/backend/headless",
	"github.com/mcisback/go-react-gui/backend/ebitengine",
	"github.com/mcisback/go-react-gui/backend/sdl",
	"github.com/mcisback/go-react-gui/charts",
	"github.com/mcisback/go-react-gui/devstyles",
	"github.com/mcisback/go-react-gui/files",
	"github.com/mcisback/go-react-gui/icons",
	"github.com/mcisback/go-react-gui/themes",
	"github.com/mcisback/go-react-gui/ui",
	"github.com/mcisback/go-react-gui/widgets",
}

func newImporter(t *testing.T, fset *token.FileSet) types.Importer {
	t.Helper()
	cmd := exec.Command("go", append([]string{"list", "-export", "-deps", "-json=ImportPath,Export"}, packages...)...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	exports := map[string]string{}
	for d := json.NewDecoder(bytes.NewReader(out)); ; {
		var p struct{ ImportPath, Export string }
		if err := d.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		exports[p.ImportPath] = p.Export
	}
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		if exports[path] == "" {
			return nil, fmt.Errorf("package %s is not available to the documentation", path)
		}
		return os.Open(exports[path])
	})
}

const (
	before = "func component(ctx ui.Context) ui.Node {\n"
	after  = "\npanic(0)\n}"
)

// imports drops import declarations, because all packages are available anyway.
var imports = regexp.MustCompile(`(?m)^import (\(\n(?s:.*?)^\)|"[^"]*")\n`)

// TestCopies checks that code which was taken from a file in the repository is still the same there.
func TestCopies(t *testing.T) {
	copies := regexp.MustCompile("(?ms)^<!-- from: (\\S+) -->\\n```\\w+\\n(.*?)^```")
	count := 0
	for _, file := range pages(t) {
		for _, m := range copies.FindAllStringSubmatch(read(t, file), -1) {
			count++
			if !strings.Contains(read(t, filepath.Join("..", filepath.FromSlash(m[1]))), m[2]) {
				t.Errorf("%s: this is not in %s anymore:\n%s", file, m[1], m[2])
			}
		}
	}
	if count == 0 {
		t.Error("there are no copies")
	}
}

func TestGoCode(t *testing.T) {
	fset := token.NewFileSet()
	config := &types.Config{Importer: newImporter(t, fset)}
	var problems []error
	config.Error = func(err error) {
		// Unused variables and imports are fine in an excerpt.
		if e, ok := err.(types.Error); !ok || !e.Soft {
			problems = append(problems, err)
		}
	}
	header := "package main\n"
	for _, p := range packages {
		header += fmt.Sprintf("import %q\n", p)
	}
	checked := 0
	// Package tutorial checks complete files by following the tutorials.
	// Blocks that come from a file in the repository are compiled there.
	files := regexp.MustCompile("(?ms)^<!-- (?:file|from): .*?^```\\w+\\n.*?^```")
	for _, file := range pages(t) {
		if generated(file) {
			continue
		}
		if hidden := indented.FindString(read(t, file)); hidden != "" {
			t.Errorf("%s: code blocks must not be indented, because they would not be checked", file)
		}
		known := map[string]string{} // declarations by name
		for _, m := range blocks.FindAllStringSubmatch(files.ReplaceAllString(read(t, file), ""), -1) {
			src, given := m[2], m[3] != ""
			if given {
				src = m[3]
			} else if m[1] != "go" {
				continue
			}
			if strings.HasPrefix(src, "//go:build goreactgui_inspector\n") {
				continue // needs the tag; the test of the inspector in internal/greg runs it
			}
			checked++
			whole := strings.Contains("\n"+src, "\npackage ")
			if whole {
				problems = nil
				f, err := parser.ParseFile(fset, "example.go", src, 0)
				if err != nil {
					t.Errorf("%s: %v\n%s", file, err, src)
					continue
				}
				// The rest of the package is what the page showed before.
				rest := maps.Clone(known)
				for _, d := range f.Decls {
					for name := range declared(fset, d) {
						delete(rest, name)
					}
				}
				g, err := parser.ParseFile(fset, "rest.go", header+strings.Join(slices.Collect(maps.Values(rest)), "\n"), 0)
				if err != nil {
					t.Fatal(err)
				}
				config.Check("main", fset, []*ast.File{f, g}, nil)
				report(t, file, src, problems)
				for _, d := range f.Decls {
					maps.Copy(known, declared(fset, d))
				}
				delete(known, "main")
				continue
			}
			src = imports.ReplaceAllString(src, "")
			f, err := parser.ParseFile(fset, "example.go", header+src, 0)
			if err != nil {
				var inner error
				f, inner = parser.ParseFile(fset, "example.go", header+before+src+after, 0)
				if inner != nil {
					t.Errorf("%s: neither declarations (%v) nor statements (%v):\n%s", file, err, inner, src)
					continue
				}
			}
			own := map[string]string{}
			for _, d := range f.Decls {
				for name, code := range declared(fset, d) {
					own[name] = code
				}
			}
			all := maps.Clone(known)
			maps.Copy(all, own)
			names := slices.Sorted(maps.Keys(all))
			code := header
			for _, n := range names {
				code += all[n] + "\n"
			}
			problems = nil
			f, err = parser.ParseFile(fset, "example.go", code, 0)
			if err != nil {
				t.Fatalf("%s: %v\n%s", file, err, code)
			}
			config.Check("main", fset, []*ast.File{f}, nil)
			report(t, file, src, problems)
			delete(own, "component")
			delete(own, "main")
			maps.Copy(known, own)
		}
	}
	if checked < 50 {
		t.Errorf("only %d blocks were found", checked)
	}
}

func report(t *testing.T, file, src string, problems []error) {
	t.Helper()
	for _, p := range problems {
		t.Errorf("%s: %s\n%s", file, p.(types.Error).Msg, src)
	}
}

// declared returns the source of everything that d declares, by name.
func declared(fset *token.FileSet, d ast.Decl) map[string]string {
	text := func(n any) string {
		var b strings.Builder
		printer.Fprint(&b, fset, n)
		return b.String()
	}
	switch d := d.(type) {
	case *ast.FuncDecl:
		name := d.Name.Name
		if d.Recv != nil {
			name = text(d.Recv.List[0].Type) + "." + name
		}
		return map[string]string{name: text(d)}
	case *ast.GenDecl:
		if d.Tok == token.IMPORT {
			return nil
		}
		out := map[string]string{}
		for _, s := range d.Specs {
			name := ""
			switch s := s.(type) {
			case *ast.TypeSpec:
				name = s.Name.Name
			case *ast.ValueSpec:
				name = s.Names[0].Name
			}
			out[name] = d.Tok.String() + " " + text(s)
		}
		return out
	}
	return nil
}

// TestTutorial keeps the tutorial and its example the same.
func TestTutorial(t *testing.T) {
	page := read(t, "getting-started.md")
	example := read(t, "../examples/shopping/main.go")
	for _, name := range []string{"Item", "ItemRowProps", "ItemRow"} {
		want := regexp.MustCompile(`(?ms)^(type|func) ` + name + `\b.*?^}`).FindString(example)
		if want == "" || !strings.Contains(page, want) {
			t.Errorf("%s differs from the example", name)
		}
	}
	if css := read(t, "../examples/shopping/shopping.scss"); !strings.Contains(page, css) {
		t.Error("the stylesheet differs from the example")
	}
}

// placed are functions of ui that only place other components in the tree.
var placed = []string{"Component", "ComponentWithProps", "Keyed", "Fragment", "Memo", "Scoped", "ThemeProvider"}

// TestWidgetGuide makes sure that every component is listed, and shown with an example.
func TestWidgetGuide(t *testing.T) {
	overview := read(t, "widgets/README.md")
	var guide, everything strings.Builder // all examples
	for _, file := range pages(t) {
		for _, m := range blocks.FindAllStringSubmatch(read(t, file), -1) {
			if m[1] == "go" && !generated(file) {
				everything.WriteString(m[2])
				if strings.HasPrefix(filepath.ToSlash(file), "widgets/") {
					guide.WriteString(m[2])
				}
			}
		}
	}
	for _, pkg := range []string{"ui", "widgets", "charts", "files"} {
		files, err := filepath.Glob("../" + pkg + "/*.go")
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range f.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Recv != nil || !f.Name.IsExported() || f.Type.Results == nil || strings.Contains(f.Doc.Text(), "\nDeprecated: ") {
					continue
				}
				result := ""
				switch r := f.Type.Results.List[0].Type.(type) {
				case *ast.SelectorExpr:
					result = r.Sel.Name
				case *ast.Ident:
					result = r.Name
				}
				if result != "Node" {
					continue
				}
				name, examples := f.Name.Name, guide.String()
				if pkg == "ui" && slices.Contains(placed, name) {
					examples = everything.String()
				}
				either := strings.TrimSuffix(name, "WithProps") // one of the two forms is enough
				if !regexp.MustCompile(`\b` + pkg + `\.` + either + `(WithProps)?\b[(\[,)]`).MatchString(examples) {
					t.Errorf("%s.%s has no example", pkg, name)
				}
				short := strings.TrimSuffix(strings.TrimSuffix(name, "WithProps"), "ed")
				if !strings.Contains(overview, "`"+name+"`") && !strings.Contains(overview, "`"+short+"`") && name != "StyledText" && name != "VerticalDivider" {
					t.Errorf("widgets/README.md does not list %s.%s", pkg, name)
				}
			}
		}
	}
}

// TestPictures makes sure that examples with a picture have one. "go run ./internal/docshots" makes them.
func TestPictures(t *testing.T) {
	shows := regexp.MustCompile(`<!-- show: (\S+) (\d+)x\d+[^>]*-->\n<img src="([^"]+)" width="(\d+)" alt="[^"]+">\n`)
	count := 0
	for _, file := range pages(t) {
		page := read(t, file)
		found := shows.FindAllStringSubmatch(page, -1)
		if len(found) != strings.Count(page, "<!-- show: ") {
			t.Errorf("%s: a picture has no <img> below its comment", file)
		}
		for _, m := range found {
			count++
			if m[2] != m[4] || !strings.HasSuffix(m[3], "/"+m[1]+".png") {
				t.Errorf("%s: the picture of %s has another size or name", file, m[1])
			}
		}
	}
	if count < 80 {
		t.Errorf("only %d pictures", count)
	}
}
