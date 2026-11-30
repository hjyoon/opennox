package legacy

/*
#include "cgo_const.h"
#include "game2_server_bridge.h"
*/
import "C"
import "unsafe"

//export sub_4532E0
func sub_4532E0() *C.nox_window { return (*C.nox_window)(layoutServerObjectFilters().C()) }

//export sub_453350
func sub_453350(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(drawServerFilter(asWindow(w), asWindowData(d)))
}

//export sub_4533D0
func sub_4533D0(unused1 *C.nox_window, event C.int, control *C.nox_window, unused2 C.uintptr_t) C.int {
	handleServerObjectFilter(int(event), asWindow(control))
	return 0
}

//export sub_4535E0
func sub_4535E0(p *C.int) *C.int { *g2ServerWord(1045452) = uint32(*p); return p }

//export sub_4535F0
func sub_4535F0(v C.int) C.int { *g2ServerWord(1045456) = uint32(v); return v }

//export sub_453600
func sub_453600() *C.char { return (*C.char)(g2ServerMem(1045452)) }

//export sub_453610
func sub_453610() C.int { return C.int(*g2ServerWord(1045456)) }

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
	return C.int(bool2int(serverEquipmentMaskHas453660(int32(v))))
}

//export sub_453690
func sub_453690(v C.int) C.int {
	return C.int(bool2int(serverArmorMaskHas453690(uint32(v))))
}

//export sub_4536B0
func sub_4536B0(p *C.uint32_t) C.int { return C.int(gameSettingsWeaponMask4536B0((*uint32)(p))) }

//export sub_453710
func sub_453710() C.int { return C.int(gameSettingsEquipmentAllowed453710()) }

//export sub_453B00
func sub_453B00() *C.nox_window {
	w, other, root := serverSharedWindows.spell_names, serverSharedWindows.spell_classes, serverSharedWindows.spell_filter
	if w == nil || other == nil || root == nil {
		return nil
	}
	h := C.int(nox_xxx_guiFontHeightMB_43F320(w.draw_data.font)) + 1
	sub_46AB20(w, C.int(w.width), 15*h+2)
	sub_46AB20(other, C.int(other.width), 15*h+2)
	y := w.off_y + C.intptr_t(h) + 2
	var last *C.nox_window
	for id := 1120; id < 1134; id++ {
		last = g2ServerChild(root, id)
		if last != nil {
			last.off_y = y
		}
		y += C.intptr_t(h)
	}
	return last
}

//export sub_453B80
func sub_453B80(w *C.nox_window, d *C.nox_window_data) C.int {
	if w == nil || d == nil {
		return 0
	}
	return g2ServerDrawBackground(w, d, true)
}

//export sub_453F70
func sub_453F70(p *C.nox_cgo_const_void) {
	copy(unsafe.Slice((*byte)(g2ServerMem(1045488)), 20), unsafe.Slice((*byte)(unsafe.Pointer(p)), 20))
}

//export sub_453F90
func sub_453F90() *C.char { return (*C.char)(g2ServerMem(1045488)) }

//export sub_453FA0
func sub_453FA0(p unsafe.Pointer, index, set C.int) C.int {
	return C.int(setMapRuleSpellBit(p, int32(index), set != 0))
}

//export sub_454040
func sub_454040(p *C.uint32_t) { gameSettingsSpellMask454040((*uint32)(p)) }

//export sub_4540E0
func sub_4540E0(p *C.nox_cgo_const_void) C.int {
	var result C.int
	for i := 1; i < 137; i++ {
		if sub_454000(p, C.int(i)) != 0 {
			result = g2ServerBool(bool(C.nox_xxx_spellEnable_424B90(C.int(i))))
		} else {
			result = g2ServerBool(bool(C.nox_xxx_spellDisable_424BB0(C.int(i))))
		}
	}
	return result
}

//export sub_453750
func sub_453750() C.int { return C.int(serverFilterCallbacks[serverObjectFilterID]()) }

//export sub_454120
func sub_454120() C.int { return C.int(serverFilterCallbacks[serverSpellFilterID]()) }

//export sub_454000
func sub_454000(p *C.nox_cgo_const_void, index C.int) C.int {
	return C.int(bool2int(serverSpellFilterHas(unsafe.Pointer(p), int32(index))))
}
