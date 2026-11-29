package legacy

/*
#include "defs.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "server__script__script.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

//export nox_server_resolveMonsterXferRefs_528DB0
func nox_server_resolveMonsterXferRefs_528DB0(objC *nox_object_t) {
	monsterResolveXferRefs528DB0(asObjectS(objC))
}

//export nox_xxx_XFerMonster_528DB0
func nox_xxx_XFerMonster_528DB0(object *nox_object_t) C.int {
	return C.int(monsterXferCall528DB0(cryptfile.Global(), asObjectS(object)))
}

//export nox_xxx_XFerNPC_52ADE0
func nox_xxx_XFerNPC_52ADE0(object *nox_object_t) C.int {
	return C.int(npcXferCall52ADE0(cryptfile.Global(), asObjectS(object)))
}

//export nox_xxx_XFer_ActionData_529CE0
func nox_xxx_XFer_ActionData_529CE0(objC *nox_object_t) C.int {
	obj := asObjectS(objC)
	cf := cryptfile.Global()
	if cf == nil || obj == nil || obj.UpdateData == nil {
		return 0
	}
	if cf.ReadOnly() {
		obj.TakeMonsterActionRefs()
	}
	refs := new(server.MonsterActionRefs)
	if err := monsterXferActionData529CE0(cf, obj, refs, true); err != nil {
		mapLog.Printf("nox_xxx_XFer_ActionData_529CE0: %v", err)
		return 0
	}
	if cf.ReadOnly() {
		obj.StoreMonsterActionRefs(refs)
	}
	return 1
}

//export nox_xxx_monsterOnSpawnSpellcaster_529BC0
func nox_xxx_monsterOnSpawnSpellcaster_529BC0(unit *nox_object_t) {
	monsterOnSpawnNative529BC0(asObjectS(unit), func() *server.Server { return GetServer().S() })
}

//export nox_xxx_XFer_ReadMonsterBuffs_52AAB0
func nox_xxx_XFer_ReadMonsterBuffs_52AAB0(objC *nox_object_t) C.int {
	cf := cryptfile.Global()
	obj := asObjectS(objC)
	if cf == nil || obj == nil {
		return 0
	}
	if err := monsterXferBuffs52AAB0(cf, obj); err != nil {
		mapLog.Printf("nox_xxx_XFer_ReadMonsterBuffs_52AAB0: %v", err)
		return 0
	}
	return 1
}
