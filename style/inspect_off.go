//go:build !goreactgui_inspector

package style

// edits are what the inspector changes while an application runs. Without the inspector, there are none: this type
// consists of nothing, and its methods return what they get.
type edits struct{}

func (edits) decls(r *Rule) []Decl { return r.Decls }
func (edits) tokens(*Computed)     {}
