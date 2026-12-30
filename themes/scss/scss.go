// Package scss contains the sources of the built-in themes, which stylesheets can import
// as "goreactgui/themes/<name>". It is used by the style compiler only.
package scss

import "embed"

//go:embed */*.scss
var Source embed.FS
