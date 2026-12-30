package legacy

import "unsafe"

type audioDeviceCallbackIdentities struct {
	createVoice    unsafe.Pointer
	destroyVoice   unsafe.Pointer
	playVoice      unsafe.Pointer
	stopVoice      unsafe.Pointer
	pauseVoice     unsafe.Pointer
	resumeVoice    unsafe.Pointer
	voiceStatus    unsafe.Pointer
	refreshVoice   unsafe.Pointer
	restartVoice   unsafe.Pointer
	createDevice   unsafe.Pointer
	destroyDevice  unsafe.Pointer
	createContext  unsafe.Pointer
	destroyContext unsafe.Pointer
}

var audioDeviceCallbacks = map[unsafe.Pointer]func(unsafe.Pointer) int32{
	audioDeviceIDs.createVoice:    func(p unsafe.Pointer) int32 { return int32(AllocateAudioVoiceSample_43EC30(p)) },
	audioDeviceIDs.destroyVoice:   func(p unsafe.Pointer) int32 { return int32(FreeAudioVoiceSample_43ECB0(p)) },
	audioDeviceIDs.playVoice:      func(p unsafe.Pointer) int32 { return int32(StartAudioVoiceSample_43ED00(p)) },
	audioDeviceIDs.stopVoice:      func(p unsafe.Pointer) int32 { return int32(EndAudioVoiceSample_43EFD0(p)) },
	audioDeviceIDs.pauseVoice:     pauseAudioVoice_43F010,
	audioDeviceIDs.resumeVoice:    resumeAudioVoice_43F030,
	audioDeviceIDs.voiceStatus:    audioVoiceStatus_43F050,
	audioDeviceIDs.refreshVoice:   func(p unsafe.Pointer) int32 { return int32(ApplyAudioVoiceMix_43F060(p)) },
	audioDeviceIDs.restartVoice:   restartAudioVoice_43F0D0,
	audioDeviceIDs.createDevice:   func(p unsafe.Pointer) int32 { return int32(InitializeAudioDevice_43E940(p)) },
	audioDeviceIDs.destroyDevice:  func(unsafe.Pointer) int32 { ShutdownAILServices_43E9F0(); return 0 },
	audioDeviceIDs.createContext:  func(p unsafe.Pointer) int32 { return int32(OpenAudioContextDriver_43EA20(p)) },
	audioDeviceIDs.destroyContext: func(unsafe.Pointer) int32 { return int32(CloseDigitalAudioDriver_43EC10()) },
}

func pauseAudioVoice_43F010(p unsafe.Pointer) int32 {
	(*AudioVoiceNative)(p).Sample.Handle.Stop()
	return 0
}

func resumeAudioVoice_43F030(p unsafe.Pointer) int32 {
	(*AudioVoiceNative)(p).Sample.Handle.Resume()
	return 0
}

func audioVoiceStatus_43F050(unsafe.Pointer) int32 { return 0 }

func restartAudioVoice_43F0D0(unsafe.Pointer) int32 { return 0 }
