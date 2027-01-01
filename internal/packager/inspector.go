package packager

import (
	"errors"
	"slices"
	"strings"
)

// InspectorTag is the build tag without which an application cannot contain the inspector.
const InspectorTag = "goreactgui_inspector"

// CheckTags returns an error if the tags would put the inspector into an application that is given to others.
func CheckTags(tags string) error {
	if slices.Contains(strings.FieldsFunc(tags, func(r rune) bool { return r == ',' || r == ' ' }), InspectorTag) {
		return errors.New("the inspector is only for development: use \"greg run -inspector\" or \"greg dev -inspector\"")
	}
	return nil
}
