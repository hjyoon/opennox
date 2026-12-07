package legacy

/*
#include <stdint.h>

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/music"
)

//export sub_43D9E0
func sub_43D9E0(request unsafe.Pointer) {
	MusicModule.QueueMusicRequestRecord_43D9E0((*music.MusicState)(request))
}

//export sub_43DD10
func sub_43DD10(destination unsafe.Pointer) {
	*(*music.MusicState)(destination) = MusicModule.CurrentMusicRequest_43DD10()
}

//export sub_43DBD0
func sub_43DBD0() {
	MusicModule.PushMusicPause_43DBD0()
}

//export sub_43DBE0
func sub_43DBE0() {
	MusicModule.PopMusicPause_43DBE0()
}

//export sub_43D9B0
func sub_43D9B0(trackIndex, volumePercent int32) {
	QueueMusicTrack_43D9B0(uint32(trackIndex), uint32(volumePercent))
}

//export sub_43DD70
func sub_43DD70(trackIndex, volumePercent int32) {
	MusicModule.BeginMusicOverride_43DD70(uint32(trackIndex), uint32(volumePercent))
}
