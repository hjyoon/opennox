package legacy

/*
#include "GAME3_1.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

//export sub_4B9470
func sub_4B9470(material **C.nox_flag_const_char_t) C.int {
	return C.int(flagMaterialColor((**byte)(unsafe.Pointer(material))))
}

//export sub_4B94E0
func sub_4B94E0(dr *nox_drawable) C.int {
	return C.int(flagDrawableColor(asDrawable(dr)))
}

//export sub_4B95D0
func sub_4B95D0(dr *nox_drawable) *C.uint32_t {
	return (*C.uint32_t)(weaponDrawableMaterials(asDrawable(dr)).C())
}

//export sub_4B9650
func sub_4B9650(thing C.int) *C.uint32_t {
	def := GetServer().S().Modif.Nox_xxx_getProjectileClassById413250(int(thing))
	applyDrawableEquipmentMaterials(def, nil)
	return (*C.uint32_t)(def.C())
}

//export sub_4B96F0
func sub_4B96F0(dr *nox_drawable) *C.uint32_t {
	return (*C.uint32_t)(armorDrawableMaterials(asDrawable(dr)).C())
}

func applyEquipmentMaterials(def unsafe.Pointer, drawable *nox_drawable) {
	applyDrawableEquipmentMaterials((*server.Modifier)(def), asDrawable(drawable))
}
