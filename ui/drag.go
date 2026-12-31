package ui

import (
	"github.com/mcisback/go-react-gui/internal/scene"
)

// DragSource describes what the user drags with a box, for BoxProps.Drag. In most cases, the function
// Drag is all you need.
type DragSource = scene.DragSource

// DropTarget describes what a box accepts, for BoxProps.Drop. The functions Drop and DropFiles make the
// usual ones.
type DropTarget = scene.DropTarget

// DropEvent describes what the user drags over a box, or drops on it.
type DropEvent = scene.DropEvent

// DropResult tells a DragSource what became of its data.
type DropResult = scene.DropResult

// Results of dragging.
const (
	DropCanceled = scene.DropCanceled // not dropped, or nothing accepted it
	DropMoved    = scene.DropMoved    // it is somewhere else now; remove it here
	DropCopied   = scene.DropCopied   // the user wanted a copy; keep it here
)

// Drag lets the user drag a box that stands for data. It goes to a box with a Drop for the same type:
//
//	ui.BoxWithProps(ui.BoxProps{Drag: ui.Drag(task)}, ui.Text(task.Title))
//
// For another picture at the pointer, or to find out how it ended, set the fields of the result, or write
// a DragSource.
func Drag(data any) *DragSource { return &DragSource{Data: func() any { return data }} }

// Drop accepts data of type T, which comes from a box with Drag:
//
//	ui.BoxWithProps(ui.BoxProps{Drop: ui.Drop(func(t Task, e *ui.DropEvent) { finish(t) })}, ui.Text("Done"))
//
// In stylesheets, the box matches :drop-over while such data is over it.
func Drop[T any](onDrop func(data T, e *DropEvent)) *DropTarget {
	return &DropTarget{Accept: Accepts[T], OnDrop: func(e *DropEvent) {
		if v, ok := e.Data.(T); ok {
			onDrop(v, e)
		}
	}}
}

// DropFiles accepts files and folders that the user drags from another application, such as the Finder or
// the Explorer.
//
//	ui.BoxWithProps(ui.BoxProps{Drop: ui.DropFiles(func(paths []string, e *ui.DropEvent) { open(paths) })}, …)
//
// Around the whole content of a window, it accepts them everywhere.
func DropFiles(onDrop func(paths []string, e *DropEvent)) *DropTarget {
	return &DropTarget{Accept: AcceptsFiles, OnDrop: func(e *DropEvent) { onDrop(e.Files, e) }}
}

// Accepts is a DropTarget.Accept for data of type T.
func Accepts[T any](e *DropEvent) bool { _, ok := e.Data.(T); return ok && !e.External }

// AcceptsFiles is a DropTarget.Accept for files of other applications.
func AcceptsFiles(e *DropEvent) bool { return e.External }
