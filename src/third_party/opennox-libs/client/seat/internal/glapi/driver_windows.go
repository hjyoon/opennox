package glapi

import (
	"sync"
	"syscall"
	"unsafe"
)

var openGLFunctions = sync.OnceValues(func() (func(string) (uintptr, error), error) {
	dll, err := syscall.LoadDLL("opengl32.dll")
	if err != nil {
		return nil, err
	}
	wgl, err := dll.FindProc("wglGetProcAddress")
	if err != nil {
		return nil, err
	}
	return func(name string) (uintptr, error) {
		raw, err := syscall.BytePtrFromString(name)
		if err != nil {
			return 0, err
		}
		address, _, _ := syscall.SyscallN(wgl.Addr(), uintptr(unsafe.Pointer(raw)))
		if address > 3 && address != ^uintptr(0) {
			return address, nil
		}
		proc, err := dll.FindProc(name)
		if err != nil {
			return 0, err
		}
		return proc.Addr(), nil
	}, nil
})
