package legacy

/*
#include <defs.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
)

//export nox_xxx_getSevenDwords3_501940
func nox_xxx_getSevenDwords3_501940(i int32) int32 {
	return GetServer().S().Audio.SampleReferenceCount_501940(sound.ID(i))
}

//export nox_xxx_aud_501960
func nox_xxx_aud_501960(soundID int32, source *nox_object_t, kind int32, recipientCode int32) {
	GetServer().S().Audio.EventObj(sound.ID(soundID), asObjectS(source), int(kind), uint32(recipientCode))
}

//export nox_xxx_audCreate_501A30
func nox_xxx_audCreate_501A30(soundID int32, position *C.float2, kind int32, recipientCode int32) {
	GetServer().S().Audio.EventPos(sound.ID(soundID), *(*types.Pointf)(unsafe.Pointer(position)), int(kind), uint32(recipientCode))
}

//export nox_xxx_utilFindSound_40AF50
func nox_xxx_utilFindSound_40AF50(name *C.char) int32 {
	return int32(sound.ByLegacyName_40AF50(GoString(name)))
}

//export nox_xxx_getSndName_40AF80
func nox_xxx_getSndName_40AF80(id_cgo int32) *C.char {
	id := int(id_cgo)
	return internCStr(sound.ID(id).String())
}
