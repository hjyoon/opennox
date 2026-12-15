package sdl

import (
	"fmt"
	"image"
	"log/slog"
	"os"

	sdl "github.com/opennox/libs/client/seat/internal/sdlapi"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/client/seat/opengl"
	"github.com/opennox/libs/env"
	noxlog "github.com/opennox/libs/log"
)

var (
	debugGpad = os.Getenv("NOX_DEBUG_GPAD") == "true"
)

var _ seat.Seat = &Window{}

// New creates a new SDL window which implements a Seat interface.
func New(log *slog.Logger, title string, sz image.Point) (*Window, error) {
	log = noxlog.WithSystem(log, "sdl")
	// That hint won't work if it is called after sdl.Init
	sdl.SetHint(sdl.HINT_WINDOWS_DPI_AWARENESS, "permonitorv2")
	// TODO: if we ever decide to use multiple windows, this will need to be moved elsewhere; same for sdl.Quit
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_TIMER); err != nil {
		return nil, fmt.Errorf("SDL Initialization failed: %w", err)
	}
	sdl.SetHint(sdl.HINT_RENDER_SCALE_QUALITY, "1")
	if err := configureGLAttributes(sdl.GLSetAttribute); err != nil {
		return nil, err
	}

	win, err := sdl.CreateWindow(title, sdl.WINDOWPOS_UNDEFINED, sdl.WINDOWPOS_UNDEFINED, int32(sz.X), int32(sz.Y),
		sdl.WINDOW_RESIZABLE|sdl.WINDOW_OPENGL|sdl.WINDOW_ALLOW_HIGHDPI)
	if err != nil {
		sdl.Quit()
		return nil, fmt.Errorf("SDL Window creation failed: %w", err)
	}
	h := &Window{
		log: log,
		win: win, restoreWindowSize: sz,
	}
	h.SetScreenMode(seat.Windowed)
	if err := h.initGL(); err != nil {
		_ = win.Destroy()
		sdl.Quit()
		return nil, err
	}
	return h, nil
}

type Window struct {
	log                   *slog.Logger
	win                   *sdl.Window
	gl                    opengl.Window
	glContext             glContextOwner
	restoreWindowPosition image.Point
	restoreWindowSize     image.Point
	lastDrawableSize      image.Point
	textInp               bool
	requestedMode         seat.ScreenMode // Set by OpenNox. SDL reports fullscreen and maximized flags independently.
	rel                   bool
	mpos                  image.Point
	onResize              []func(sz image.Point)
	onInput               []func(ev seat.InputEvent)

	pendingLogicalSize image.Point
	pendingResizable   *bool
	mouseTiming        bool
	nativeMouseTrace   *nativeMouseTrace
}

func (win *Window) Close() error {
	if win.win == nil {
		return nil
	}
	if win.nativeMouseTrace != nil {
		win.nativeMouseTrace.remove()
		win.nativeMouseTrace = nil
	}
	win.gl.Close()
	win.glContext.release(sdl.GLDeleteContext)
	err := win.win.Destroy()
	win.win = nil
	win.onResize = nil
	win.onInput = nil
	sdl.Quit()
	return err
}

func (win *Window) NewSurface(sz image.Point, filter bool) seat.Surface {
	return win.gl.NewSurface(sz, filter)
}

func (win *Window) Clear() {
	win.gl.Clear()
}

func (win *Window) ScreenSize() image.Point {
	w, h := win.win.GLGetDrawableSize()
	return image.Point{
		X: int(w), Y: int(h),
	}
}

// LogicalSize returns the coordinates used by SDL's window and mouse events.
func (win *Window) LogicalSize() image.Point {
	if win.win == nil {
		return image.Point{}
	}
	w, h := win.win.GetSize()
	return image.Pt(int(w), int(h))
}

func (win *Window) screenPos() image.Point {
	x, y := win.win.GetPosition()
	return image.Point{
		X: int(x), Y: int(y),
	}
}

func (win *Window) displayRect() sdl.Rect {
	disp, err := win.win.GetDisplayIndex()
	if err != nil {
		win.log.Warn("can't get display index", "err", err)
		return sdl.Rect{}
	}
	rect, err := sdl.GetDisplayBounds(disp)
	if err != nil {
		win.log.Warn("can't get display bounds", "err", err)
		return sdl.Rect{}
	}
	return rect
}

func (win *Window) ScreenMaxSize() image.Point {
	rect := win.displayRect()
	return image.Point{
		X: int(rect.W), Y: int(rect.H),
	}
}

func (win *Window) setLogicalSize(sz image.Point) {
	win.log.Info("window", "size", sz)
	win.win.SetSize(int32(sz.X), int32(sz.Y))
}

