package sdlapi

import "syscall"

func loadSDL2() (func(string) (uintptr, error), error) {
	library, err := syscall.LoadDLL("SDL2.dll")
	if err != nil {
		return nil, err
	}
	return func(symbol string) (uintptr, error) {
		proc, err := library.FindProc(symbol)
		if err != nil {
			return 0, err
		}
		return proc.Addr(), nil
	}, nil
}
