package render

import (
	"errors"
	"image"
	"sync/atomic"
	"time"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/noximage"
)

var (
	Log = log.New("render")
)

const (
	legacyWindowModeUnset      = -4
	legacyWindowModeWindowed   = -3
	legacyWindowModeBorderless = -2
	legacyWindowModeFullscreen = -1
)

func New(sc seat.Screen) (*Renderer, error) {
	sz := sc.ScreenSize()
	r := &Renderer{
		sc:                sc,
		windowMode:        legacyWindowModeUnset,
		filtering:         true,
		windowedResizable: true,
	}
	if err := r.Init(sz); err != nil {
		return nil, err
	}
	sc.OnScreenResize(func(sz image.Point) {
		r.present(nil, nil, nil)
	})
	return r, nil
}

type Renderer struct {
	ticks       uint32 // atomic
	closed      bool
	sc          seat.Screen
	backbuf     seat.Surface
	backbufFilt bool
	view        image.Rectangle
	windowMode  int  // The signed value persisted by the legacy configuration.
	borderless  bool // only used for toggle
	filtering   bool
	stretch     bool
	rotate      bool
	rotated     bool
	onResize    []func(view image.Rectangle)
	buf         *noximage.Image16

	windowedTargetSize image.Point // Requested window size in logical units.
	windowedResizable  bool
}

// Ticks returns the number of present ticks since the last Reset or Init.
func (r *Renderer) Ticks() uint {
	return uint(atomic.LoadUint32(&r.ticks))
}

// Init the renderer.
func (r *Renderer) Init(sz image.Point) error {
	if r.closed {
		return errors.New("renderer is closed")
	}
	if r.backbuf != nil {
		return nil
	}
	Log.Printf("creating surface: %dx%d", sz.X, sz.Y)
	r.backbuf = r.sc.NewSurface(sz, r.filtering)
	r.backbufFilt = r.filtering
	return nil
}

// Close retires the surface and frame storage. Like rendering operations, it
// must run on the owning graphics thread. The seat may retain the resize
// callback; present ignores it after retirement.
func (r *Renderer) Close() {
	if r.closed {
		return
	}
	r.closed = true
	if r.backbuf != nil {
		r.backbuf.Destroy()
		r.backbuf = nil
	}
	r.buf = nil
	r.onResize = nil
	r.sc = nil
}

// Reset the renderer.
func (r *Renderer) Reset(sz image.Point) error {
	return nil
}

// OnViewResize registers a function that will be called when the render or the underlying window resizes.
func (r *Renderer) OnViewResize(fnc func(view image.Rectangle)) {
	if r.closed {
		return
	}
	r.onResize = append(r.onResize, fnc)
	fnc(r.view)
}

// CopyBuffer copies given 16 bit image into the buffer and presents it.
func (r *Renderer) CopyBuffer(img *noximage.Image16) {
	r.present(img, nil, nil)
}

// TryCopyBuffer reports whether the live renderer accepted this presentation.
// Closed renderers have retired their surface and cannot accept a frame.
func (r *Renderer) TryCopyBuffer(img *noximage.Image16) bool {
	return r.present(img, nil, nil)
}

// PresentationTiming measures time spent in the rendering calls on the CPU.
type PresentationTiming struct {
	Upload, Draw, Swap time.Duration
	Finished           time.Time
}

func (r *Renderer) TryCopyBufferTimed(img *noximage.Image16, timing *PresentationTiming) bool {
	return r.present(img, timing, nil)
}

// TryCopyBufferScheduled prepares the frame on the graphics thread and calls
// beforePresent immediately before submitting it to the seat.
func (r *Renderer) TryCopyBufferScheduled(img *noximage.Image16, timing *PresentationTiming, beforePresent func()) bool {
	return r.present(img, timing, beforePresent)
}

func (r *Renderer) present(img *noximage.Image16, timing *PresentationTiming, beforePresent func()) bool {
	var mark time.Time
	if timing != nil {
		*timing = PresentationTiming{}
	}
	if r.closed {
		return false
	}
	sz := img.Size()
	if img == nil {
		// Window resize events redraw the existing surface; a nil image has
		// no dimensions and would otherwise produce a zero-height viewport.
		sz = r.backbuf.Size()
	}
	view := r.UpdateViewport(sz)
	if img != nil {
		if img.Stride != sz.X {
			// Subimages share their parent's stride. Copy visible rows, not
			// parent padding or pixels outside the source rectangle.
			if r.buf == nil || r.buf.Rect != img.Rect {
				r.buf = noximage.NewImage16(img.Rect)
			}
			for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
				copy(r.buf.Row(y), img.Row(y))
			}
			img = r.buf
		}
		if bsz := r.backbuf.Size(); sz != bsz || r.filtering != r.backbufFilt {
			Log.Printf("recreating surface: %dx%d -> %dx%d", bsz.X, bsz.Y, sz.X, sz.Y)
			if r.backbuf != nil {
				r.backbuf.Destroy()
				r.backbuf = nil
			}
			r.backbuf = r.sc.NewSurface(sz, r.filtering)
			r.backbufFilt = r.filtering
		}
		if timing != nil {
			mark = time.Now()
		}
		r.backbuf.Update(img)
		if timing != nil {
			timing.Upload = time.Since(mark)
		}
	}
	if timing != nil {
		mark = time.Now()
	}
	r.sc.Clear()
	r.backbuf.Draw(view)
	if timing != nil {
		now := time.Now()
		timing.Draw = now.Sub(mark)
		mark = now
	}
	if beforePresent != nil {
		beforePresent()
		if timing != nil {
			mark = time.Now()
		}
	}
	r.sc.Present()
	if timing != nil {
		timing.Finished = time.Now()
		timing.Swap = timing.Finished.Sub(mark)
	}
	atomic.AddUint32(&r.ticks, 1)
	return true
}

