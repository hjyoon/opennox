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
	child.PosVec = readPosition()
	child.AnimDir = h.direction(byte(direction))
	child.AnimInd = 8
	data := d.UnionSummon()
	data.Child = child
	data.Lifetime = uint16(lifetime)
	data.ID = uint16(id)
	frame := h.frame()
	d.AnimStart = frame
	return C.uint32_t(frame)
}

//export sub_4B7EE0
func sub_4B7EE0(id C.short) {
	h := game3EffectsFactory()
	p := memmap.PtrUint32(0x5D4594, 1313744)
	if *p == 0 {
		*p = h.typeID("SummonEffect")
	}
	if worldWordStorage.map_effect_word_1313740 == 0 {
		worldWordStorage.map_effect_word_1313740 = h.typeID("BlueSpark")
	}
	for d := h.first(); d != nil; d = d.Next() {
		if d.TypeIDVal == *p && d.UnionSummon().ID == uint16(id) {
			h.pointFX(uint32(worldWordStorage.map_effect_word_1313740), d.PosVec)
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
		*memmap.PtrUint32(0x5D4594, uintptr(1313748+4*i)) = last
	}
	*memmap.PtrUint32(0x5D4594, 1313764) = 0
	*memmap.PtrUint32(0x5D4594, 1313784) = 1
	return C.int(last)
}
func game3ShieldScan(d *client.Drawable, code uint32) {
	for i := 0; i < 9; i++ {
		if d.TypeIDVal == memmap.Uint32(0x5D4594, uintptr(1313748+4*i)) && d.UnionEffect().Field_108 == code {
			worldWordStorage.map_effect_word_1313788 = 1
		}
	}
}

//export nox_xxx_spriteScanForShield_4B81E0
func nox_xxx_spriteScanForShield_4B81E0(dr *C.nox_drawable, data unsafe.Pointer) {
	game3ShieldScan(asDrawable(dr), *(*uint32)(data))
}
func game3Shield(code uint32, direction int32, h game3EffectServices) uintptr {
	if memmap.Uint32(0x5D4594, 1313784) == 0 {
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
	p := d.PosVec
	rect := image.Rect(p.X-10, p.Y-10, p.X+10, p.Y+10)
	worldWordStorage.map_effect_word_1313788 = 0
	h.each(rect, func(other *client.Drawable) { game3ShieldScan(other, code) })
	if worldWordStorage.map_effect_word_1313788 == 1 {
		return 1
	}
	p = d.PosVec
	shield := h.load(memmap.Uint32(0x5D4594, uintptr(uint32(1313748+4*direction))), image.Pt(p.X, p.Y+3))
	if shield == nil {
		return 0
	}
	shield.UnionEffect().Field_108 = code
	return uintptr(shield.C())
}

//export nox_xxx_fxShield_4B8090
func nox_xxx_fxShield_4B8090(code C.uint, direction C.int) C.uintptr_t {
	return C.uintptr_t(game3Shield(uint32(code), int32(direction), game3EffectsFactory()))
}

type game3MaterialServices struct {
	definition func(uint32) *server.Modifier
	set        func(int32, int32, int32, int32) int32
}

func game3MaterialRuntime(s *server.Server, data *noxrender.RenderData) game3MaterialServices {
	return game3MaterialServices{
		definition: func(bit uint32) *server.Modifier {
			return s.Modif.Nox_xxx_getProjectileClassById413250(s.Weapons.Sub_415840(bit))
		},
		set: func(ind, r, g, b int32) int32 {
			return setMaterialRGB4340A0(data, ind, r, g, b)
		},
	}
}

var game3MaterialFactory = func() game3MaterialServices {
	return game3MaterialServices{
		definition: func(bit uint32) *server.Modifier {
			s := GetServer().S()
			return s.Modif.Nox_xxx_getProjectileClassById413250(s.Weapons.Sub_415840(bit))
		},
		set: nox_draw_setMaterial_4340A0,
	}
}

func SetWeaponMaterials4B8E10(s *server.Server, data *noxrender.RenderData, entries *server.EquipWeaponData, bit uint32) {
	game3EquipmentMaterials(entries, uintptr(bit), game3MaterialRuntime(s, data))
}

func game3EquipmentMaterials(entries *[server.PlayerWeaponCnt]server.EquipmentData, token uintptr, h game3MaterialServices) uintptr {
	var found *server.EquipmentData
	for i := range entries {
		if uintptr(entries[i].Field0) == token {
			found = &entries[i]
			break
		}
	}
	if found == nil {
		return uintptr(unsafe.Pointer(entries)) + unsafe.Sizeof(*entries)
	}
	def := h.definition(uint32(token))
	if def == nil {
		return 0
	}
	for i := int32(1); i <= 6; i++ {
		c := def.Colors12[i]
		h.set(i, int32(c.R), int32(c.G), int32(c.B))
	}
	inds := def.ColorIndexes()
	var result int32
	for i := range found.Field4 {
		result = 0
		if p := found.Field4[i]; p != nil {
			c := (*server.ModifierEff)(p).Color24
			result = h.set(inds[i], int32(c.R), int32(c.G), int32(c.B))
		}
	}
	return uintptr(uint32(result))
}

//export sub_4B8E10
func sub_4B8E10(entries unsafe.Pointer, token C.uintptr_t) C.uintptr_t {
	return C.uintptr_t(game3EquipmentMaterials((*[server.PlayerWeaponCnt]server.EquipmentData)(entries), uintptr(token), game3MaterialFactory()))
}
