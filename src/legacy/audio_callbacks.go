package legacy

import "unsafe"

var audioCallbackMarkers [4]byte

var audioCallbackIdentities = [4]unsafe.Pointer{
	unsafe.Pointer(&audioCallbackMarkers[0]),
	unsafe.Pointer(&audioCallbackMarkers[1]),
	unsafe.Pointer(&audioCallbackMarkers[2]),
	unsafe.Pointer(&audioCallbackMarkers[3]),
}

func audioNativeCall(callback, object unsafe.Pointer) int32 {
	switch callback {
	case nil:
		return 0
	case audioCallbackIdentities[0]:
		return refillAudioVoice_4BD8C0(object)
	case audioCallbackIdentities[1]:
		return restartAudioVoice_4BD940(object)
	case audioCallbackIdentities[2]:
		return finishAudioVoice_4BD9B0(object)
	case audioCallbackIdentities[3]:
		return refreshAudioContext_4873C0(object)
	}
	if fn := audioDeviceCallbacks[callback]; fn != nil {
		return fn(object)
	}
	return callForeignAudio(callback, object)
}

func audioNativeVoid(callback, object unsafe.Pointer) {
	if callback == nil {
		return
	}
	if fn := audioDeviceCallbacks[callback]; fn != nil {
		fn(object)
		return
	}
	callForeignAudioVoid(callback, object)
}
