package glapi

import (
	"sync"

	"github.com/ebitengine/purego"
)

var openGLFunctions = sync.OnceValues(func() (func(string) (uintptr, error), error) {
	const framework = "/System/Library/Frameworks/OpenGL.framework/OpenGL"
	dll, err := purego.Dlopen(framework, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	return func(name string) (uintptr, error) { return purego.Dlsym(dll, name) }, nil
})
