package legacy

/*
#include "GAME3_2.h"
#include "wall_reflect_collide_4e9d80.h"
#include "audio_event_collide_4eaad0.h"
#include "spark_explosion_collide_4e9ac0.h"
#include "damage_collide_4e9430.h"
#include "mana_drain_collide_4e9490.h"
#include "monster_arrow_collide_4eb800.h"
#include "cgo_const.h"

typedef const char damage_type_const_name_t;
*/
import "C"

import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_parseDamageTypeByName_4E0A00
func nox_xxx_parseDamageTypeByName_4E0A00(name *C.damage_type_const_name_t) C.int {
	return C.int(damageTypeNamed4E0A00(GoString((*C.char)(unsafe.Pointer(name)))))
}

// nextCollideSpaceToken terminates the token in the caller buffer and
// returns the following cursor, as the legacy strtok calls did.
func nextCollideSpaceToken(args *C.char) (string, *C.char) {
	raw := GoString(args)
	token := strings.TrimLeft(raw, " ")
	end := strings.IndexByte(token, ' ')
	if end < 0 {
		return token, nil
	}
	offset := len(raw) - len(token) + end
	*(*C.char)(unsafe.Add(unsafe.Pointer(args), offset)) = 0
	return token[:end], (*C.char)(unsafe.Add(unsafe.Pointer(args), offset+1))
}

//export sub_536D80
func sub_536D80(args *C.char, data unsafe.Pointer) C.int {
	return C.int(bool2int(readProjectileCollisionParameter_536D80((*byte)(unsafe.Pointer(args)), (*int32)(unsafe.Pointer(data)))))
}

//export sub_536DA0
func sub_536DA0(args *C.char, data *C.nox_audio_event_collide_data_t) C.int {
	return C.int(bool2int(readAudioCollisionSound_536DA0((*byte)(unsafe.Pointer(args)), (*server.AudioEventCollideData)(unsafe.Pointer(data)))))
}

//export nox_xxx_collideSparkExplosionLoad_536DE0
func nox_xxx_collideSparkExplosionLoad_536DE0(args *C.char, data *C.nox_spark_explosion_collide_data_t) C.int {
	return C.int(bool2int(parseCollideSpark((*byte)(unsafe.Pointer(args)), (*server.SparkExplosionCollideData)(unsafe.Pointer(data)))))
}

//export nox_xxx_collideDamageLoad_536E10
func nox_xxx_collideDamageLoad_536E10(args *C.char, data *C.nox_damage_collide_data_t) C.int {
	return C.int(bool2int(parseCollideDamage((*byte)(unsafe.Pointer(args)), (*server.DamageCollideData)(unsafe.Pointer(data)))))
}

//export nox_xxx_collideManaDrainLoad_536E50
func nox_xxx_collideManaDrainLoad_536E50(args *C.char, data *C.nox_mana_drain_collide_data_t) C.int {
	return C.int(bool2int(parseCollideManaDrain((*byte)(unsafe.Pointer(args)), (*server.ManaDrainCollideData)(unsafe.Pointer(data)))))
}

//export sub_536E80
func sub_536E80(args *C.char, data *C.nox_monster_arrow_collide_data_t) C.int {
	return C.int(bool2int(readMonsterArrowCollisionDamage_536E80((*byte)(unsafe.Pointer(args)), (*server.MonsterArrowCollideData)(unsafe.Pointer(data)))))
}
