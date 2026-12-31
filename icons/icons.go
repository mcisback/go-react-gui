// Package icons contains a set of simple icons, drawn for this framework from lines on a
// grid of 24 by 24 units. They take the color of the text and are sharp at every size:
//
//	ui.Icon(ui.IconProps{Icon: icons.Search, Size: 20})
//
// An application contains only the icons that it mentions. To add your own, describe them
// with paths in the notation of SVG:
//
//	var Diamond = &icons.Icon{D: "M12 3l9 9-9 9-9-9z"}
package icons

import (
	"sync"

	"github.com/mcisback/go-react-gui/internal/scene"
)

// Icon is a picture made of lines.
type Icon struct {
	// D is a path in the notation of SVG, in a square of 24 units.
	D string
	// Width is that of the lines; 0 means 2.
	Width float64
	// Filled fills the parts of the path instead of drawing their outlines.
	Filled bool

	once sync.Once
	path *scene.Path
	err  error
}

// Path returns the parsed path, or an error if D is malformed.
func (i *Icon) Path() (*scene.Path, error) {
	i.once.Do(func() { i.path, i.err = scene.ParsePath(i.D) })
	return i.path, i.err
}

// The icons, in alphabetical order.
var (
	AlertCircle    = &Icon{D: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18zM12 8v5M12 16.5v.1"}
	AlertTriangle  = &Icon{D: "M12 4L2.5 20h19zM12 10v4M12 17v.1"}
	Archive        = &Icon{D: "M3 4h18v5H3zM5 9v11h14V9M10 13h4"}
	ArrowDown      = &Icon{D: "M12 5v14M6 13l6 6 6-6"}
	ArrowLeft      = &Icon{D: "M19 12H5M11 6l-6 6 6 6"}
	ArrowRight     = &Icon{D: "M5 12h14M13 6l6 6-6 6"}
	ArrowUp        = &Icon{D: "M12 19V5M6 11l6-6 6 6"}
	Bell           = &Icon{D: "M6 16V10a6 6 0 0 1 12 0v6l2 2H4zM10 21h4"}
	Bold           = &Icon{D: "M7 4h6a4 4 0 0 1 0 8H7zM7 12h7a4 4 0 0 1 0 8H7z", Width: 2.5}
	Bookmark       = &Icon{D: "M6 3h12v18l-6-5-6 5z"}
	Calendar       = &Icon{D: "M4 5h16v16H4zM4 10h16M8 3v4M16 3v4"}
	Chart          = &Icon{D: "M4 4v16h16M8 16v-4M12 16V8M16 16v-6"}
	Check          = &Icon{D: "M5 12.5l4.5 4.5L19 7.5"}
	CheckCircle    = &Icon{D: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18zM8 12.5l3 3 5-6"}
	ChevronDown    = &Icon{D: "M6 9l6 6 6-6"}
	ChevronLeft    = &Icon{D: "M15 6l-6 6 6 6"}
	ChevronRight   = &Icon{D: "M9 6l6 6-6 6"}
	ChevronUp      = &Icon{D: "M6 15l6-6 6 6"}
	ChevronsUpDown = &Icon{D: "M8 9l4-4 4 4M8 15l4 4 4-4"}
	Clipboard      = &Icon{D: "M9 4H6v17h12V4h-3M9 2.5h6v4H9z"}
	Clock          = &Icon{D: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18zM12 7v5l3 2"}
	Code           = &Icon{D: "M8 7l-5 5 5 5M16 7l5 5-5 5"}
	Columns        = &Icon{D: "M4 4h16v16H4zM12 4v16"}
	Copy           = &Icon{D: "M9 9h11v11H9zM5 15H4V4h11v1"}
	Database       = &Icon{D: "M4 6c0-4 16-4 16 0s-16 4-16 0v12c0 4 16 4 16 0V6M4 12c0 4 16 4 16 0"}
	Download       = &Icon{D: "M12 4v11M7 11l5 5 5-5M4 20h16"}
	Edit           = &Icon{D: "M4 20l1-4L16 5l3 3L8 19zM14 7l3 3"}
	ExternalLink   = &Icon{D: "M14 4h6v6M20 4l-9 9M18 14v6H4V6h6"}
	Eye            = &Icon{D: "M2 12c4-8 16-8 20 0c-4 8-16 8-20 0zM12 9a3 3 0 1 0 0 6a3 3 0 1 0 0-6z"}
	EyeOff         = &Icon{D: "M2 12c4-8 16-8 20 0c-4 8-16 8-20 0zM4 4l16 16"}
	File           = &Icon{D: "M6 3h8l5 5v13H6zM14 3v5h5"}
	FileText       = &Icon{D: "M6 3h8l5 5v13H6zM14 3v5h5M9 13h7M9 17h5"}
	Filter         = &Icon{D: "M3 5h18l-7 8v7l-4-2v-5z"}
	Folder         = &Icon{D: "M3 5h7l2 3h9v12H3z"}
	FolderOpen     = &Icon{D: "M3 19V5h6l2 3h8v3M3 19l3-8h16l-3 8z"}
	Globe          = &Icon{D: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18zM3 12h18M12 3c-5 5-5 13 0 18M12 3c5 5 5 13 0 18"}
	Grid           = &Icon{D: "M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z"}
	Grip           = &Icon{D: "M9 6v.1M9 12v.1M9 18v.1M15 6v.1M15 12v.1M15 18v.1"}
	Heart          = &Icon{D: "M12 20l-8-8a5 5 0 0 1 8-6a5 5 0 0 1 8 6z"}
	Help           = &Icon{D: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18zM9.5 9.5a2.5 2.5 0 1 1 3.5 2.3c-.7.4-1 .8-1 1.7M12 16.5v.1"}
	Home           = &Icon{D: "M3 11l9-8 9 8M5 9.5V20h5v-6h4v6h5V9.5"}
	Image          = &Icon{D: "M4 4h16v16H4zM4 17l5-5 4 4 3-3 4 4M15 8.5v.1"}
	Inbox          = &Icon{D: "M3 13l3-8h12l3 8v6H3zM3 13h5l2 3h4l2-3h5"}
	Info           = &Icon{D: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18zM12 11v5.5M12 7.5v.1"}
	Italic         = &Icon{D: "M10 4h8M6 20h8M14 4l-4 16"}
	Layers         = &Icon{D: "M12 3l9 5-9 5-9-5zM3 13l9 5 9-5"}
	Link           = &Icon{D: "M10 14a4 4 0 0 0 6 0l3-3a4 4 0 0 0-6-6l-1 1M14 10a4 4 0 0 0-6 0l-3 3a4 4 0 0 0 6 6l1-1"}
	List           = &Icon{D: "M9 6h11M9 12h11M9 18h11M4 6v.1M4 12v.1M4 18v.1"}
	Lock           = &Icon{D: "M5 11h14v10H5zM8 11V7a4 4 0 0 1 8 0v4"}
	LogOut         = &Icon{D: "M10 4H4v16h6M9 12h11M16 8l4 4-4 4"}
	Mail           = &Icon{D: "M3 5h18v14H3zM3 6l9 7 9-7"}
	Maximize       = &Icon{D: "M4 9V4h5M15 4h5v5M20 15v5h-5M9 20H4v-5"}
	Menu           = &Icon{D: "M4 6h16M4 12h16M4 18h16"}
	Message        = &Icon{D: "M4 4h16v12H11l-5 4v-4H4z"}
	Minus          = &Icon{D: "M5 12h14"}
	Moon           = &Icon{D: "M20 14a8.5 8.5 0 0 1-10-10a8.5 8.5 0 1 0 10 10z"}
	More           = &Icon{D: "M6 12v.1M12 12v.1M18 12v.1", Width: 2.5}
	Move           = &Icon{D: "M12 3v18M3 12h18M9 6l3-3 3 3M9 18l3 3 3-3M6 9l-3 3 3 3M18 9l3 3-3 3", Width: 1.75}
	Paperclip      = &Icon{D: "M20 11l-8 8a5 5 0 0 1-7-7l8-8a3.5 3.5 0 0 1 5 5l-8 8a2 2 0 0 1-3-3l7-7"}
	Pause          = &Icon{D: "M8 5v14M16 5v14", Width: 3}
	Phone          = &Icon{D: "M5 3h4l2 5-3 2a12 12 0 0 0 6 6l2-3 5 2v4c0 1-1 2-2 2A17 17 0 0 1 3 5c0-1 1-2 2-2z"}
	Play           = &Icon{D: "M7 4l13 8-13 8z"}
	Plus           = &Icon{D: "M12 5v14M5 12h14"}
	Power          = &Icon{D: "M12 3v9M7 6a8 8 0 1 0 10 0"}
	Printer        = &Icon{D: "M7 9V3h10v6M7 17H4V9h16v8h-3M7 14h10v7H7z"}
	Redo           = &Icon{D: "M20 9H9a5 5 0 0 0 0 10h4M16 5l4 4-4 4"}
	Refresh        = &Icon{D: "M20 11a8 8 0 0 0-14-4L4 9M4 4v5h5M4 13a8 8 0 0 0 14 4l2-2M20 20v-5h-5"}
	Save           = &Icon{D: "M4 4h13l3 3v13H4zM8 4v5h7V4M7 20v-7h10v7"}
	Search         = &Icon{D: "M11 4a7 7 0 1 0 0 14a7 7 0 1 0 0-14zM16 16l5 5"}
	Send           = &Icon{D: "M21 3L10 14M21 3l-7 18-4-7-7-4z"}
	Settings       = &Icon{D: "M4 7h9M17 7h3M15 5a2 2 0 1 0 0 4a2 2 0 1 0 0-4zM4 17h3M11 17h9M9 15a2 2 0 1 0 0 4a2 2 0 1 0 0-4z"}
	Share          = &Icon{D: "M12 3v12M8 7l4-4 4 4M6 11H4v10h16V11h-2"}
	Shield         = &Icon{D: "M12 3l8 3v6c0 5-4 8-8 9c-4-1-8-4-8-9V6z"}
	Sidebar        = &Icon{D: "M4 4h16v16H4zM9 4v16"}
	SortAscending  = &Icon{D: "M7 19V5M3.5 8.5L7 5l3.5 3.5M14 7h3M14 12h5M14 17h7"}
	SortDescending = &Icon{D: "M7 5v14M3.5 15.5L7 19l3.5-3.5M14 7h7M14 12h5M14 17h3"}
	Star           = &Icon{D: "M12 3l2.8 5.8 6.2.9-4.5 4.4 1.1 6.4L12 17.500l-5.600 3L7.500 14.100 3 9.700l6.200-.9z"}
	Stop           = &Icon{D: "M6 6h12v12H6z"}
	Sun            = &Icon{D: "M12 8a4 4 0 1 0 0 8a4 4 0 1 0 0-8zM12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.400 1.400M17.600 17.600L19 19M5 19l1.400-1.400M17.600 6.400L19 5"}
	Table          = &Icon{D: "M4 4h16v16H4zM4 10h16M4 15h16M10 4v16"}
	Tag            = &Icon{D: "M3 12V4h8l10 10-8 8zM7.500 8v.1"}
	Terminal       = &Icon{D: "M5 7l5 5-5 5M12 18h7"}
	Trash          = &Icon{D: "M4 7h16M9 7V4h6v3M6 7l1 14h10l1-14M10 11v6M14 11v6"}
	Underline      = &Icon{D: "M7 4v7a5 5 0 0 0 10 0V4M5 21h14"}
	Undo           = &Icon{D: "M4 9h11a5 5 0 0 1 0 10h-4M8 5L4 9l4 4"}
	Upload         = &Icon{D: "M12 16V4M7 9l5-5 5 5M4 20h16"}
	User           = &Icon{D: "M12 4a4 4 0 1 0 0 8a4 4 0 1 0 0-8zM4 21c0-8 16-8 16 0"}
	Users          = &Icon{D: "M9 5a3.500 3.500 0 1 0 0 7a3.500 3.500 0 1 0 0-7zM2 20c0-7 14-7 14 0M15.500 5.200a3.500 3.500 0 0 1 0 6.600M18 14.500c2.500.7 4 2.500 4 5.500"}
	X              = &Icon{D: "M6 6l12 12M18 6L6 18"}
	XCircle        = &Icon{D: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18zM9 9l6 6M15 9l-6 6"}
	Zap            = &Icon{D: "M13 3L4 14h7l-1 7 9-11h-7z"}
	ZoomIn         = &Icon{D: "M11 4a7 7 0 1 0 0 14a7 7 0 1 0 0-14zM16 16l5 5M11 8v6M8 11h6"}
	ZoomOut        = &Icon{D: "M11 4a7 7 0 1 0 0 14a7 7 0 1 0 0-14zM16 16l5 5M8 11h6"}
)
