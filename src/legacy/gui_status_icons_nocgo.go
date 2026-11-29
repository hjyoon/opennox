//go:build !cgo

package legacy

import "unsafe"

var statusDrawTokens [2]byte

var chatStatusDrawID = unsafe.Pointer(&statusDrawTokens[0])
var observerStatusDrawID = unsafe.Pointer(&statusDrawTokens[1])
