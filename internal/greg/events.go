package greg

import (
	"cmp"
	"encoding/json"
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

const eventsHelp = `
  greg events            all controllers of the project
  greg events login      only those that have to do with it
  greg events -check     only the problems; the exit code is 1 if there are any

For each controller, it shows its component, its methods with the elements whose events they
handle, and the events that it sends and catches. It finds events that nobody catches, and methods
that nothing uses. It only reads the code, so the application does not have to run or compile.

flags:
  -check    only problems, for CI
  -json     for programs`

// spot is a place in the code.
type spot struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

func (s spot) String() string { return fmt.Sprintf("%s:%d", s.File, s.Line) }

type controllerInfo struct {
	Name    string `json:"name"`
	At      spot   `json:"at"`
	dir     string
	Views   []viewInfo   `json:"views"` // the components that use it
	Methods []methodInfo `json:"methods"`
	Sends   []eventInfo  `json:"sends"`
	Catches []eventInfo  `json:"catches"`
}

type viewInfo struct {
	Name string `json:"name"`
	At   spot   `json:"at"`
}

type methodInfo struct {
	Name   string    `json:"name"`
	At     spot      `json:"at"`
	UsedBy []useInfo `json:"usedBy"`
}

type useInfo struct {
	What string `json:"what"` // OnClick of ui.ButtonWithProps, or the name of a function
	At   spot   `json:"at"`
}

type eventInfo struct {
	Event  string `json:"event"`
	Method string `json:"method"`
	At     spot   `json:"at"`
	// To are the methods that catch an event that is sent.
	To []string `json:"to,omitempty"`
}

type problemInfo struct {
	Text string `json:"text"`
	At   spot   `json:"at"`
}

// lifecycle are methods that the framework calls.
var lifecycle = []string{"Events", "Mounted", "Removed"}

// controllers reads all controllers of a project from its code.
func controllers(root string) (all []*controllerInfo, problems []problemInfo, err error) {
	fset := token.NewFileSet()
	type source struct {
		file *ast.File
		name string
		dir  string
	}
	var files []source
	err = filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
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
		if f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution); err == nil {
			files = append(files, source{f, filepath.ToSlash(name), filepath.Dir(name)})
		} else {
			problems = append(problems, problemInfo{"the file has a mistake, so it was left out: " + err.Error(), spot{filepath.ToSlash(name), 1}})
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	at := func(s source, n ast.Node) spot { return spot{s.name, fset.Position(n.Pos()).Line} }

	// The types.
	for _, s := range files {
		ast.Inspect(s.file, func(n ast.Node) bool {
			t, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := t.Type.(*ast.StructType)
			if !ok {
				return true
			}
			for _, f := range st.Fields.List {
				if len(f.Names) == 0 && isUI(f.Type, "Controller") {
					all = append(all, &controllerInfo{Name: t.Name.Name, At: at(s, t), dir: s.dir})
				}
			}
			return true
		})
	}
	find := func(dir, name string) *controllerInfo {
		i := slices.IndexFunc(all, func(c *controllerInfo) bool { return c.Name == name && (dir == "" || c.dir == dir) })
		if i < 0 {
			return nil
		}
		return all[i]
	}

	// Their methods, and what the functions that create them return.
	creates := map[string]*controllerInfo{} // by folder and name
	takes := map[string]string{}            // the type of the first parameter, by controller and method
	for _, s := range files {
		for _, d := range s.file.Decls {
			d, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if d.Recv == nil {
				if star, ok := results(d).(*ast.StarExpr); ok {
					if c := find(s.dir, typeName(star.X)); c != nil {
						creates[s.dir+"\x00"+d.Name.Name] = c
					}
				}
				continue
			}
			c := find(s.dir, typeName(d.Recv.List[0].Type))
			if c == nil {
				continue
			}
			if p := d.Type.Params.List; len(p) > 0 {
				takes[c.dir+"\x00"+c.Name+"\x00"+d.Name.Name] = typeName(p[0].Type)
			}
			if !slices.Contains(lifecycle, d.Name.Name) {
				c.Methods = append(c.Methods, methodInfo{Name: d.Name.Name, At: at(s, d)})
			}
		}
	}

	// Who uses the methods, and which events are sent and caught.
	use := func(c *controllerInfo, method, what string, where spot) {
		for i := range c.Methods {
			m := &c.Methods[i]
			if m.Name == method && !slices.ContainsFunc(m.UsedBy, func(u useInfo) bool { return u.At == where && u.What == what }) {
				m.UsedBy = append(m.UsedBy, useInfo{what, where})
			}
		}
	}
	for _, s := range files {
		for _, d := range s.file.Decls {
			d, ok := d.(*ast.FuncDecl)
			if !ok || d.Body == nil {
				continue
			}
			vars := map[string]*controllerInfo{} // variables that hold a controller
			inside := ""
			var own *controllerInfo
			if d.Recv != nil {
				if own = find(s.dir, typeName(d.Recv.List[0].Type)); own != nil && len(d.Recv.List[0].Names) > 0 {
					vars[d.Recv.List[0].Names[0].Name] = own
					inside = own.Name + "." + d.Name.Name
				}
			}
			var stack []ast.Node
			ast.Inspect(d.Body, func(n ast.Node) bool {
				if n == nil {
					stack = stack[:len(stack)-1]
					return true
				}
				stack = append(stack, n)
				switch n := n.(type) {
				case *ast.AssignStmt:
					if len(n.Lhs) == 1 && len(n.Rhs) == 1 {
						name, _ := n.Lhs[0].(*ast.Ident)
						if c := used(n.Rhs[0], s.dir, creates, find); c != nil && name != nil {
							vars[name.Name] = c
							c.Views = append(c.Views, viewInfo{d.Name.Name, at(s, d)})
						}
					}
				case *ast.CallExpr:
					sel, ok := n.Fun.(*ast.SelectorExpr)
					if !ok || own == nil || len(n.Args) != 1 {
						break
					}
					if x, ok := sel.X.(*ast.Ident); ok && vars[x.Name] == own && sel.Sel.Name == "Emit" {
						own.Sends = append(own.Sends, eventInfo{Event: valueType(n.Args[0]), Method: d.Name.Name, At: at(s, n)})
					}
					if isUI(sel, "Catch") {
						if m, ok := n.Args[0].(*ast.SelectorExpr); ok {
							own.Catches = append(own.Catches, eventInfo{Event: takes[own.dir+"\x00"+own.Name+"\x00"+m.Sel.Name], Method: m.Sel.Name, At: at(s, n)})
							use(own, m.Sel.Name, "ui.Catch", at(s, n))
						}
					}
				case *ast.SelectorExpr:
					x, ok := n.X.(*ast.Ident)
					if !ok || vars[x.Name] == nil {
						break
					}
					if inside != "" && d.Name.Name == "Events" {
						break // ui.Catch says it
					}
					if inside != "" {
						use(vars[x.Name], n.Sel.Name, inside, at(s, n))
					} else {
						use(vars[x.Name], n.Sel.Name, usage(stack), at(s, n))
					}
				}
				return true
			})
		}
	}

	// What does not fit together.
	for _, c := range all {
		for i := range c.Sends {
			e := &c.Sends[i]
			for _, o := range all {
				for _, k := range o.Catches {
					if k.Event == e.Event && e.Event != "" {
						e.To = append(e.To, o.Name+"."+k.Method)
					}
				}
			}
			if len(e.To) == 0 && e.Event != "" {
				problems = append(problems, problemInfo{fmt.Sprintf("%s.%s sends %s, but no controller catches it", c.Name, e.Method, e.Event), e.At})
			}
		}
		for _, k := range c.Catches {
			if k.Event != "" && !slices.ContainsFunc(all, func(o *controllerInfo) bool {
				return slices.ContainsFunc(o.Sends, func(e eventInfo) bool { return e.Event == k.Event || e.Event == "" })
			}) {
				problems = append(problems, problemInfo{fmt.Sprintf("%s catches %s, but nobody sends it", c.Name, k.Event), k.At})
			}
		}
		for _, m := range c.Methods {
			if len(m.UsedBy) == 0 {
				problems = append(problems, problemInfo{fmt.Sprintf("%s.%s is not used", c.Name, m.Name), m.At})
			}
		}
		if len(c.Views) == 0 {
			problems = append(problems, problemInfo{fmt.Sprintf("no component uses %s with ui.UseController", c.Name), c.At})
		}
	}
	slices.SortFunc(all, func(a, b *controllerInfo) int { return cmp.Or(cmp.Compare(a.dir, b.dir), cmp.Compare(a.Name, b.Name)) })
	slices.SortStableFunc(problems, func(a, b problemInfo) int {
		return cmp.Or(cmp.Compare(a.At.File, b.At.File), cmp.Compare(a.At.Line, b.At.Line))
	})
	return all, problems, nil
}

// typeName returns the name of a type without its package and pointer.
func typeName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.StarExpr:
		return typeName(e.X)
	case *ast.IndexExpr:
		return typeName(e.X)
	}
	return ""
}

