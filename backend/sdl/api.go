package sdl

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/mcisback/go-react-gui/backend/sdl/internal/libsdl"
)

// This file is a minimal binding for the functions of SDL 3 that the backend uses.
// The layouts and values were taken from the headers of SDL 3.4.22; SDL guarantees
// that they do not change within version 3.

type (
	windowPtr   uintptr
	rendererPtr uintptr
	texturePtr  uintptr
)

type rect struct{ x, y, w, h int32 }

// vertex is SDL_Vertex.
type vertex struct {
	x, y, r, g, b, a, u, v float32
}

// event is SDL_Event, whose fields depend on its type.
type event [128]byte

func (e *event) u8(at int) uint8    { return e[at] }
func (e *event) u16(at int) uint16  { return *(*uint16)(unsafe.Pointer(&e[at])) }
func (e *event) u32(at int) uint32  { return *(*uint32)(unsafe.Pointer(&e[at])) }
func (e *event) f32(at int) float64 { return float64(*(*float32)(unsafe.Pointer(&e[at]))) }
func (e *event) ptr(at int) *byte   { return *(**byte)(unsafe.Pointer(&e[at])) }

func (e *event) kind() uint32   { return e.u32(0) }
func (e *event) window() uint32 { return e.u32(16) } // of all events used here

const (
	evQuit                = 0x100
	evSystemTheme         = 0x108
	evWindowFirst         = 0x202
	evWindowExposed       = 0x204
	evWindowResized       = 0x206
	evWindowPixelSize     = 0x207
	evWindowMouseLeave    = 0x20d
	evWindowFocusGained   = 0x20e
	evWindowFocusLost     = 0x20f
	evWindowClose         = 0x210
	evWindowDisplay       = 0x213
	evWindowScale         = 0x214
	evKeyDown             = 0x300
	evKeyUp               = 0x301
	evTextEditing         = 0x302
	evTextInput           = 0x303
	evMouseMotion         = 0x400
	evMouseDown           = 0x401
	evMouseUp             = 0x402
	evMouseWheel          = 0x403
	evDropFile            = 0x1000
	evDropComplete        = 0x1003
	evDropPosition        = 0x1004
	evRenderTargetsReset  = 0x2000
	evRenderDeviceReset   = 0x2001
	evRenderDeviceLost    = 0x2002
	evUser                = 0x8000
	windowFullscreen      = 0x1
	windowHidden          = 0x8
	windowMinimized       = 0x40
	windowResizable       = 0x20
	windowHighDensity     = 0x2000
	windowTooltip         = 0x40000
	windowPopupMenu       = 0x80000
	windowTransparent     = 0x40000000
	initVideo             = 0x20
	pixelFormatRGBA32     = 0x16762004
	textureStatic         = 0
	textureTarget         = 2
	blendPremultiplied    = 0x10
	scaleNearest          = 0
	scaleLinear           = 1
	fileOpen              = 0
	fileSave              = 1
	folderOpen            = 2
	messageError          = 0x10
	messageWarning        = 0x20
	messageInfo           = 0x40
	messageButtonDefault  = 1
	messageButtonEscape   = 2
	cursorCount           = 9
	hintNoSignalHandlers  = "SDL_NO_SIGNAL_HANDLERS"
	hintActivateShown     = "SDL_WINDOW_ACTIVATE_WHEN_SHOWN"
	hintForceRaise        = "SDL_FORCE_RAISEWINDOW" // Windows
	hintActivation        = "SDL_MAC_REGISTER_ACTIVATION_HANDLERS"
	hintQuitOnLastClose   = "SDL_QUIT_ON_LAST_WINDOW_CLOSE"
	hintXInput2           = "SDL_VIDEO_X11_XINPUT2"
	hintFocusClickthrough = "SDL_MOUSE_FOCUS_CLICKTHROUGH"
	hintComposition       = "SDL_IME_IMPLEMENTED_UI"
)

// messageBox is SDL_MessageBoxData.
type messageBox struct {
	flags   uint32
	_       uint32
	window  windowPtr
	title   *byte
	message *byte
	count   int32
	_       uint32
	buttons *messageButton
	colors  uintptr
}

// messageButton is SDL_MessageBoxButtonData.
type messageButton struct {
	flags uint32
	id    int32
	text  *byte
}

// fileFilter is SDL_DialogFileFilter.
type fileFilter struct{ name, pattern *byte }

// surface is the beginning of SDL_Surface.
type surface struct {
	flags, format uint32
	w, h, pitch   int32
	_             uint32
	pixels        unsafe.Pointer
}

// displayMode is the beginning of SDL_DisplayMode.
type displayMode struct {
	display, format uint32
	w, h            int32
	density, rate   float32
}

