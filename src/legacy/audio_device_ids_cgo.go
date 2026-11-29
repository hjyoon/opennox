package legacy

/*
#include "GAME1_3.h"
*/
import "C"

var audioDeviceIDs = audioDeviceCallbackIdentities{
	createVoice:    C.sub_43EC30,
	destroyVoice:   C.sub_43ECB0,
	playVoice:      C.sub_43ED00,
	stopVoice:      C.sub_43EFD0,
	pauseVoice:     C.sub_43F010,
	resumeVoice:    C.sub_43F030,
	voiceStatus:    C.sub_43F050,
	refreshVoice:   C.sub_43F060,
	restartVoice:   C.sub_43F0D0,
	createDevice:   C.sub_43E940,
	destroyDevice:  C.sub_43E9F0,
	createContext:  C.sub_43EA20,
	destroyContext: C.sub_43EC10,
}
