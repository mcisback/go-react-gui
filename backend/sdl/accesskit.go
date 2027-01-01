package sdl

import (
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/mcisback/go-react-gui/backend/sdl/internal/libaccesskit"
)

// This file is a minimal binding for the functions of AccessKit that reader.go uses. The values were taken from the header of
// version 0.24.0, and can be different in others.

type (
	akRect      struct{ x0, y0, x1, y1 float64 }
	akPosition  struct{ node, character uint64 }
	akSelection struct{ anchor, focus akPosition }
)

// akRequest is accesskit_action_request.
type akRequest struct {
	action  uint8
	_       [23]byte // with the tree, which is always the same
	node    uint64
	hasData bool
	_       [7]byte
	tag     int32
	_       int32
	text    *byte // for the tag akDataValue
}

const akDataValue = 1

// Actions.
const (
	akClick          = 0
	akFocus          = 1
	akCollapse       = 3
	akExpand         = 4
	akDecrement      = 6
	akIncrement      = 7
	akScrollIntoView = 15
	akSetValue       = 20
)

var ak struct {
	NodeNew              func(role uint8) uintptr
	AddAction            func(node uintptr, action uint8)
	SetChildren          func(node uintptr, n uintptr, ids *uint64)
	SetLabel             func(node uintptr, s string)
	SetValue             func(node uintptr, s string)
	SetBounds            func(node uintptr, r akRect)
	SetNumber            func(node uintptr, v float64)
	SetMin               func(node uintptr, v float64)
	SetMax               func(node uintptr, v float64)
	SetLevel             func(node uintptr, v uintptr)
	SetSize              func(node uintptr, v uintptr)
	SetPosition          func(node uintptr, v uintptr)
	SetToggled           func(node uintptr, v uint8)
	SetSelected          func(node uintptr, v bool)
	SetExpanded          func(node uintptr, v bool)
	SetInvalid           func(node uintptr, v uint8)
	SetLive              func(node uintptr, v uint8)
	SetDisabled          func(node uintptr)
	SetReadOnly          func(node uintptr)
	SetCharacters        func(node uintptr, n uintptr, lengths *byte)
	SetWords             func(node uintptr, n uintptr, starts *byte)
	SetSelection         func(node uintptr, s akSelection)
	UpdateNew            func(focus uint64) uintptr
	UpdatePush           func(update uintptr, id uint64, node uintptr)
	UpdateSetTree        func(update, tree uintptr)
	TreeNew              func(root uint64) uintptr
	TreeSetToolkit       func(tree uintptr, name string)
	RequestFree          func(request *akRequest)
	New                  func(window, activate, data, act, data2 uintptr) uintptr
	Free                 func(adapter uintptr)
	Update               func(adapter, factory, data uintptr) uintptr
	RaiseEvents          func(events uintptr)
	SetFocused           func(adapter uintptr, on bool) uintptr
	UnixNew              func(activate, data, act, data2, deactivate, data3 uintptr) uintptr
	UnixSetBounds        func(adapter uintptr, outer, inner akRect)
	ForwardFocusOfWindow func(class string)
}

func akFunctions() map[string]any {
	return map[string]any{
		"node_new": &ak.NodeNew, "node_add_action": &ak.AddAction, "node_set_children": &ak.SetChildren, "node_set_label": &ak.SetLabel,
		"node_set_value": &ak.SetValue, "node_set_bounds": &ak.SetBounds, "node_set_numeric_value": &ak.SetNumber,
		"node_set_min_numeric_value": &ak.SetMin, "node_set_max_numeric_value": &ak.SetMax, "node_set_level": &ak.SetLevel,
		"node_set_size_of_set": &ak.SetSize, "node_set_position_in_set": &ak.SetPosition, "node_set_toggled": &ak.SetToggled,
		"node_set_selected": &ak.SetSelected, "node_set_expanded": &ak.SetExpanded, "node_set_invalid": &ak.SetInvalid, "node_set_live": &ak.SetLive,
		"node_set_disabled": &ak.SetDisabled, "node_set_read_only": &ak.SetReadOnly, "node_set_character_lengths": &ak.SetCharacters,
		"node_set_word_starts": &ak.SetWords, "node_set_text_selection": &ak.SetSelection, "tree_update_with_focus": &ak.UpdateNew,
		"tree_update_push_node": &ak.UpdatePush, "tree_update_set_tree_info": &ak.UpdateSetTree, "tree_info_new": &ak.TreeNew,
		"tree_info_set_toolkit_name": &ak.TreeSetToolkit, "action_request_free": &ak.RequestFree,
	}
}

// loadAccessKit makes the functions available. Without them, everything works except for screen readers.
var loadAccessKit = sync.OnceValue(func() (err error) {
	if os.Getenv(libaccesskit.EnvPath) == "off" {
		return errors.New("turned off")
	}
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("the AccessKit library lacks functions; it has to be version %s: %v", libaccesskit.Version, v)
		}
		if err != nil {
			log.Printf("screen readers cannot be used: %v", err)
		}
	}()
	lib, err := libaccesskit.Load()
	if err != nil {
		return err
	}
	for _, list := range []map[string]any{akFunctions(), akSystem()} {
		for name, fn := range list {
			purego.RegisterLibFunc(fn, lib, "accesskit_"+name)
		}
	}
	return nil
})

// bytesOf returns a pointer for a C function that copies them.
func bytesOf[T any](s []T) *T { return unsafe.SliceData(s) }