var api struct {
	Init                     func(flags uint32) bool
	Quit                     func()
	GetError                 func() string
	SetHint                  func(name, value string) bool
	SetAppMetadata           func(name, version, identifier *byte) bool
	Free                     func(p uintptr)
	WaitEvent                func(e *event) bool
	PollEvent                func(e *event) bool
	PushEvent                func(e *event) bool
	AddEventWatch            func(callback, data uintptr) bool
	RemoveEventWatch         func(callback, data uintptr)
	CreateWindow             func(title string, w, h int32, flags uint64) windowPtr
	CreatePopupWindow        func(parent windowPtr, x, y, w, h int32, flags uint64) windowPtr
	DestroyWindow            func(w windowPtr)
	GetWindowID              func(w windowPtr) uint32
	ShowWindow               func(w windowPtr) bool
	RaiseWindow              func(w windowPtr) bool
	RestoreWindow            func(w windowPtr) bool
	SetWindowIcon            func(w windowPtr, icon *surface) bool
	GetWindowProperties      func(w windowPtr) uint32
	GetPointerProperty       func(properties uint32, name string, missing uintptr) uintptr
	CreateSurfaceFrom        func(w, h int32, format uint32, pixels unsafe.Pointer, pitch int32) *surface
	AddSurfaceAlternateImage func(s, image *surface) bool
	SetWindowTitle           func(w windowPtr, title string) bool
	SetWindowSize            func(w windowPtr, width, height int32) bool
	GetWindowSize            func(w windowPtr, width, height *int32) bool
	GetWindowSizeInPixels    func(w windowPtr, width, height *int32) bool
	SetWindowMinimumSize     func(w windowPtr, width, height int32) bool
	SetWindowPosition        func(w windowPtr, x, y int32) bool
	GetWindowPosition        func(w windowPtr, x, y *int32) bool
	SetWindowFullscreen      func(w windowPtr, on bool) bool
	GetWindowFlags           func(w windowPtr) uint64
	GetCurrentVideoDriver    func() string
	SetWindowParent          func(w, parent windowPtr) bool
	SetWindowModal           func(w windowPtr, on bool) bool
	GetWindowDisplayScale    func(w windowPtr) float32
	GetKeyboardFocus         func() windowPtr
	GetPrimaryDisplay        func() uint32
	GetDisplayForWindow      func(w windowPtr) uint32
	GetDisplayName           func(d uint32) string
	GetDisplayBounds         func(d uint32, r *rect) bool
	GetDisplayContentScale   func(d uint32) float32
	GetCurrentDisplayMode    func(d uint32) *displayMode
	StartTextInput           func(w windowPtr) bool
	StopTextInput            func(w windowPtr) bool
	SetTextInputArea         func(w windowPtr, r *rect, cursor int32) bool
	GetClipboardText         func() *byte
	SetClipboardText         func(s string) bool
	CreateSystemCursor       func(id int32) uintptr
	SetCursor                func(c uintptr) bool
	ShowMessageBox           func(m *messageBox, button *int32) bool
	ShowOpenFileDialog       func(callback, data uintptr, w windowPtr, f *fileFilter, n int32, path *byte, many bool)
	ShowSaveFileDialog       func(callback, data uintptr, w windowPtr, f *fileFilter, n int32, path *byte)
	ShowOpenFolderDialog     func(callback, data uintptr, w windowPtr, path *byte, many bool)

	CreateRenderer         func(w windowPtr, name *byte) rendererPtr
	DestroyRenderer        func(r rendererPtr)
	GetRendererName        func(r rendererPtr) string
	SetRenderVSync         func(r rendererPtr, interval int32) bool
	SetRenderDrawColor     func(r rendererPtr, red, green, blue, alpha uint8) bool
	SetRenderDrawBlendMode func(r rendererPtr, mode uint32) bool
	RenderClear            func(r rendererPtr) bool
	SetRenderClipRect      func(r rendererPtr, clip *rect) bool
	RenderGeometry         func(r rendererPtr, t texturePtr, v *vertex, vertices int32, i *int32, indices int32) bool
	RenderPresent          func(r rendererPtr) bool
	SetRenderTarget        func(r rendererPtr, t texturePtr) bool
	RenderReadPixels       func(r rendererPtr, area *rect) *surface
	ConvertSurface         func(s *surface, format uint32) *surface
	DestroySurface         func(s *surface)
	CreateTexture          func(r rendererPtr, format uint32, access, w, h int32) texturePtr
	UpdateTexture          func(t texturePtr, area *rect, pixels *byte, pitch int32) bool
	SetTextureBlendMode    func(t texturePtr, mode uint32) bool
	SetTextureScaleMode    func(t texturePtr, mode int32) bool
	DestroyTexture         func(t texturePtr)
	ComposeCustomBlendMode func(srcColor, dstColor, colorOp, srcAlpha, dstAlpha, alphaOp int32) uint32
	GetSystemTheme         func() int32
}

