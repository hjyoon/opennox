package legacy

/*
#include "cgo_const.h"
#include <string.h>
#include "GAME4.h"
#include "GAME3_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

type game4RewardRuntime struct {
	send     func(int, []byte) int
	name     func(*server.Object) string
	guide    func(string) int
	bonus    func() float64
	floatInt func(float32) int32
}

var game4RewardServices = func() game4RewardRuntime {
	return game4RewardRuntime{
		send: func(ind int, p []byte) int {
			return GetServer().S().QueueUnsequencedImportantPacket_4E5420(ind, p, nil, 1)
		},
		name:     func(o *server.Object) string { return C.GoString(C.nox_xxx_getUnitName_4E39D0(asObjectC(o))) },
		guide:    playerGuideByName41B420,
		bonus:    func() float64 { return float64(nox_xxx_gamedataGetFloat_419D40(internCStr("FieldGuideDamageBonus"))) },
		floatInt: server.X87TruncateSignedDWORD419A70,
	}
}

//export nox_xxx_netSendRewardNotify_4FAD50
func nox_xxx_netSendRewardNotify_4FAD50(unit *C.nox_object_t, kind C.int, target *C.nox_object_t, flags C.char) C.uintptr_t {
	result := server.RewardNotifyNative4FAD50(asObjectS(unit), asObjectS(target), int32(kind), byte(flags), func(recipient int, packet []byte) int {
		return game4RewardServices().send(recipient, packet)
	})
	return C.uintptr_t(result)
}

//export sub_4FADD0
func sub_4FADD0(unit *C.nox_object_t, name *C.nox_cgo_const_char, flags C.char) {
	sendPlayerTextWithNumber_4FADD0(asObjectS(unit), name, byte(flags))
}

func sendPlayerTextWithNumber_4FADD0(unit *server.Object, name *C.nox_cgo_const_char, flags byte) {
	if unit == nil || uint8(unit.ObjClass)&uint8(object.ClassPlayer) == 0 || name == nil || unit.UpdateData == nil {
		return
	}
	u := (*server.PlayerUpdateData)(unit.UpdateData)
	if u.Player == nil {
		return
	}
	// Bound actual bytes. The old uint8(strlen+1) gate accepted overflowing names.
	n := int(C.strnlen(name, 49))
	if n == 0 || n > 48 {
		return
	}
	packet := [52]byte{0xf0, 33}
	copy(packet[2:], unsafe.Slice((*byte)(unsafe.Pointer(name)), n))
	packet[51] = flags
	game4RewardServices().send(int(u.Player.PlayerInd), packet[:])
}

func beastGuideLevelForTarget_4FB000(unit, creature *server.Object, r game4RewardRuntime) int32 {
	if unit == nil || creature == nil || uint8(unit.ObjClass)&uint8(object.ClassPlayer) == 0 || uint8(creature.ObjClass)&uint8(object.ClassMonster) == 0 || unit.UpdateData == nil {
		return 0
	}
	u := (*server.PlayerUpdateData)(unit.UpdateData)
	guide := r.guide(r.name(creature))
	if u.Player == nil || guide <= 0 || guide >= len(u.Player.BeastScrollLvl) {
		return 0
	}
	return int32(u.Player.BeastScrollLvl[guide])
}

//export sub_4FB000
func sub_4FB000(unit, creature *C.nox_object_t) C.int {
	return C.int(beastGuideLevelForTarget_4FB000(asObjectS(unit), asObjectS(creature), game4RewardServices()))
}

//export sub_4FB050
func sub_4FB050(unit, creature *C.nox_object_t, damage *C.int) C.int {
	return C.int(applyBeastGuideDamageBonus_4FB050(asObjectS(unit), asObjectS(creature), (*int32)(damage), game4RewardServices()))
}

func applyBeastGuideDamageBonus_4FB050(unit, creature *server.Object, damage *int32, r game4RewardRuntime) int32 {
	level := beastGuideLevelForTarget_4FB000(unit, creature, r)
	if level == 0 {
		return 0
	}
	result := r.floatInt(server.BeastGuideDamageBeforeConversion_4FB050(r.bonus(), *damage))
	*damage = result
	return result
}
