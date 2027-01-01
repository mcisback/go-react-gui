package main

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const module = "github.com/mcisback/go-react-gui/"

// page is a page of the reference about one package.
type page struct {
	dir, file, title, intro string
}

var pages = []page{
	{"ui", "ui.md", "Package ui", "The core: basic elements, hooks, windows, styles in Go and events."},
	{"widgets", "widgets.md", "Package widgets", "Ready-made components. The [widget guide](../widgets/README.md) shows each of them with a picture and an example."},
	{"charts", "charts.md", "Package charts", "Charts for any amount of data. See [Charts](../widgets/charts.md) for pictures and examples."},
	{"files", "files.md", "Package files", "Components for folders and files. See [Files](../widgets/files.md) for pictures and examples."},
	{"icons", "icons.md", "Package icons", "Icons as paths. `greg icons` lists them in the terminal."},
	{"themes", "themes.md", "Package themes", "The built-in themes. See [Styling](../styling.md)."},
	{"backend/headless", "headless.md", "Package headless", "Runs applications in tests, without a window. See [Testing](../testing.md)."},
	{"devstyles", "devstyles.md", "Package devstyles", "Applies changes of stylesheets to a running application. `greg dev` uses it."},
	{"backend/sdl", "backend-sdl.md", "Package backend/sdl", "The default backend."},
	{"backend/ebitengine", "backend-ebitengine.md", "Package backend/ebitengine", "The alternative backend. See [Choosing a backend](../windows.md#choosing-a-backend)."},
}

type generator struct {
	root     string
	fset     *token.FileSet
	packages map[string]*doc.Package
	structs  map[string]*ast.StructType // by folder and name, also those that are not exported
	missing  []string
	b        strings.Builder
	dir      string            // of the current page
	anchors  map[string]string // of types on the current page
}

func generate(root string) (out map[string]string, missing []string) {
	g := &generator{root: root, fset: token.NewFileSet(), packages: map[string]*doc.Package{}, structs: map[string]*ast.StructType{}}
	out = map[string]string{}
	for _, p := range pages {
		out[p.file] = g.page(p)
	}
	out["greg.md"] = gregPage()
	return out, g.missing
}

// load parses a package in a folder of this repository.
func (g *generator) load(dir string) *doc.Package {
	if p := g.packages[dir]; p != nil {
		return p
	}
	parse := func() map[string]*ast.Package {
		found, err := parser.ParseDir(g.fset, filepath.Join(g.root, filepath.FromSlash(dir)), func(i fs.FileInfo) bool {
			if strings.HasPrefix(i.Name(), "inspect") { // only for the inspector
				return false
			}
			return !strings.HasSuffix(i.Name(), "_test.go") && !strings.HasSuffix(i.Name(), "_windows.go") && !strings.HasSuffix(i.Name(), "_darwin.go")
		}, parser.ParseComments)
		if err != nil {
			panic(err)
		}
		return found
	}
	// Package doc removes everything that is not exported from the syntax tree, also embedded
	// types whose fields can be used.
	for _, p := range parse() {
		ast.Inspect(p, func(n ast.Node) bool {
			if s, ok := n.(*ast.TypeSpec); ok {
				if t, ok := s.Type.(*ast.StructType); ok {
					g.structs[dir+"."+s.Name.Name] = t
				}
			}
			return true
		})
	}
	found := parse()
	for _, p := range found {
		g.packages[dir] = doc.New(p, module+dir, 0)
	}
	return g.packages[dir]
}

func (g *generator) print(format string, args ...any) { fmt.Fprintf(&g.b, format, args...) }

func (g *generator) code(n any) string {
	var b strings.Builder
	(&printer.Config{Mode: printer.UseSpaces, Tabwidth: 4}).Fprint(&b, g.fset, n)
	return b.String()
}

// text turns a comment into Markdown.
func (g *generator) text(p *doc.Package, s string) string {
	if s == "" {
		return ""
	}
	pr := &comment.Printer{HeadingLevel: 4, DocLinkURL: func(*comment.DocLink) string { return "" }}
	parsed := p.Parser().Parse(s)
	md := string(pr.Markdown(parsed))
	// Indented examples become fenced ones.
	var out []string
	code := false
	for _, line := range strings.Split(strings.TrimRight(md, "\n"), "\n") {
		indented := strings.HasPrefix(line, "\t")
		if indented && !code {
			out = append(out, "```go")
			code = true
		} else if !indented && line != "" && code {
			for len(out) > 0 && out[len(out)-1] == "" {
				out = out[:len(out)-1]
			}
			out = append(out, "```", "")
			code = false
		}
		out = append(out, strings.TrimPrefix(line, "\t"))
	}
	if code {
		out = append(out, "```")
	}
	return strings.Join(out, "\n") + "\n"
}