// functions returns a pointer to each function under its name in SDL.
func functions() map[string]any {
	return map[string]any{
		"Init":                     &api.Init,
		"Quit":                     &api.Quit,
		"GetError":                 &api.GetError,
		"SetHint":                  &api.SetHint,
		"SetAppMetadata":           &api.SetAppMetadata,
		"free":                     &api.Free,
		"WaitEvent":                &api.WaitEvent,
		"PollEvent":                &api.PollEvent,
		"PushEvent":                &api.PushEvent,
		"AddEventWatch":            &api.AddEventWatch,
		"RemoveEventWatch":         &api.RemoveEventWatch,
		"CreateWindow":             &api.CreateWindow,
		"CreatePopupWindow":        &api.CreatePopupWindow,
		"DestroyWindow":            &api.DestroyWindow,
		"GetWindowID":              &api.GetWindowID,
		"ShowWindow":               &api.ShowWindow,
		"RaiseWindow":              &api.RaiseWindow,
		"RestoreWindow":            &api.RestoreWindow,
		"SetWindowIcon":            &api.SetWindowIcon,
		"GetWindowProperties":      &api.GetWindowProperties,
		"GetPointerProperty":       &api.GetPointerProperty,
		"CreateSurfaceFrom":        &api.CreateSurfaceFrom,
		"AddSurfaceAlternateImage": &api.AddSurfaceAlternateImage,
		"SetWindowTitle":           &api.SetWindowTitle,
		"SetWindowSize":            &api.SetWindowSize,
		"GetWindowSize":            &api.GetWindowSize,
		"GetWindowSizeInPixels":    &api.GetWindowSizeInPixels,
		"SetWindowMinimumSize":     &api.SetWindowMinimumSize,
		"SetWindowPosition":        &api.SetWindowPosition,
		"GetWindowPosition":        &api.GetWindowPosition,
		"SetWindowFullscreen":      &api.SetWindowFullscreen,
		"GetWindowFlags":           &api.GetWindowFlags,
		"GetCurrentVideoDriver":    &api.GetCurrentVideoDriver,
		"SetWindowParent":          &api.SetWindowParent,
		"SetWindowModal":           &api.SetWindowModal,
		"GetWindowDisplayScale":    &api.GetWindowDisplayScale,
		"GetKeyboardFocus":         &api.GetKeyboardFocus,
		"GetPrimaryDisplay":        &api.GetPrimaryDisplay,
		"GetDisplayForWindow":      &api.GetDisplayForWindow,
		"GetDisplayName":           &api.GetDisplayName,
		"GetDisplayBounds":         &api.GetDisplayBounds,
		"GetDisplayContentScale":   &api.GetDisplayContentScale,
		"GetCurrentDisplayMode":    &api.GetCurrentDisplayMode,
		"StartTextInput":           &api.StartTextInput,
		"StopTextInput":            &api.StopTextInput,
		"SetTextInputArea":         &api.SetTextInputArea,
		"GetClipboardText":         &api.GetClipboardText,
		"SetClipboardText":         &api.SetClipboardText,
		"CreateSystemCursor":       &api.CreateSystemCursor,
		"SetCursor":                &api.SetCursor,
		"ShowMessageBox":           &api.ShowMessageBox,
		"ShowOpenFileDialog":       &api.ShowOpenFileDialog,
		"ShowSaveFileDialog":       &api.ShowSaveFileDialog,
		"ShowOpenFolderDialog":     &api.ShowOpenFolderDialog,
		"CreateRenderer":           &api.CreateRenderer,
		"DestroyRenderer":          &api.DestroyRenderer,
		"GetRendererName":          &api.GetRendererName,
		"SetRenderVSync":           &api.SetRenderVSync,
		"SetRenderDrawColor":       &api.SetRenderDrawColor,
		"SetRenderDrawBlendMode":   &api.SetRenderDrawBlendMode,
		"RenderClear":              &api.RenderClear,
		"SetRenderClipRect":        &api.SetRenderClipRect,
		"RenderGeometry":           &api.RenderGeometry,
		"RenderPresent":            &api.RenderPresent,
		"SetRenderTarget":          &api.SetRenderTarget,
		"RenderReadPixels":         &api.RenderReadPixels,
		"ConvertSurface":           &api.ConvertSurface,
		"DestroySurface":           &api.DestroySurface,
		"CreateTexture":            &api.CreateTexture,
		"UpdateTexture":            &api.UpdateTexture,
		"SetTextureBlendMode":      &api.SetTextureBlendMode,
		"SetTextureScaleMode":      &api.SetTextureScaleMode,
		"ComposeCustomBlendMode":   &api.ComposeCustomBlendMode,
		"GetSystemTheme":           &api.GetSystemTheme,
		"DestroyTexture":           &api.DestroyTexture,
	}
}

// load makes the functions available. It does the work only once.
var load = sync.OnceValue(func() (err error) {
	lib, err := libsdl.Load()
	if err != nil {
		return err
	}
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("the SDL library lacks functions; version 3.2 or later is needed: %v", v)
		}
	}()
	for name, fn := range functions() {
		purego.RegisterLibFunc(fn, lib, "SDL_"+name)
	}
	return nil
})

func sdlError(what string) error {
	reason := api.GetError()
	if reason == "" {
		reason = "refused by the system"
	}
	return fmt.Errorf("sdl: %s: %s", what, reason)
}

// cString returns a pointer to a copy that ends with a zero byte, or nil if s is
// empty.
func cString(s string) *byte {
	if s == "" {
		return nil
	}
	b := append([]byte(s), 0)
	return &b[0]
}

func goString(p *byte) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}
