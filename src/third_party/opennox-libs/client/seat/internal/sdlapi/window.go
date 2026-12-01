package sdlapi

import (
	"errors"
	"unsafe"
)

type GLContext = unsafe.Pointer
type GLattr int32

type Window struct{ native unsafe.Pointer }
type Rect struct{ X, Y, W, H int32 }

func WrapWindow(pointer unsafe.Pointer) *Window {
	if err := loadSDL(); err != nil {
		panic(err)
	}
	return &Window{native: pointer}
}

func Init(flags uint32) error {
	if err := loadSDL(); err != nil {
		return err
	}
	return result(sdl.Init(flags))
}

func Quit() { sdl.Quit() }

func SetHint(key, value string) bool {
	return loadSDL() == nil && sdl.SetHint(key, value) != 0
}

func CreateWindow(name string, x, y, w, h int32, flags uint32) (*Window, error) {
	p := sdl.CreateWindow(name, x, y, w, h, flags)
	if p == nil {
		return nil, lastError()
	}
	return WrapWindow(p), nil
}

func lastError() error {
	if message := sdl.GetError(); message != "" {
		return errors.New(message)
	}
	return nil
}

func result(code int32) error {
	if code != 0 {
		return lastError()
	}
	return nil
}

func boolValue(value bool) int32 {
	if value {
		return 1
	}
	return 0
}

func (w *Window) Destroy() error {
	last := sdl.GetError()
	sdl.ClearError()
	sdl.DestroyWindow(w.native)
	if err := lastError(); err != nil {
		return err
	}
	if last != "" {
		sdl.SetError("%s", last)
	}
	return nil
}

func (w *Window) GetID() (uint32, error) {
	if id := sdl.GetWindowID(w.native); id != 0 {
		return id, nil
	}
	return 0, lastError()
}

func (w *Window) GetFlags() uint32 {
	return sdl.GetWindowFlags(w.native)
}

func (w *Window) GetSize() (x, y int32) {
	sdl.GetWindowSize(w.native, &x, &y)
	return
}

func (w *Window) GetPosition() (x, y int32) {
	sdl.GetWindowPosition(w.native, &x, &y)
	return
}

func (w *Window) GetDisplayIndex() (int, error) {
	index := sdl.GetWindowDisplayIndex(w.native)
	if index < 0 {
		return int(index), lastError()
	}
	return int(index), nil
}

func GetDisplayBounds(index int) (Rect, error) {
	var bounds Rect
	err := result(sdl.GetDisplayBounds(int32(index), &bounds))
	return bounds, err
}

func (w *Window) SetSize(x, y int32)     { sdl.SetWindowSize(w.native, x, y) }
func (w *Window) SetPosition(x, y int32) { sdl.SetWindowPosition(w.native, x, y) }
func (w *Window) SetGrab(grab bool)      { sdl.SetWindowGrab(w.native, boolValue(grab)) }
func (w *Window) SetFullscreen(flags uint32) error {
	return result(sdl.SetWindowFullscreen(w.native, flags))
}
func (w *Window) SetResizable(value bool) { sdl.SetWindowResizable(w.native, boolValue(value)) }
func (w *Window) SetBordered(value bool)  { sdl.SetWindowBordered(w.native, boolValue(value)) }
func SetRelativeMouseMode(value bool) int { return int(sdl.SetRelativeMouseMode(boolValue(value))) }
func ShowCursor(toggle int) int           { return int(sdl.ShowCursor(int32(toggle))) }

func (w *Window) WarpMouse(x, y int32) { sdl.WarpMouseInWindow(w.native, x, y) }

func GLSetAttribute(attr GLattr, value int) error {
	return result(sdl.GL_SetAttribute(attr, int32(value)))
}
func (w *Window) GLCreateContext() (GLContext, error) {
	context := sdl.GL_CreateContext(w.native)
	if context == nil {
		return nil, lastError()
	}
	return context, nil
}

func (w *Window) GLMakeCurrent(context GLContext) error {
	return result(sdl.GL_MakeCurrent(w.native, context))
}
func GLSetSwapInterval(interval int) error { return result(sdl.GL_SetSwapInterval(int32(interval))) }
func GLDeleteContext(context GLContext)    { sdl.GL_DeleteContext(context) }
func (w *Window) GLSwap()                  { sdl.GL_SwapWindow(w.native) }
func (w *Window) GLGetDrawableSize() (x, y int32) {
	sdl.GL_GetDrawableSize(w.native, &x, &y)
	return
}
