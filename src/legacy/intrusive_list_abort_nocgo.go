//go:build !cgo && !unix

package legacy

import "os"

func abortLegacyProcess() {
	os.Exit(3)
}
