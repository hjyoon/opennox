package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_spellCastedCaster_native
func nox_xxx_spellCastedCaster_native(record unsafe.Pointer) *nox_object_t {
	if record == nil {
		return nil
	}
	return asObjectC((*server.DurSpell)(record).Caster)
}

//export nox_xxx_spellCastedSpell_native
func nox_xxx_spellCastedSpell_native(record unsafe.Pointer) int32 {
	if record == nil {
		return 0
	}
	return int32((*server.DurSpell)(record).Spell)
}
