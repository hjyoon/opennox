package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME4_1.h"
#include "client__draw__fx.h"
*/
import "C"

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export sub_4B6880
func sub_4B6880(vp *C.uint32_t, dr *C.nox_drawable, bright, dim C.int) C.int {
	return C.int(game3SparkDraw((*noxrender.Viewport)(unsafe.Pointer(vp)), asDrawable(dr), uint32(bright), uint32(dim), game3EffectsFactory()))
}

//export sub_4B6970
func sub_4B6970(vp *C.uint32_t, dr *C.nox_drawable, bright, dim C.int) C.int {
	return C.int(drawMovingSpark(asViewportP(unsafe.Pointer(vp)), asDrawable(dr), uint32(bright), uint32(dim)))
}

//export sub_4B69F0
func sub_4B69F0(dr *C.nox_drawable) C.short {
	return C.short(game3Bounce(asDrawable(dr), game3EffectsFactory().frame))
}

//export sub_4B6B80
func sub_4B6B80(vp *C.int, dr *C.nox_drawable, moving C.int) C.int {
	return C.int(game3GlowDraw((*noxrender.Viewport)(unsafe.Pointer(vp)), asDrawable(dr), moving != 0, game3EffectsFactory()))
}

//export nox_xxx_netHandleSummonPacket_4B7C40
func nox_xxx_netHandleSummonPacket_4B7C40(id C.short, xy *C.ushort, thing C.ushort, direction C.uchar, lifetime C.short) C.uint32_t {
	raw := unsafe.Slice((*byte)(unsafe.Pointer(xy)), 4)
	readPosition := func() image.Point {
		return image.Pt(int(binary.LittleEndian.Uint16(raw)), int(binary.LittleEndian.Uint16(raw[2:])))
	}
	pos := readPosition()
	h := game3EffectsFactory()
	d := h.load(h.typeID("SummonEffect"), pos)
	if d == nil {
		return 0
	}
	child := h.newChild(uint16(thing))
	if child == nil {
		return 0
	}
	child.WorldPosition = readPosition()
	child.AnimationDirection = h.direction(byte(direction))
	child.AnimationState = 8
	data := d.UnionSummon()
	data.Child = child
	data.Lifetime = uint16(lifetime)
	data.ID = uint16(id)
	frame := h.frame()
	d.AnimationStartFrame = frame
	return C.uint32_t(frame)
}

const (
	summonEffectTypeOffset_715164               = 1313744 // GAME.EXE 004B7EF6 caches the SummonEffect drawable type.
	sphericalShieldTypeTableOffset_715168       = 1313748 // GAME.EXE 004B7F9F starts the nine direction slots.
	sphericalShieldUnusedDirectionOffset_715178 = 1313764 // GAME.EXE 004B800B clears the direction without a shield sprite.
	sphericalShieldTypesLoadedOffset_71518C     = 1313784 // GAME.EXE 004B8015 marks the direction table initialized.
)

//export sub_4B7EE0
func sub_4B7EE0(id C.short) {
	h := game3EffectsFactory()
	p := memmap.PtrUint32(0x5D4594, summonEffectTypeOffset_715164)
	if *p == 0 {
		*p = h.typeID("SummonEffect")
	}
	if worldWordStorage.summonBlueSparkTypeIndex_715160 == 0 {
		worldWordStorage.summonBlueSparkTypeIndex_715160 = h.typeID("BlueSpark")
	}
	for d := h.first(); d != nil; d = d.Next() {
		if d.TypeIDVal == *p && d.UnionSummon().ID == uint16(id) {
			h.pointFX(uint32(worldWordStorage.summonBlueSparkTypeIndex_715160), d.WorldPosition)
			h.deleteChild(d.UnionSummon().Child)
			h.deleteSelf(d)
			return
		}
	}
}

