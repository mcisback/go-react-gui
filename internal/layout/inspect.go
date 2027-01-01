//go:build goreactgui_inspector

package layout

import "strconv"

// Text writes a dimension as in a stylesheet.
func (d Dimension) Text() string {
	v := strconv.FormatFloat(d.value, 'f', -1, 64)
	switch d.unit {
	case unitPx:
		return v + "px"
	case unitPercent:
		return v + "%"
	}
	return "auto"
}
