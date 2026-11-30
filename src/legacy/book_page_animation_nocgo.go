//go:build !cgo

package legacy

import (
	"fmt"
	"unsafe"
)

var bookAnimationCallbackTokens [2]byte
var bookAnimationCallbackIDs = [2]unsafe.Pointer{
	unsafe.Pointer(&bookAnimationCallbackTokens[0]),
	unsafe.Pointer(&bookAnimationCallbackTokens[1]),
}

func callForeignImageAnimationEnd(callback unsafe.Pointer, _ *ImageRef) {
	panic(fmt.Sprintf("unregistered image animation callback %p", callback))
}
