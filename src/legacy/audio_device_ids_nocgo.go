//go:build !cgo

package legacy

import "unsafe"

var audioDeviceTokens [13]byte

var audioDeviceIDs = audioDeviceCallbackIdentities{
	createVoice:    unsafe.Pointer(&audioDeviceTokens[0]),
	destroyVoice:   unsafe.Pointer(&audioDeviceTokens[1]),
	playVoice:      unsafe.Pointer(&audioDeviceTokens[2]),
	stopVoice:      unsafe.Pointer(&audioDeviceTokens[3]),
	pauseVoice:     unsafe.Pointer(&audioDeviceTokens[4]),
	resumeVoice:    unsafe.Pointer(&audioDeviceTokens[5]),
	voiceStatus:    unsafe.Pointer(&audioDeviceTokens[6]),
	refreshVoice:   unsafe.Pointer(&audioDeviceTokens[7]),
	restartVoice:   unsafe.Pointer(&audioDeviceTokens[8]),
	createDevice:   unsafe.Pointer(&audioDeviceTokens[9]),
	destroyDevice:  unsafe.Pointer(&audioDeviceTokens[10]),
	createContext:  unsafe.Pointer(&audioDeviceTokens[11]),
	destroyContext: unsafe.Pointer(&audioDeviceTokens[12]),
}
