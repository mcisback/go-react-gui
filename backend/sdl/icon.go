package sdl

import (
	"image"
	"runtime"
	"unsafe"
)

// icon is the icon of the application, which is made while the first window opens.
type icon struct {
	images chan []*image.NRGBA // nil without icon
	ready  []*image.NRGBA
	native nativeIcon
}

// start begins to scale the icon. SDL must be initialized.
func (i *icon) start(scaled func(sizes ...int) []*image.NRGBA) {
	if scaled == nil {
		return
	}
	sizes := iconSizes(float64(api.GetDisplayContentScale(api.GetPrimaryDisplay())))
	i.images = make(chan []*image.NRGBA, 1)
	go func() { i.images <- scaled(sizes...) }()
}

// set gives a window the icon. On macOS, only the application has one.
func (i *icon) set(w *window) {
	if i.images == nil || w.options.Popup || runtime.GOOS == "darwin" && w.parent != nil {
		return
	}
	if i.ready == nil {
		i.ready = <-i.images
	}
	i.native.set(w.ptr, i.ready)
}

// setIcon lets SDL set the icon. The first image has the usual size, and others follow for
// displays with higher resolutions.
func setIcon(w windowPtr, images []*image.NRGBA) {
	var first *surface
	for _, img := range images {
		// SDL copies the pixels only when it needs them.
		var pin runtime.Pinner
		defer pin.Unpin()
		pin.Pin(&img.Pix[0])
		size := int32(img.Rect.Dx())
		s := api.CreateSurfaceFrom(size, size, pixelFormatRGBA32, unsafe.Pointer(&img.Pix[0]), int32(img.Stride))
		if s == nil {
			continue
		}
		defer api.DestroySurface(s)
		if first == nil {
			first = s
		} else {
			api.AddSurfaceAlternateImage(first, s)
		}
	}
	if first != nil {
		// This fails on Wayland if the desktop only shows the icons of installed applications.
		api.SetWindowIcon(w, first)
	}
}
