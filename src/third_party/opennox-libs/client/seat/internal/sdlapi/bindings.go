package sdlapi

import (
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

func init() {
	// Window setup and event pumping must stay on the process main thread.
	runtime.LockOSThread()
}

// Only SDL2 entry points used by the seat are bound. The native event buffers
// and their pointer-free payloads are consumed synchronously on the seat thread.
var sdl struct {
	Init                  func(uint32) int32
	Quit                  func()
	SetHint               func(string, string) int32
	GetError              func() string
	ClearError            func()
	SetError              func(string, string) int32
	CreateWindow          func(string, int32, int32, int32, int32, uint32) unsafe.Pointer
	DestroyWindow         func(unsafe.Pointer)
	GetWindowID           func(unsafe.Pointer) uint32
	GetWindowFlags        func(unsafe.Pointer) uint32
	GetWindowSize         func(unsafe.Pointer, *int32, *int32)
	GetWindowPosition     func(unsafe.Pointer, *int32, *int32)
	GetWindowDisplayIndex func(unsafe.Pointer) int32
	SetWindowSize         func(unsafe.Pointer, int32, int32)
	SetWindowPosition     func(unsafe.Pointer, int32, int32)
	SetWindowGrab         func(unsafe.Pointer, int32)
	SetWindowFullscreen   func(unsafe.Pointer, uint32) int32
	SetWindowResizable    func(unsafe.Pointer, int32)
	SetWindowBordered     func(unsafe.Pointer, int32)
	GetDisplayBounds      func(int32, *Rect) int32
	SetRelativeMouseMode  func(int32) int32
	WarpMouseInWindow     func(unsafe.Pointer, int32, int32)
	ShowCursor            func(int32) int32
	GL_SetAttribute       func(GLattr, int32) int32
	GL_CreateContext      func(unsafe.Pointer) GLContext
	GL_MakeCurrent        func(unsafe.Pointer, GLContext) int32
	GL_SetSwapInterval    func(int32) int32
	GL_DeleteContext      func(GLContext)
	GL_SwapWindow         func(unsafe.Pointer)
	GL_GetDrawableSize    func(unsafe.Pointer, *int32, *int32)
	StartTextInput        func()
	StopTextInput         func()
	PumpEvents            func()
	PollEvent             func(unsafe.Pointer) int32
	HasEvents             func(uint32, uint32) int32
	GetTicks              func() uint32
	GetModState           func() int32
	GetClipboardText      func() *byte
	Free                  func(unsafe.Pointer)
}

var loadSDL = sync.OnceValue(func() error {
	lookup, err := loadSDL2()
	if err != nil {
		return err
	}
	fields := reflect.ValueOf(&sdl).Elem()
	addresses := make([]uintptr, fields.NumField())
	for i := range addresses {
		name := "SDL_" + fields.Type().Field(i).Name
		if name == "SDL_Free" {
			name = "SDL_free"
		}
		addresses[i], err = lookup(name)
		if err != nil {
			return fmt.Errorf("load %s: %w", name, err)
		}
	}
	for i, addr := range addresses {
		purego.RegisterFunc(fields.Field(i).Addr().Interface(), addr)
	}
	return nil
})
