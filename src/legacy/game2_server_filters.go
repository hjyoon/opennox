package legacy

/*
#include "cgo_const.h"
#include "game2_server_bridge.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export sub_4532E0
func sub_4532E0() *C.nox_window { return (*C.nox_window)(layoutServerObjectFilters_4532E0().C()) }

//export sub_453350
func sub_453350(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(drawServerTabBackground(asWindow(w), asWindowData(d)))
}

//export sub_4533D0
func sub_4533D0(unused1 *C.nox_window, event C.int, control *C.nox_window, unused2 C.uintptr_t) C.int {
	handleServerObjectFilter_4533D0(int(event), asWindow(control))
	return 0
}

//export sub_4535E0
func sub_4535E0(p *C.int) *C.int {
	*serverWeaponFilterMask_6D3960() = server.WeaponAllowanceMaskFromWord(uint32(*p))
	return p
}

//export sub_4535F0
func sub_4535F0(v C.int) C.int {
	*serverArmorFilterMask_6D3964() = uint32(v)
	return v
}

//export sub_453600
func sub_453600() *C.char { return (*C.char)(unsafe.Pointer(serverWeaponFilterMask_6D3960())) }

//export sub_453610
func sub_453610() C.int { return C.int(*serverArmorFilterMask_6D3964()) }

//export sub_453620
func sub_453620(p *C.uint8_t, mask C.char, set C.int) *C.uint8_t {
	if set != 0 {
		*p |= C.uint8_t(mask)
	} else {
		*p &^= C.uint8_t(mask)
	}
	return p
}

//export sub_453640
func sub_453640(p *C.uint32_t, mask, set C.int) *C.uint32_t {
	if set != 0 {
		*p |= C.uint32_t(mask)
	} else {
		*p &^= C.uint32_t(mask)
	}
	return p
}

//export sub_453660
func sub_453660(v C.int) C.int {
	return C.int(bool2int(serverWeaponMaskHas_453660(int32(v))))
}

//export sub_453690
func sub_453690(v C.int) C.int {
	return C.int(bool2int(serverArmorMaskHas_453690(uint32(v))))
}

//export sub_4536B0
func sub_4536B0(p *C.uint32_t) C.int {
	return C.int(gameSettingsWeaponMask4536B0((*server.WeaponAllowanceMask)(unsafe.Pointer(p))))
}

//export sub_453710
func sub_453710() C.int { return C.int(gameSettingsArmorMask453710()) }

//export sub_453B00
func sub_453B00() *C.nox_window { return (*C.nox_window)(layoutServerSpellFilter_453B00().C()) }

//export sub_453B80
func sub_453B80(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(drawServerTabBackground(asWindow(w), asWindowData(d)))
}

//export sub_453F70
func sub_453F70(p *C.nox_cgo_const_void) {
	copy(unsafe.Slice((*byte)(g2ServerMem(serverSpellFilterMaskOffset_6D3984)), 20), unsafe.Slice((*byte)(unsafe.Pointer(p)), 20))
}

//export sub_453F90
func sub_453F90() *C.char { return (*C.char)(g2ServerMem(serverSpellFilterMaskOffset_6D3984)) }

//export sub_453FA0
func sub_453FA0(p unsafe.Pointer, index, set C.int) C.int {
	wordIndex := uint8(int32(index) / 32)
	bit := uint32(1) << (uint32(index) & 31)
	word := (*uint32)(unsafe.Add(p, uintptr(wordIndex)*4))
	if set != 0 {
		*word |= bit
		return C.int(bit)
	}
	*word &^= bit
	return C.int(^bit)
}

//export sub_454040
func sub_454040(p *C.uint32_t) {
	gameSettingsSpellMask454040((*server.SpellAllowanceMask)(unsafe.Pointer(p)))
}

//export sub_4540E0
func sub_4540E0(p *C.nox_cgo_const_void) C.int {
	GetServer().S().Spells.ApplyAllowanceMask((*server.SpellAllowanceMask)(unsafe.Pointer(p)))
	// 00424B97 and 00424BB7 leave the last spell's PE32 record offset in EAX.
	const spellRecordSizePE32 = 0x50
	return C.int((server.SpellsMax - 1) * spellRecordSizePE32)
}

//export sub_453750
func sub_453750() C.int { return C.int(serverFilterCallbacks[serverObjectFilterID]()) }

//export sub_454120
func sub_454120() C.int { return C.int(serverFilterCallbacks[serverSpellFilterID]()) }

//export sub_454000
func sub_454000(p *C.nox_cgo_const_void, index C.int) C.int {
	wordIndex := uint8(int32(index) / 32)
	bit := uint32(1) << (uint32(index) & 31)
	word := *(*uint32)(unsafe.Add(unsafe.Pointer(p), uintptr(wordIndex)*4))
	return C.int(bool2int(word&bit != 0))
}
