package legacy

/*
#include "server__object__die__die.h"
#include "GAME4_3.h"
#include "GAME5.h"

void nox_xxx_diePlayer_54D2B0_go(nox_object_t* unit);
void nox_xxx_dieCreateObject_54E010_go(nox_object_t* source);
void nox_xxx_dieSpawnObject_54E070_go(nox_object_t* source);
void nox_xxx_diePolyp_54CB10_go(nox_object_t* source);
void nox_xxx_dieMarker_54E460_go(nox_object_t* source);
void nox_xxx_dieBoulder_54E4B0_go(nox_object_t* source);
void nox_xxx_dieMonsterGen_54E630_go(nox_object_t* source);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var objectDeathIDs = objectDeathIdentities{
	Player:           C.nox_xxx_diePlayer_54D2B0_go,
	Potion:           C.nox_xxx_diePotion_54CBB0,
	ImpEgg:           C.nox_xxx_dieImpEgg_54CAE0,
	Glyph:            C.nox_xxx_dieGlyph_54DF30,
	Barrel:           C.nox_xxx_dieBarrel_54DFA0,
	CreateObject:     C.nox_xxx_dieCreateObject_54E010_go,
	SpawnObject:      C.nox_xxx_dieSpawnObject_54E070_go,
	Polyp:            C.nox_xxx_diePolyp_54CB10,
	Marker:           C.nox_xxx_dieMarker_54E460_go,
	Weapon:           C.nox_xxx_dieWeapon_54E370_obj_die,
	Armor:            C.nox_xxx_dieArmor_54E170_obj_die,
	Boulder:          C.nox_xxx_dieBoulder_54E4B0_go,
	GameBall:         C.nox_xxx_dieGameBall_54E620,
	MonsterGenerator: C.nox_xxx_dieMonsterGen_54E630_go,
}

//export nox_xxx_dieBarrel_54DFA0
func nox_xxx_dieBarrel_54DFA0(source *nox_object_t) {
	barrelDieCall54DFA0(asObjectS(source))
}

func createObjectDieExportCall54E010(source *server.Object) {
	C.nox_xxx_dieCreateObject_54E010_go(asObjectC(source))
}

func spawnObjectDieExportCall54E070(source *server.Object) {
	C.nox_xxx_dieSpawnObject_54E070_go(asObjectC(source))
}

func polypDieExportCall54CB10(source *server.Object) {
	C.nox_xxx_diePolyp_54CB10_go(asObjectC(source))
}

func markerDieExportCall54E460(source *server.Object) {
	C.nox_xxx_dieMarker_54E460_go(asObjectC(source))
}

func boulderDieExportCall54E4B0(source *server.Object) {
	C.nox_xxx_dieBoulder_54E4B0_go(asObjectC(source))
}

func monsterGeneratorDieExportCall54E630(source *server.Object) {
	C.nox_xxx_dieMonsterGen_54E630_go(asObjectC(source))
}

func playerDieExportCall54D2B0(unit *server.Object) {
	C.nox_xxx_diePlayer_54D2B0_go(asObjectC(unit))
}

func glyphDieExportCall54DF30(obj *server.Object) {
	C.nox_xxx_dieGlyph_54DF30(asObjectC(obj))
}

//export nox_xxx_dieCreateObject_54E010_go
func nox_xxx_dieCreateObject_54E010_go(source *nox_object_t) {
	createObjectDieCall54E010(asObjectS(source))
}

//export nox_xxx_dieSpawnObject_54E070_go
func nox_xxx_dieSpawnObject_54E070_go(source *nox_object_t) {
	spawnObjectDieCall54E070(asObjectS(source))
}

//export nox_xxx_diePolyp_54CB10_go
func nox_xxx_diePolyp_54CB10_go(source *nox_object_t) {
	polypDieCall54CB10(asObjectS(source))
}

//export nox_xxx_dieMarker_54E460_go
func nox_xxx_dieMarker_54E460_go(source *nox_object_t) {
	markerDieCall54E460(asObjectS(source))
}

//export nox_xxx_dieBoulder_54E4B0_go
func nox_xxx_dieBoulder_54E4B0_go(source *nox_object_t) {
	boulderDieCall54E4B0(asObjectS(source))
}

//export nox_xxx_dieMonsterGen_54E630_go
func nox_xxx_dieMonsterGen_54E630_go(source *nox_object_t) {
	monsterGeneratorDieCall54E630(asObjectS(source))
}

//export nox_xxx_diePlayer_54D2B0_go
func nox_xxx_diePlayer_54D2B0_go(unitp *nox_object_t) {
	playerDieCall54D2B0(asObjectS(unitp))
}

func Nox_call_objectType_parseDeath_go(parse unsafe.Pointer, arguments string, deathData unsafe.Pointer) int {
	text := CString(arguments)
	defer StrFree(text)
	return callObjectTypeParser(parse, text, deathData)
}
