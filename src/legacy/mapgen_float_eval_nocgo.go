//go:build !cgo

package legacy

import "runtime"

var mapgenFloatEvalMethod = func() int {
	if runtime.GOARCH == "386" {
		return 2
	}
	return 0
}()