// line turns a comment into the text of a table cell.
func line(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "<", "&lt;")
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func isNode(f *doc.Func) bool {
	r := f.Decl.Type.Results
	if r == nil || len(r.List) != 1 {
		return false
	}
	switch t := r.List[0].Type.(type) {
	case *ast.Ident:
		return t.Name == "Node"
	case *ast.SelectorExpr:
		return t.Sel.Name == "Node"
	}
	return false
}

func anchor(heading string) string {
	return strings.ToLower(regexp.MustCompile(`[^\p{L}\p{N} _-]`).ReplaceAllString(strings.ReplaceAll(heading, " ", "-"), ""))
}

func (g *generator) page(p page) string {
	g.b.Reset()
	g.dir = p.dir
	d := g.load(p.dir)

	var funcs, components []*doc.Func
	add := func(all []*doc.Func) {
		for _, f := range all {
			if strings.Contains(f.Doc, "\nDeprecated: ") {
				continue // former names, which nobody should look up
			}
			if isNode(f) {
				components = append(components, f)
			} else {
				funcs = append(funcs, f)
			}
		}
	}
	add(d.Funcs)
	types := map[string]*doc.Type{}
	for _, t := range d.Types {
		add(t.Funcs)
		types[t.Name] = t
	}
	byName := func(a, b *doc.Func) int { return cmp.Compare(a.Name, b.Name) }
	slices.SortFunc(components, byName)
	slices.SortFunc(funcs, byName)
	var hooks, others []*doc.Func
	for _, f := range funcs {
		if strings.HasPrefix(f.Name, "Use") {
			hooks = append(hooks, f)
		} else {
			others = append(others, f)
		}
	}
	// The properties of a component stand with it.
	used := map[string]bool{}
	for _, f := range components {
		if t := props(f); types[t] != nil {
			used[t] = true
		}
	}
	var rest []*doc.Type
	for _, t := range d.Types {
		if !used[t.Name] {
			rest = append(rest, t)
		}
	}
	g.anchors = map[string]string{}
	for _, t := range rest {
		g.anchors[t.Name] = anchor(t.Name)
	}

	for _, f := range components {
		if t := props(f); used[t] && g.anchors[t] == "" {
			g.anchors[t] = anchor(f.Name) // the table is there
		}
	}

	g.print("<!-- Generated by \"go run ./internal/docgen\" from the source code. Do not edit. -->\n\n# %s\n\n%s\n\n", p.title, p.intro)
	g.print("```go\nimport %q\n```\n\n", module+p.dir)
	index := func(title string, names []string) {
		if len(names) == 0 {
			return
		}
		g.print("**%s:** ", title)
		for i, n := range names {
			if i > 0 {
				g.print(" · ")
			}
			g.print("[`%s`](#%s)", n, anchor(n))
		}
		g.print("\n\n")
	}
	names := func(all []*doc.Func) (out []string) {
		for _, f := range all {
			out = append(out, f.Name)
		}
		return out
	}
	index("Components", names(components))
	index("Hooks", names(hooks))
	index("Functions", names(others))
	var typeNames []string
	for _, t := range rest {
		typeNames = append(typeNames, t.Name)
	}
	index("Types", typeNames)

	if len(components) > 0 {
		g.print("## Components\n\n")
	}
	described := map[string]string{} // properties by the component that has their table
	for _, f := range components {
		g.function(d, f, "###")
		if t := props(f); used[t] {
			if first := described[t]; first != "" {
				g.print("The properties are those of [`%s`](#%s).\n\n", first, anchor(first))
				continue
			}
			described[t] = f.Name
			g.fields(p.dir, d, types[t])
			g.methods(d, types[t])
		}
	}
	if len(hooks) > 0 {
		g.print("## Hooks\n\nHooks are called while a component is evaluated. The `id` tells several uses in one component apart.\n\n")
		for _, f := range hooks {
			g.function(d, f, "###")
		}
	}
	if len(others) > 0 {
		g.print("## Functions\n\n")
		for _, f := range others {
			g.function(d, f, "###")
		}
	}
	if len(rest) > 0 {
		g.print("## Types\n\n")
		for _, t := range rest {
			g.typ(p.dir, d, t)
		}
	}
	if loose := append(slices.Clone(d.Consts), d.Vars...); len(loose) > 0 {
		g.values(d, loose, p.dir)
	}
	return strings.TrimRight(g.b.String(), "\n") + "\n"
}

