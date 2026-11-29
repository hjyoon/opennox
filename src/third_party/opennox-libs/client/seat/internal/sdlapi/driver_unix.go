//go:build darwin || freebsd || linux || netbsd

package sdlapi

import (
	"fmt"
	"runtime"

	"github.com/ebitengine/purego"
)

func loadSDL2() (func(string) (uintptr, error), error) {
	names := []string{"libSDL2-2.0.so.0", "libSDL2.so"}
	if runtime.GOOS == "darwin" {
		names = []string{
			"libSDL2-2.0.0.dylib", "libSDL2.dylib",
			"/opt/homebrew/lib/libSDL2-2.0.0.dylib",
			"/opt/homebrew/opt/sdl2/lib/libSDL2-2.0.0.dylib",
			"/usr/local/lib/libSDL2-2.0.0.dylib",
			"/Library/Frameworks/SDL2.framework/SDL2",
		}
	}
	var last error
	for _, name := range names {
		dll, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err == nil {
			return func(symbol string) (uintptr, error) { return purego.Dlsym(dll, symbol) }, nil
		}
		last = err
	}
	return nil, fmt.Errorf("load SDL2: %w", last)
}
