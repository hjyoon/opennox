//go:build darwin || freebsd || linux || netbsd

package openal

import (
	"fmt"
	"runtime"

	"github.com/ebitengine/purego"
)

func loadOpenALLibrary() (func(string) (uintptr, error), error) {
	libraries := []string{"libopenal.so.1", "libopenal.so"}
	if runtime.GOOS == "darwin" {
		libraries = []string{
			"libopenal.1.dylib",
			"libopenal.dylib",
			"/opt/homebrew/opt/openal-soft/lib/libopenal.1.dylib",
			"/usr/local/opt/openal-soft/lib/libopenal.1.dylib",
			"/System/Library/Frameworks/OpenAL.framework/OpenAL",
		}
	}
	var last error
	for _, name := range libraries {
		handle, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err == nil {
			return func(symbol string) (uintptr, error) { return purego.Dlsym(handle, symbol) }, nil
		}
		last = err
	}
	return nil, fmt.Errorf("load OpenAL: %w", last)
}