// valueType returns the name of the type of a value such as Saved{ID: 1}, or "" if the code does not say it.
func valueType(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.CompositeLit:
		return typeName(e.Type)
	case *ast.UnaryExpr:
		return valueType(e.X)
	}
	return ""
}

// used returns the controller of a call of ui.UseController.
func used(e ast.Expr, dir string, creates map[string]*controllerInfo, find func(dir, name string) *controllerInfo) *controllerInfo {
	call, ok := e.(*ast.CallExpr)
	if !ok || !isUI(call.Fun, "UseController") || len(call.Args) != 2 {
		return nil
	}
	switch f := call.Args[1].(type) {
	case *ast.Ident:
		return creates[dir+"\x00"+f.Name]
	case *ast.SelectorExpr: // from another package
		for k, c := range creates {
			if strings.HasSuffix(k, "\x00"+f.Sel.Name) {
				return c
			}
		}
	case *ast.FuncLit:
		if f.Type.Results != nil && len(f.Type.Results.List) == 1 {
			return find(dir, typeName(f.Type.Results.List[0].Type))
		}
	}
	return nil
}

// usage says what a method is used for, from the nodes around it: "OnClick of ui.ButtonWithProps".
func usage(stack []ast.Node) string {
	prop := ""
	for _, n := range slices.Backward(stack[:len(stack)-1]) {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			if k, ok := n.Key.(*ast.Ident); ok && prop == "" {
				prop = k.Name
			}
		case *ast.CallExpr:
			name := ""
			switch f := n.Fun.(type) {
			case *ast.SelectorExpr:
				if x, ok := f.X.(*ast.Ident); ok {
					name = x.Name + "." + f.Sel.Name
				}
			case *ast.Ident:
				name = f.Name
			}
			switch {
			case name == "ui.With", name == "ui.Drop", name == "ui.DropFiles":
				continue // it only passes the method on
			case prop != "" && name != "":
				return prop + " of " + name
			case name != "":
				return name
			}
		}
	}
	return cmp.Or(prop, "the view")
}

