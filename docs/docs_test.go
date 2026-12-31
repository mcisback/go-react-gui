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
	files, err := filepath.Glob("*.md")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	return append(files, "../README.md", "../CONTRIBUTING.md", "../CHANGELOG.md")
}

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
	links    = regexp.MustCompile(`\]\(([^)\s]+)\)`)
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
	"context", "encoding/json", "errors", "fmt", "image", "image/png", "log", "os", "strings", "testing", "time", "embed",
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
	for _, file := range pages(t) {
		if hidden := indented.FindString(read(t, file)); hidden != "" {
			t.Errorf("%s: code blocks must not be indented, because they would not be checked", file)
		}
		known := map[string]string{} // declarations by name
		for _, m := range blocks.FindAllStringSubmatch(read(t, file), -1) {
			src, given := m[2], m[3] != ""
			if given {
				src = m[3]
			} else if m[1] != "go" {
				continue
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

// TestCatalog makes sure that the catalog lists exactly what exists.
func TestCatalog(t *testing.T) {
	page := read(t, "components-catalog.md")
	table, _, _ := strings.Cut(page[strings.Index(page, "\n## Components"):], "\nThe package `ui`")
	fset := token.NewFileSet()
	files, err := filepath.Glob("../widgets/*.go")
	if err != nil {
		t.Fatal(err)
	}
	exists := map[string]bool{}
	for _, name := range files {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			f, ok := d.(*ast.FuncDecl)
			if !ok || f.Recv != nil || !f.Name.IsExported() || f.Type.Results == nil || strings.HasSuffix(name, "_test.go") {
				continue
			}
			exists[f.Name.Name] = true
			if r, ok := f.Type.Results.List[0].Type.(*ast.SelectorExpr); ok && r.Sel.Name == "Node" && !strings.Contains(table, "`"+f.Name.Name+"`") {
				t.Errorf("%s is missing in the catalog", f.Name.Name)
			}
		}
	}
	for _, line := range strings.Split(table, "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 4 || !strings.Contains(cells[2], "Ready") && !strings.Contains(cells[2], "Experimental") {
			continue
		}
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(cells[1], -1) {
			if !exists[m[1]] {
				t.Errorf("the catalog lists %s, which does not exist", m[1])
			}
		}
	}
}
