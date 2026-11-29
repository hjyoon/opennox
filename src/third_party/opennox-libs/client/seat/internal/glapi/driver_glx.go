//go:build linux || freebsd || netbsd

package glapi

import (
	"sync"

	"github.com/ebitengine/purego"
)

var openGLFunctions = sync.OnceValues(func() (func(string) (uintptr, error), error) {
	dll, err := purego.Dlopen("libGL.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		dll, err = purego.Dlopen("libGL.so", purego.RTLD_NOW|purego.RTLD_LOCAL)
	}
	if err != nil {
		return nil, err
	}
	var glxAddress func(string) uintptr
	if symbol, err := purego.Dlsym(dll, "glXGetProcAddress"); err == nil {
		purego.RegisterFunc(&glxAddress, symbol)
	}
	return func(name string) (uintptr, error) {
		if glxAddress != nil {
			if address := glxAddress(name); address != 0 {
				return address, nil
			}
		}
		return purego.Dlsym(dll, name)
	}, nil
})
