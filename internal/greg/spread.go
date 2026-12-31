package greg

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"unicode/utf8"
)

// lineLimit is how long a line of generated code can be before it is spread over several ones.
const lineLimit = 90

// spread makes long lines of Go code easier to read: elements get a line for each property, and containers one for each
// child. gofmt does not do that. The code must be a complete file.
//
//	return ui.RowWithProps(ui.StackProps{Gap: 8},
//		label,
//		ui.ButtonWithProps(ui.ButtonProps{
//			Text:    "Save",
//			OnClick: c.Save,
//		}),
//	)
func spread(code []byte) ([]byte, error) {
	code, err := format.Source(code)
	for range 200 {
		var next []byte
		if err != nil {
			return nil, err
		}
		if next, err = spreadOnce(code); err != nil || next == nil {
			return code, err
		}
		code, err = format.Source(next)
	}
	return code, err
}

// spreadOnce breaks the outermost element in the first line that is too long. It returns nil if there is none.
func spreadOnce(code []byte) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", code, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	at := func(p token.Pos) int { return fset.Position(p).Offset }
	line := func(p token.Pos) int { return fset.Position(p).Line }
	long, tooLong := map[int]bool{}, map[int]bool{}
	for i, l := range bytes.Split(code, []byte("\n")) {
		text := string(l)
		if j := strings.Index(text, " // "); j >= 0 {
			text = text[:j] // comments may be longer
		}
		width := utf8.RuneCountInString(strings.ReplaceAll(text, "\t", "    "))
		long[i+1], tooLong[i+1] = width > lineLimit, width > lineLimit+20
	}
	var breaks []int // where new lines begin
	comma := -1      // where one is missing at the end
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil || breaks != nil {
			return false
		}
		if !long[line(n.Pos())] && line(n.Pos()) == line(n.End()) {
			return false
		}
		// begins reports whether something is the first in its line.
		begins := func(p token.Pos) bool {
			before := code[:at(p)]
			return len(bytes.TrimSpace(before[bytes.LastIndexByte(before, '\n')+1:])) == 0
		}
		if parts, end := spreadParts(n); len(parts) > 0 && line(n.Pos()) != line(end) {
			// It has several lines already. Then each part gets its own, and so does the bracket at the end. A single part
			// may stay behind the properties: }, ui.Text("Hello"))
			if len(parts) == 1 && !begins(parts[0].Pos()) {
				return true
			}
			for _, p := range parts {
				if !begins(p.Pos()) {
					breaks = append(breaks, at(p.Pos()))
				}
			}
			if !begins(end) {
				breaks = append(breaks, at(end))
				if last := bytes.TrimRight(code[:at(end)], " "); last[len(last)-1] != ',' {
					comma = at(end)
				}
			}
			return breaks == nil
		}
		var parts []ast.Expr
		var end token.Pos
		switch n := n.(type) {
		case *ast.CompositeLit:
			if len(n.Elts) == 0 || !long[line(n.Lbrace)] || line(n.Lbrace) != line(n.Rbrace) || at(n.Rbrace)-at(n.Pos()) < 40 {
				return true
			}
			if !named(n) && !slices.ContainsFunc(n.Elts, big) {
				return true // a list of short values
			}
			if len(n.Elts) == 1 && !tooLong[line(n.Lbrace)] {
				return true // a line for a single property does not make it easier to read
			}
			parts, end = n.Elts, n.Rbrace
		case *ast.CallExpr:
			if len(n.Args) < 2 || !long[line(n.Lparen)] || line(n.Lparen) != line(n.Rparen) || n.Ellipsis != token.NoPos || at(n.Rparen)-at(n.Pos()) < 40 || !container(n) {
				return true
			}
			parts, end = n.Args, n.Rparen
			if _, props := n.Args[0].(*ast.CompositeLit); props {
				parts = parts[1:] // the properties stay behind the name
			}
		default:
			return true
		}
		for _, p := range parts {
			breaks = append(breaks, at(p.Pos()))
		}
		breaks = append(breaks, at(end))
		if last := bytes.TrimRight(code[:at(end)], " \t\n"); last[len(last)-1] != ',' {
			comma = at(end)
		}
		return false
	})
	if breaks == nil {
		return nil, nil
	}
	var out bytes.Buffer
	from := 0
	for _, b := range breaks {
		out.Write(bytes.TrimRight(code[from:b], " "))
		if b == comma {
			out.WriteByte(',')
		}
		out.WriteByte('\n')
		from = b
	}
	out.Write(code[from:])
	return out.Bytes(), nil
}

// spreadParts returns what gets lines of its own in something that has several lines, and the bracket at the end.
func spreadParts(n ast.Node) ([]ast.Expr, token.Pos) {
	switch n := n.(type) {
	case *ast.CompositeLit:
		if len(n.Elts) == 0 {
			return nil, n.Rbrace
		}
		if named(n) || slices.ContainsFunc(n.Elts, func(e ast.Expr) bool {
			switch e := e.(type) {
			case *ast.CompositeLit:
				return named(e)
			case *ast.CallExpr:
				return element(e)
			}
			return false // short values, such as numbers and points
		}) {
			return n.Elts, n.Rbrace
		}
		return nil, n.Rbrace
	case *ast.CallExpr:
		if n.Ellipsis != token.NoPos || !container(n) {
			return nil, n.Rparen
		}
		if _, props := n.Args[0].(*ast.CompositeLit); props {
			return n.Args[1:], n.Rparen
		}
		return n.Args, n.Rparen
	}
	return nil, token.NoPos
}

// container reports whether a call makes an element with others inside, such as ui.RowWithProps(ui.StackProps{…}, a, b).
func container(n *ast.CallExpr) bool {
	if !element(n) || len(n.Args) < 2 {
		return false
	}
	name := n.Fun
	if i, ok := name.(*ast.IndexExpr); ok {
		name = i.X
	}
	called := name.(*ast.SelectorExpr).Sel.Name
	if called == "TextWithProps" {
		return false
	}
	if called == "Fragment" || called == "StatusBar" || slices.ContainsFunc(splitFunctions, func(s split) bool { return s.name == called }) {
		return true // they have only children
	}
	props, ok := n.Args[0].(*ast.CompositeLit)
	if !ok {
		return false
	}
	s, ok := props.Type.(*ast.SelectorExpr)
	return ok && strings.HasSuffix(s.Sel.Name, "Props")
}

// named reports whether a literal has names in front of its values.
func named(n *ast.CompositeLit) bool {
	if len(n.Elts) == 0 {
		return false
	}
	_, ok := n.Elts[0].(*ast.KeyValueExpr)
	return ok
}

// element reports whether a call makes an element, such as ui.Text("Hello").
func element(n *ast.CallExpr) bool {
	f := n.Fun
	if i, ok := f.(*ast.IndexExpr); ok {
		f = i.X
	}
	s, ok := f.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	return ok && slices.Contains([]string{"ui", "widgets", "charts", "files"}, x.Name) && !strings.HasPrefix(s.Sel.Name, "Use")
}

// big reports whether a value of a list deserves a line of its own.
func big(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.CompositeLit:
		return true
	case *ast.CallExpr:
		return element(e)
	}
	return false
}