// props returns the name of the type with the properties of a component.
func props(f *doc.Func) string {
	for _, field := range f.Decl.Type.Params.List {
		t := field.Type
		if i, ok := t.(*ast.IndexExpr); ok {
			t = i.X
		}
		if i, ok := t.(*ast.IndexListExpr); ok {
			t = i.X
		}
		if i, ok := t.(*ast.Ident); ok && strings.HasSuffix(i.Name, "Props") {
			return i.Name
		}
	}
	return ""
}

func (g *generator) function(p *doc.Package, f *doc.Func, level string) {
	if f.Doc == "" {
		g.missing = append(g.missing, g.dir+": function "+f.Name)
	}
	decl := *f.Decl
	decl.Doc, decl.Body = nil, nil
	name := f.Name
	g.print("%s %s\n\n```go\n%s\n```\n\n%s\n", level, name, g.code(&decl), g.text(p, f.Doc))
}

// resolve follows an alias, such as ui.Painter, to the type and its package.
func (g *generator) resolve(dir string, p *doc.Package, t *doc.Type) (string, *doc.Package, *doc.Type) {
	for {
		spec := t.Decl.Specs[0].(*ast.TypeSpec)
		sel, ok := spec.Type.(*ast.SelectorExpr)
		if !spec.Assign.IsValid() || !ok {
			return dir, p, t
		}
		pkg := sel.X.(*ast.Ident).Name
		target := ""
		for _, i := range p.Imports {
			if path.Base(i) == pkg && strings.HasPrefix(i, module) {
				target = strings.TrimPrefix(i, module)
			}
		}
		if target == "" {
			return dir, p, t
		}
		next := g.load(target)
		found := false
		for _, n := range next.Types {
			if n.Name == sel.Sel.Name {
				dir, p, t, found = target, next, n, true
			}
		}
		if !found {
			return dir, p, t
		}
	}
}

func (g *generator) typ(dir string, d *doc.Package, t *doc.Type) {
	g.print("### %s\n\n", t.Name)
	from, p, target := g.resolve(dir, d, t)
	text := cmp.Or(t.Doc, target.Doc)
	if text == "" {
		g.missing = append(g.missing, g.dir+": type "+t.Name)
	}
	g.print("%s\n", g.text(d, text))
	spec := target.Decl.Specs[0].(*ast.TypeSpec)
	if _, ok := spec.Type.(*ast.StructType); ok {
		g.fields(from, p, target)
	} else {
		c := *spec
		c.Doc, c.Comment, c.Assign = nil, nil, token.NoPos
		g.print("```go\ntype %s\n```\n\n", g.code(&c))
	}
	// The names of values are those of the package that the page is about.
	if len(t.Consts) > 0 {
		g.constants(d, t.Consts)
	}
	g.methods(p, target)
}

// fields prints a table with the exported fields of a struct.
func (g *generator) fields(dir string, p *doc.Package, t *doc.Type) {
	s := g.structs[dir+"."+t.Name]
	if s == nil {
		return
	}
	first := true
	row := func(name, typ, about string) {
		if first {
			g.print("| Property | Type | |\n| --- | --- | --- |\n")
			first = false
		}
		if about == "" {
			g.missing = append(g.missing, fmt.Sprintf("%s: %s.%s %s", dir, t.Name, name, typ))
		}
		g.print("| `%s` | %s | %s |\n", name, typ, about)
	}
	var all func(dir string, s *ast.StructType)
	all = func(dir string, s *ast.StructType) {
		for _, f := range s.Fields.List {
			about := line(f.Doc.Text() + " " + f.Comment.Text())
			typ := g.link(g.code(f.Type))
			if len(f.Names) == 0 {
				name := strings.TrimPrefix(g.code(f.Type), "*")
				pkg, short, other := strings.Cut(name, ".")
				if !other {
					short = name
					if ast.IsExported(name) {
						row(name, typ, cmp.Or(about, "All properties of `"+name+"`. Write them as `"+name+": ui."+name+"{…}`."))
						continue
					}
				} else {
					for _, i := range p.Imports {
						if path.Base(i) == pkg && strings.HasPrefix(i, module) {
							dir = strings.TrimPrefix(i, module)
							g.load(dir)
						}
					}
				}
				if inner := g.structs[dir+"."+short]; inner != nil {
					all(dir, inner)
				}
				continue
			}
			var names []string
			for _, n := range f.Names {
				if n.IsExported() {
					names = append(names, n.Name)
				}
			}
			for _, n := range names {
				row(n, typ, cmp.Or(about, describe(t.Name, n)))
			}
		}
	}
	all(dir, s)
	if !first {
		g.print("\n")
	}
}

