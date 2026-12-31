package greg

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

// found is a component in the code of a project.
type found struct {
	name  string
	file  string // from the folder of the project, with slashes
	line  int
	pkg   string
	props bool
	about string
}

// scan finds the components in a project: functions that take a ui.Context and perhaps properties, and
// return a ui.Node.
func scan(root string) ([]found, error) {
	var all []found
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if base := d.Name(); name != root && (strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_") || base == "node_modules" || base == "testdata" || base == "bin" || base == "dist") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_styles.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil // it is being written
		}
		for _, d := range f.Decls {
			d, ok := d.(*ast.FuncDecl)
			if !ok || d.Recv != nil || d.Type.TypeParams != nil || !isUI(results(d), "Node") {
				continue
			}
			in := d.Type.Params.List
			if len(in) == 0 || len(in) > 2 || len(in[0].Names) > 1 || !isUI(in[0].Type, "Context") {
				continue
			}
			c := found{name: d.Name.Name, file: filepath.ToSlash(name), line: fset.Position(d.Pos()).Line, pkg: f.Name.Name}
			if len(in) == 2 {
				if len(in[1].Names) > 1 {
					continue
				}
				if _, several := in[1].Type.(*ast.Ellipsis); several {
					continue // a hook such as Provide
				}
				c.props = true
			}
			c.about, _, _ = strings.Cut(strings.Join(strings.Fields(d.Doc.Text()), " "), ". ")
			all = append(all, c)
		}
		return nil
	})
	slices.SortStableFunc(all, func(a, b found) int {
		// App first, then by folder.
		return cmp.Or(cmp.Compare(strings.Count(a.file, "/"), strings.Count(b.file, "/")), cmp.Compare(filepath.Dir(a.file), filepath.Dir(b.file)), cmp.Compare(a.name, b.name))
	})
	return all, err
}

func results(d *ast.FuncDecl) ast.Expr {
	if d.Type.Results == nil || len(d.Type.Results.List) != 1 {
		return nil
	}
	return d.Type.Results.List[0].Type
}

func isUI(e ast.Expr, name string) bool {
	s, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	return ok && x.Name == "ui" && s.Sel.Name == name
}

const listComponentsHelp = `
  greg list:components           everything that you can use
  greg list:components button    only what has to do with buttons

Shows the components of the project, where they are and how to place them, and then the
ready-made ones.`

func (c *cli) listComponents(args []string) error {
	args, err := parse(c.flags(), args)
	if err != nil {
		return err
	}
	matches := func(texts ...string) bool {
		all := strings.ToLower(strings.Join(texts, " "))
		return !slices.ContainsFunc(args, func(a string) bool { return !strings.Contains(all, strings.ToLower(a)) })
	}
	if _, err := c.open(); err != nil {
		return err
	}
	own, err := scan(".")
	if err != nil {
		return err
	}
	fmt.Fprintf(c.out, "%s\n", c.paint(c.out, bold, "In this project"))
	count := 0
	for _, f := range own {
		if !matches(f.name, f.about, f.file) {
			continue
		}
		count++
		name := f.name
		if f.pkg != "main" {
			name = f.pkg + "." + name
		}
		use := "ui.Component(" + name + ")"
		if f.props {
			use = "ui.ComponentWithProps(" + name + ", …)"
		}
		fmt.Fprintf(c.out, "  %s %s  %s\n", c.paint(c.out, green, fmt.Sprintf("%-22s", f.name)), fmt.Sprintf("%-48s", use), c.paint(c.out, gray, fmt.Sprintf("%s:%d", f.file, f.line)))
	}
	if count == 0 {
		fmt.Fprintln(c.out, "  none")
	}
	fmt.Fprintf(c.out, "\n%s\n", c.paint(c.out, bold, "Ready-made"))
	last, names := "", []string(nil)
	flush := func() {
		if len(names) > 0 {
			fmt.Fprintf(c.out, "  %s %s\n", c.paint(c.out, green, fmt.Sprintf("%-30s", last)), strings.Join(names, ", "))
		}
		names = nil
	}
	for _, w := range catalog {
		if w.group != last {
			flush()
			last = w.group
		}
		if matches(w.name, w.about, w.words, w.group) {
			names = append(names, w.name)
		}
	}
	flush()
	c.note("\nA new one: greg make:component LoginButton. More about the ready-made ones: greg list:widgets")
	return nil
}

const listWidgetsHelp = `
  greg list:widgets           all of them
  greg list:widgets date      only what has to do with dates

To begin a component with one: greg make:component --date-picker Birthday`

func (c *cli) listWidgets(args []string) error {
	args, err := parse(c.flags(), args)
	if err != nil {
		return err
	}
	last := ""
	for _, w := range catalog {
		all := strings.ToLower(strings.Join([]string{w.name, w.pkg, w.about, w.words, w.group}, " "))
		if slices.ContainsFunc(args, func(a string) bool { return !strings.Contains(all, strings.ToLower(a)) }) {
			continue
		}
		if w.group != last {
			if last != "" {
				fmt.Fprintln(c.out)
			}
			fmt.Fprintf(c.out, "%s\n", c.paint(c.out, bold, w.group))
			last = w.group
		}
		name := w.pkg + "." + w.name
		if w.make == "form" {
			name = w.pkg + ".UseForm"
		}
		fmt.Fprintf(c.out, "  %s %s\n", c.paint(c.out, green, fmt.Sprintf("%-26s", name)), w.about)
	}
	if last == "" {
		return errors.New("nothing has to do with that; \"greg list:widgets\" shows all")
	}
	c.note("\nWith pictures and code: %s\nBegin a component with one: greg make:component --button LoginButton", guide+"README.md")
	return nil
}