func (r *Renderer) SetStretched(stretch bool) {
	r.stretch = stretch
}

func (r *Renderer) GetStretched() bool {
	return r.stretch
}

func (r *Renderer) SetFiltering(enable bool) {
	r.filtering = enable
}

func (r *Renderer) GetFiltering() bool {
	return r.filtering
}

// UpdateViewport fits the canvas in the current drawable and publishes its input mapping.
func (r *Renderer) UpdateViewport(canvas image.Point) image.Rectangle {
	view := r.setViewport(float32(canvas.X) / float32(canvas.Y))
	if r.view != view {
		r.view = view
		for _, fnc := range r.onResize {
			fnc(view)
		}
	}
	return view
}

func (r *Renderer) setViewport(ratio float32) image.Rectangle {
	wsz := r.sc.ScreenSize()
	if r.stretch {
		return image.Rect(0, 0, wsz.X, wsz.Y)
	}
	var (
		offx     = 0
		offy     = 0
		vpw, vph int
		vpx, vpy int
	)

	vpw, vph = wsz.X, wsz.Y

	// Round scaled dimensions to binary32 before subtraction. Otherwise ARM64
	// can fuse multiply/subtract and shift a 4:3 viewport one pixel from AMD64.
	if r.rotate && float32(vph)-float32(ratio*float32(vpw)) > float32(vpw)-float32(ratio*float32(vph)) {
		r.rotated = true
	} else {
		r.rotated = false
	}
	if r.rotated {
		ratio = 1.0 / ratio
	}

	scaledWidth := float32(float32(vph) * ratio)
	if scaledWidth <= float32(vpw) {
		offx = int(float32(vpw)-scaledWidth) / 2
		vpw = int(scaledWidth)
	} else {
		scaledHeight := float32(float32(vpw) / ratio)
		offy = int(float32(vph)-scaledHeight) / 2
		vph = int(scaledHeight)
	}
	vpx = offx
	vpy = offy
	return image.Rect(vpx, vpy, vpx+vpw, vpy+vph)
}

func screenModeForLegacyWindowMode(mode int) seat.ScreenMode {
	switch mode {
	case legacyWindowModeFullscreen, 1:
		return seat.Fullscreen
	case legacyWindowModeBorderless, 2:
		return seat.Borderless
	default:
		return seat.Windowed
	}
}

// IsFullScreen reports the renderer's requested fullscreen or borderless mode.
func (r *Renderer) IsFullScreen() bool {
	return screenModeForLegacyWindowMode(r.windowMode) != seat.Windowed
}

// WindowMode returns the current window/fullscreen mode for the renderer's screen.
func (r *Renderer) WindowMode() int {
	return r.windowMode
}

// SetWindowedSize configures the size and resize policy used in windowed mode.
// A zero size leaves the size under the window manager's control.
func (r *Renderer) SetWindowedSize(sz image.Point, resizable bool) {
	if r.closed {
		return
	}
	r.windowedTargetSize = sz
	r.windowedResizable = resizable
	if sz == (image.Point{}) {
		r.sc.ResizeScreen(sz)
	}
	r.applyWindowedPolicy(true)
}

func (r *Renderer) applyWindowedPolicy(resize bool) {
	if r.IsFullScreen() {
		return
	}
	if sc, ok := r.sc.(seat.WindowResizeControl); ok {
		sc.SetWindowResizable(r.windowedResizable)
	}
	if resize && r.windowedTargetSize != (image.Point{}) {
		r.sc.ResizeScreen(r.windowedTargetSize)
	}
}

// SetWindowMode updates the window/fullscreen mode for the renderer's screen.
func (r *Renderer) SetWindowMode(mode int) {
	wasFullscreen := r.IsFullScreen()
	r.sc.SetScreenMode(screenModeForLegacyWindowMode(mode))
	r.windowMode = mode
	r.applyWindowedPolicy(wasFullscreen)
}

// RestoreInitialWindowMode applies the persisted preference before an explicit window mode has been selected.
func (r *Renderer) RestoreInitialWindowMode(mode int) {
	if r.windowMode <= legacyWindowModeUnset {
		r.SetWindowMode(mode)
	}
}

// ToggleWindowMode switches window/fullscreen mode for the renderer's screen.
func (r *Renderer) ToggleWindowMode() {
	switch screenModeForLegacyWindowMode(r.windowMode) {
	case seat.Fullscreen:
		// Normal fullscreen -> Windowed
		r.borderless = false
		r.SetWindowMode(legacyWindowModeWindowed)
	case seat.Borderless:
		// Borderless fullscreen -> Windowed
		r.borderless = true
		r.SetWindowMode(legacyWindowModeWindowed)
	default:
		// Windowed -> last fullscreen
		if r.borderless {
			r.SetWindowMode(legacyWindowModeBorderless)
		} else {
			r.SetWindowMode(legacyWindowModeFullscreen)
		}
	}
}