// link shows a type as code, with a link if it is explained on this page.
func (g *generator) link(typ string) string {
	typ = strings.Join(strings.Fields(typ), " ")
	shown := "`" + strings.ReplaceAll(typ, "|", "\\|") + "`"
	name := strings.TrimLeft(typ, "[]*")
	name, _, _ = strings.Cut(name, "[")
	if g.dir != "ui" {
		if n, ok := strings.CutPrefix(name, "ui."); ok {
			return "[" + shown + "](ui.md#" + anchor(n) + ")"
		}
	}
	if n, ok := strings.CutPrefix(name, "icons."); ok {
		return "[" + shown + "](icons.md#" + anchor(n) + ")"
	}
	if a := g.anchors[name]; a != "" {
		return "[" + shown + "](#" + a + ")"
	}
	return shown
}

func (g *generator) methods(p *doc.Package, t *doc.Type) {
	if len(t.Methods) == 0 {
		return
	}
	g.print("| Method | |\n| --- | --- |\n")
	for _, m := range t.Methods {
		about := line(m.Doc)
		if about == "" {
			about = describe(t.Name, m.Name)
		}
		if about == "" {
			g.missing = append(g.missing, fmt.Sprintf("%s: method %s.%s", g.dir, t.Name, m.Name))
		}
		signature := strings.Join(strings.Fields(strings.TrimPrefix(g.code(m.Decl.Type), "func")), " ")
		g.print("| `%s%s` | %s |\n", m.Name, strings.ReplaceAll(signature, "|", "\\|"), about)
	}
	g.print("\n")
}

// constants prints the values of a type with their comments.
func (g *generator) constants(p *doc.Package, all []*doc.Value) {
	var names, rows, bare []string
	for _, v := range all {
		for _, s := range v.Decl.Specs {
			s := s.(*ast.ValueSpec)
			for _, n := range s.Names {
				if !n.IsExported() {
					continue
				}
				about := cmp.Or(line(s.Doc.Text()+" "+s.Comment.Text()), describe("const", n.Name))
				if about == "" {
					bare = append(bare, n.Name)
				}
				names = append(names, "`"+n.Name+"`")
				rows = append(rows, fmt.Sprintf("| `%s` | %s |\n", n.Name, about))
			}
		}
	}
	if len(names) > 40 { // keys, whose names say everything
		g.print("%s\n\n", strings.Join(names, ", "))
		return
	}
	for _, n := range bare {
		g.missing = append(g.missing, g.dir+": value "+n)
	}
	g.print("| Value | |\n| --- | --- |\n%s\n", strings.Join(rows, ""))
}

func (g *generator) values(p *doc.Package, all []*doc.Value, dir string) {
	g.print("## Constants and variables\n\n")
	for _, v := range all {
		if dir == "icons" {
			var names []string
			for _, s := range v.Decl.Specs {
				for _, n := range s.(*ast.ValueSpec).Names {
					names = append(names, "`"+n.Name+"`")
				}
			}
			g.print("%s\n", strings.Join(names, ", "))
			continue
		}
		if v.Doc != "" {
			g.print("%s\n", g.text(p, v.Doc))
		}
		var names []string
		simple := true
		for _, s := range v.Decl.Specs {
			s := s.(*ast.ValueSpec)
			if s.Doc.Text()+s.Comment.Text() != "" {
				simple = false
			}
			for _, n := range s.Names {
				if n.IsExported() {
					names = append(names, "`"+n.Name+"`")
				}
			}
		}
		if len(names) == 0 {
			continue
		}
		if simple {
			g.print("%s\n\n", strings.Join(names, ", "))
		} else {
			g.constants(p, []*doc.Value{v})
		}
	}
}