//export nox_xxx_spriteShieldLoad_4B7F90
func nox_xxx_spriteShieldLoad_4B7F90() C.int {
	h := game3EffectsFactory()
	names := []string{"SphericalShieldNW", "SphericalShieldN", "SphericalShieldNE", "SphericalShieldW", "", "SphericalShieldE", "SphericalShieldSW", "SphericalShieldS", "SphericalShieldSE"}
	var last uint32
	for i, name := range names {
		if name == "" {
			continue
		}
		last = h.typeID(name)
		*memmap.PtrUint32(0x5D4594, uintptr(sphericalShieldTypeTableOffset_715168+4*i)) = last
	}
	*memmap.PtrUint32(0x5D4594, sphericalShieldUnusedDirectionOffset_715178) = 0
	*memmap.PtrUint32(0x5D4594, sphericalShieldTypesLoadedOffset_71518C) = 1
	return C.int(last)
}
func game3ShieldScan(d *client.Drawable, code uint32) {
	for i := 0; i < 9; i++ {
		if d.TypeIDVal == memmap.Uint32(0x5D4594, uintptr(sphericalShieldTypeTableOffset_715168+4*i)) && *d.ShieldTargetNetCodeWord() == code {
			worldWordStorage.sphericalShieldSpriteFound_715190 = 1
		}
	}
}

//export nox_xxx_spriteScanForShield_4B81E0
func nox_xxx_spriteScanForShield_4B81E0(dr *C.nox_drawable, data unsafe.Pointer) {
	game3ShieldScan(asDrawable(dr), *(*uint32)(data))
}
func game3Shield(code uint32, direction int32, h game3EffectServices) uintptr {
	if memmap.Uint32(0x5D4594, sphericalShieldTypesLoadedOffset_71518C) == 0 {
		nox_xxx_spriteShieldLoad_4B7F90()
	}
	names := map[int32]string{0: "SphericalShieldNW", 1: "ShpericalShieldN", 2: "SphericalShieldNW", 3: "SphericalShieldW", 5: "SphericalShieldE", 6: "SphericalShieldSW", 7: "SphericalShieldS", 8: "SphericalShieldSE"}
	if name := names[direction]; name != "" {
		h.typeID(name)
	}
	d := h.byCode(code)
	if d == nil {
		return 0
	}
	p := d.WorldPosition
	rect := image.Rect(p.X-10, p.Y-10, p.X+10, p.Y+10)
	worldWordStorage.sphericalShieldSpriteFound_715190 = 0
	h.each(rect, func(other *client.Drawable) { game3ShieldScan(other, code) })
	if worldWordStorage.sphericalShieldSpriteFound_715190 == 1 {
		return 1
	}
	p = d.WorldPosition
	shield := h.load(memmap.Uint32(0x5D4594, uintptr(uint32(sphericalShieldTypeTableOffset_715168+4*direction))), image.Pt(p.X, p.Y+3))
	if shield == nil {
		return 0
	}
	*shield.ShieldTargetNetCodeWord() = code
	return uintptr(shield.C())
}

//export nox_xxx_fxShield_4B8090
func nox_xxx_fxShield_4B8090(code C.uint, direction C.int) C.uintptr_t {
	return C.uintptr_t(game3Shield(uint32(code), int32(direction), game3EffectsFactory()))
}

var game3MaterialFactory = func() game3MaterialServices {
	return game3MaterialServices{
		definition: func(bit uint32) *server.Modifier {
			s := GetServer().S()
			return s.Modif.WeaponDefinitionByType_413250(s.Weapons.WeaponTypeIndexForEquipBit_415840(bit))
		},
		set: nox_draw_setMaterial_4340A0,
	}
}

//export sub_4B8E10
func sub_4B8E10(entries unsafe.Pointer, token C.uintptr_t) C.uintptr_t {
	return C.uintptr_t(applyWeaponMaterialPalette_4B8E10((*[server.PlayerWeaponCnt]server.EquipmentData)(entries), uintptr(token), game3MaterialFactory()))
}