func (c *cli) events(args []string) error {
	f := c.flags()
	check, asJSON := f.Bool("check", false, ""), f.Bool("json", false, "")
	args, err := parse(f, args)
	if err != nil {
		return err
	}
	if _, err := c.open(); err != nil {
		return err
	}
	all, problems, err := controllers(".")
	if err != nil {
		return err
	}
	matches := func(v any) bool {
		text, _ := json.Marshal(v)
		s := strings.ToLower(string(text))
		return !slices.ContainsFunc(args, func(a string) bool { return !strings.Contains(s, strings.ToLower(a)) })
	}
	all = slices.DeleteFunc(all, func(i *controllerInfo) bool { return !matches(i) })
	problems = slices.DeleteFunc(problems, func(p problemInfo) bool { return !matches(p) })
	failed := func() error {
		if *check && len(problems) > 0 {
			return errProblems
		}
		return nil
	}
	if *asJSON {
		e := json.NewEncoder(c.out)
		e.SetIndent("", "  ")
		e.SetEscapeHTML(false)
		if err := e.Encode(map[string]any{"controllers": append([]*controllerInfo{}, all...), "problems": append([]problemInfo{}, problems...)}); err != nil {
			return err
		}
		return failed()
	}
	if !*check {
		if len(all) == 0 && len(problems) == 0 {
			fmt.Fprintf(c.out, "There are no controllers here. This makes one: greg make:component LoginForm -controller\n%s\n", controllerGuide)
			return nil
		}
		for i, k := range all {
			if i > 0 {
				fmt.Fprintln(c.out)
			}
			c.printController(k)
		}
	}
	if len(problems) > 0 {
		if !*check && len(all) > 0 {
			fmt.Fprintln(c.out)
		}
		fmt.Fprintln(c.out, c.paint(c.out, bold, "Problems"))
		for _, p := range problems {
			fmt.Fprintf(c.out, "  %s: %s\n", c.paint(c.out, red, p.At.String()), p.Text)
		}
	} else if *check {
		fmt.Fprintf(c.out, "%d controllers, no problems\n", len(all))
	}
	return failed()
}

var errProblems = errors.New("there are problems with events")

func (c *cli) printController(k *controllerInfo) {
	line := func(name, text string, at fmt.Stringer) {
		fmt.Fprintf(c.out, "  %s %-46s %s\n", c.paint(c.out, green, fmt.Sprintf("%-18s", name)), text, c.paint(c.out, gray, at.String()))
	}
	var views []string
	for _, v := range k.Views {
		views = append(views, v.Name)
	}
	fmt.Fprintf(c.out, "%s for %s  %s\n", c.paint(c.out, bold, k.Name), cmp.Or(strings.Join(slices.Compact(views), ", "), "nobody"), c.paint(c.out, gray, k.At.String()))
	for _, m := range k.Methods {
		if len(m.UsedBy) == 0 {
			line(m.Name, "not used", m.At)
		}
		for i, u := range m.UsedBy {
			name := m.Name
			if i > 0 {
				name = ""
			}
			if u.What == "ui.Catch" {
				for _, e := range k.Catches {
					if e.Method == m.Name {
						line(name, "catches "+e.Event, m.At)
					}
				}
				continue
			}
			line(name, u.What, u.At)
		}
	}
	for _, e := range k.Sends {
		to := "nobody catches it"
		if len(e.To) > 0 {
			to = "caught by " + strings.Join(slices.Compact(e.To), ", ")
		}
		line("→ "+cmp.Or(e.Event, "an event"), to, e.At)
	}
}
