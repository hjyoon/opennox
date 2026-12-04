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
func sub_43D9E0(a1p unsafe.Pointer) {
	MusicModule.QueueMusicRequest_43D9E0(*(*music.MusicState)(a1p))
}

//export sub_43DD10
func sub_43DD10(ret unsafe.Pointer) {
	*(*music.MusicState)(ret) = MusicModule.CurrentMusicRequest_43DD10()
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
func sub_43D9B0(a1_cgo, a2_cgo int32) {
	a1 := int(a1_cgo)
	a2 := int(a2_cgo)
	QueueMusicTrack_43D9B0(uint32(a1), uint32(a2))
}

//export sub_43DD70
func sub_43DD70(a1_cgo, a2_cgo int32) {
	a1 := int(a1_cgo)
	a2 := int(a2_cgo)
	MusicModule.BeginMusicOverride_43DD70(uint32(a1), uint32(a2))
}
