//go:build !goreactgui_inspector

package scene

import "github.com/mcisback/go-react-gui/style"

// edits are what the inspector changes for single elements. Without the inspector, this consists of nothing.
type edits struct{}

func (edits) apply(_ *Node, look, _, _ *style.Computed) *style.Computed { return look }
func (edits) forget(*Node)                                              {}
