//go:build goreactgui_inspector

package stylecompiler

import (
	"errors"
	"strings"

	"github.com/mcisback/go-react-gui/style"
)

// Declarations compiles declarations such as "padding: 4px 8px; color: red" for the inspector.
func Declarations(text string) (out []style.Decl, err error) {
	var root block
	parseBlocks("x{"+text+"}", 0, &root)
	if len(root.blocks) != 1 || len(root.decls) > 0 || len(root.blocks[0].blocks) > 0 {
		return nil, errors.New("write it like in a stylesheet: color: red")
	}
	for _, d := range root.blocks[0].decls {
		var found []style.Decl
		var p *problem
		switch {
		case strings.HasPrefix(d.name, "--"):
			found = make([]style.Decl, 1)
			found[0].Token = d.name
			found[0].Value, p = customProperty(d)
		case strings.TrimSpace(d.value) == "":
			return nil, errors.New("there is no value")
		case strings.Contains(d.value, "!important"):
			return nil, errors.New("!important is not supported")
		default:
			found, p = parseDeclaration(strings.ToLower(d.name), d)
		}
		if p != nil {
			return nil, errors.New(strings.TrimSpace(p.msg + ". " + p.note))
		}
		out = append(out, found...)
	}
	if len(out) == 0 {
		return nil, errors.New("write it like in a stylesheet: color: red")
	}
	return out, nil
}
