package legacy

/*
#include "defs.h"
void* nox_xxx_monsterDefByTT_517560(int a1);
short nox_xxx_monsterAutoSpells_54C0C0(nox_object_t* a1p);
*/
import "C"
import (
	"github.com/opennox/libs/spell"
)

//export nox_xxx_monsterCast_540A30
func nox_xxx_monsterCast_540A30(caster *nox_object_t, spellIndex C.int, target *nox_object_t) {
	asObjectS(caster).MonsterCast(spell.ID(spellIndex), asObjectS(target))
}

//export nox_xxx_monsterCreateFn_54C480
func nox_xxx_monsterCreateFn_54C480(u *nox_object_t) {
	Nox_xxx_monsterCreateFn_54C480(asObjectS(u))
}
