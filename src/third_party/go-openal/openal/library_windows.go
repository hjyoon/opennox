package openal

import "syscall"

func loadOpenALLibrary() (func(string) (uintptr, error), error) {
	library, err := syscall.LoadDLL("OpenAL32.dll")
	if err != nil {
		library, err = syscall.LoadDLL("libopenal-1.dll")
	}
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