func (win *Window) center() {
	win.win.SetPosition(sdl.WINDOWPOS_CENTERED, sdl.WINDOWPOS_CENTERED)
}

func (win *Window) ResizeScreen(sz image.Point) {
	if sz == (image.Point{}) {
		win.pendingLogicalSize = image.Point{}
		return
	}
	if win.requestedMode != seat.Windowed {
		return
	}
	win.pendingLogicalSize = sz
	win.applyWindowedChanges()
}

func (win *Window) SetWindowResizable(resizable bool) {
	if win.requestedMode != seat.Windowed {
		return
	}
	win.pendingResizable = &resizable
	win.applyWindowedChanges()
}

func (win *Window) applyWindowedChanges() {
	if win.win == nil || win.requestedMode != seat.Windowed ||
		(win.pendingLogicalSize == (image.Point{}) && win.pendingResizable == nil) {
		return
	}
	// SDL can report an externally managed fullscreen or maximized window.
	if win.win.GetFlags()&(sdl.WINDOW_FULLSCREEN|sdl.WINDOW_MAXIMIZED) != 0 {
		return
	}
	if resizable := win.pendingResizable; resizable != nil {
		win.pendingResizable = nil
		win.win.SetResizable(*resizable)
	}
	if sz := win.pendingLogicalSize; sz != (image.Point{}) {
		win.pendingLogicalSize = image.Point{}
		if sz != win.LogicalSize() {
			win.setLogicalSize(sz)
		}
		win.restoreWindowSize = sz
	}
}

func (win *Window) setRelative(rel bool) {
	if win.rel == rel {
		return
	}
	win.rel = rel
	win.win.SetGrab(rel)
	sdl.SetRelativeMouseMode(rel)
}

func (win *Window) SetScreenMode(mode seat.ScreenMode) {
	if win.requestedMode == mode {
		return
	}
	if win.requestedMode == seat.Windowed {
		// preserve size and pos, so we can restore them later
		win.restoreWindowSize = win.LogicalSize()
		win.restoreWindowPosition = win.screenPos()
	}
	switch mode {
	case seat.Windowed:
		win.win.SetFullscreen(0)
		win.win.SetResizable(true)
		win.win.SetBordered(true)
		win.setLogicalSize(win.restoreWindowSize)
		if win.restoreWindowPosition != (image.Point{}) {
			win.win.SetPosition(int32(win.restoreWindowPosition.X), int32(win.restoreWindowPosition.Y))
		} else {
			win.center()
		}
		if env.IsDevMode() || env.IsE2E() {
			sdl.ShowCursor(sdl.ENABLE)
		} else {
			sdl.ShowCursor(sdl.DISABLE)
		}
		win.setRelative(false)
	case seat.Fullscreen:
		win.win.SetResizable(false)
		win.win.SetBordered(false)
		win.setLogicalSize(win.ScreenMaxSize())
		win.win.SetFullscreen(uint32(sdl.WINDOW_FULLSCREEN_DESKTOP))
		sdl.ShowCursor(sdl.DISABLE)
		win.setRelative(true)
	case seat.Borderless:
		win.win.SetFullscreen(0)
		win.win.SetResizable(false)
		win.win.SetBordered(true)
		win.setLogicalSize(win.ScreenMaxSize())
		win.center()
		sdl.ShowCursor(sdl.DISABLE)
		win.setRelative(false)
	}
	win.requestedMode = mode
}

// SetGamma sets screen gamma parameter.
func (win *Window) SetGamma(v float32) {
	win.gl.SetGamma(v)
}

func (win *Window) OnScreenResize(fnc func(sz image.Point)) {
	if len(win.onResize) == 0 && win.win != nil {
		win.lastDrawableSize = win.ScreenSize()
	}
	win.onResize = append(win.onResize, fnc)
}

func (win *Window) notifyScreenResize() {
	if win.win == nil {
		return
	}
	// Event data is in logical window units; consumers render in drawable
	// pixels, which can differ on a Retina display. Sample the current size.
	sz := win.ScreenSize()
	if sz.X <= 0 || sz.Y <= 0 || sz == win.lastDrawableSize {
		return
	}
	win.lastDrawableSize = sz
	callbacks := append([]func(image.Point){}, win.onResize...)
	for _, fnc := range callbacks {
		fnc(sz)
	}
}

func (win *Window) initGL() error {
	return win.glContext.initialize(
		win.win.GLCreateContext,
		win.win.GLMakeCurrent,
		func() error {
			sdl.GLSetSwapInterval(0)
			return win.gl.Init(win.log)
		},
		sdl.GLDeleteContext,
	)
}

func (win *Window) Present() {
	win.win.GLSwap()
}
