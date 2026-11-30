//go:build !cgo && unix

package legacy

import (
	"os"
	"syscall"
)

func abortLegacyProcess() {
	if err := syscall.Kill(os.Getpid(), syscall.SIGABRT); err != nil {
		os.Exit(3)
	}
	// The Go runtime terminates the process when it receives SIGABRT.
	select {}
}
