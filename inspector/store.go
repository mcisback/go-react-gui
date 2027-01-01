//go:build goreactgui_inspector

package inspector

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mcisback/go-react-gui/internal/runtime"
)

// Variable names the environment variable with a file in which "greg dev" lets the inspector remember what it showed,
// since every change of the code starts the application again.
const Variable = "GOREACTGUI_INSPECTOR"

type store struct {
	path  string
	saved saved
}

type saved struct {
	Known           bool
	Picking, Inside bool
	Width, Height   int
	X, Y            int
	AppX, AppY      int
	Selected        []string // the way from the outside to the selected one
}

func (s *store) load() {
	if s.path == "" {
		return
	}
	if data, err := os.ReadFile(s.path); err == nil && json.Unmarshal(data, &s.saved) != nil {
		s.saved = saved{}
	}
}

func (s *store) save(now saved) {
	if s.path == "" || fmt.Sprint(now) == fmt.Sprint(s.saved) {
		return
	}
	s.saved = now
	if data, err := json.Marshal(now); err == nil {
		os.WriteFile(s.path, data, 0o600) // it is only a convenience
	}
}

// step describes one part of the way to an instance: what it is, and the position among its siblings.
func step(i *runtime.Instance, index int) string {
	name := "-"
	if t, ok := titleOf(i); ok {
		if name = t.component; name == "" {
			name = t.element.Name + "#" + t.element.ID
		}
	}
	return fmt.Sprintf("%d %s", index, name)
}

// way returns how to find an instance again after the application was started again.
func way(root, i *runtime.Instance) (out []string) {
	for ; i != nil && i != root; i = i.Parent() {
		index := 0
		if p := i.Parent(); p != nil {
			for j, c := range p.Inside() {
				if c == i {
					index = j
				}
			}
		}
		out = append([]string{step(i, index)}, out...)
	}
	return out
}

// find follows the way. It returns nil if something on it is different now.
func find(root *runtime.Instance, steps []string) *runtime.Instance {
	if len(steps) == 0 {
		return nil
	}
	i := root
next:
	for _, s := range steps {
		for j, c := range i.Inside() {
			if step(c, j) == s {
				i = c
				continue next
			}
		}
		return nil
	}
	return i
}
