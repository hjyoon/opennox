//go:build !cgo && !unix

package legacy

import "os"

func intrusiveListAbort4258E0() {
	os.Exit(3)
}
