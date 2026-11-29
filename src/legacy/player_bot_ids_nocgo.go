//go:build !cgo

package legacy

import "unsafe"

var playerUpdateTokens [2]byte

var (
	playerBotUpdateID      = unsafe.Pointer(&playerUpdateTokens[0])
	playerObserverUpdateID = unsafe.Pointer(&playerUpdateTokens[1])
)
