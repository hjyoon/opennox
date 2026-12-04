package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_lightningSpellDuration_52FFD0
func nox_xxx_lightningSpellDuration_52FFD0(record unsafe.Pointer, from, to *nox_object_t) {
	GetServer().S().Spells.Dur.PrependChainLightningRay_52FFD0((*server.DurSpell)(record), asObjectS(from), asObjectS(to))
}
