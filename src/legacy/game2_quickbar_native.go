package legacy

/*
#include <math.h>
#include "audio_ambient_native_45a9b0.h"
#include <stdio.h>
#include <time.h>
#include "client/audio/ail/compat_mss.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "quest_preview_44e110.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__drawable__drawable.h"
#include "common__system__settings.h"
#include "common__system__team.h"
#include "client__gui__gadgets__listbox.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__gui_ctf.h"
#include "client__gui__guibook.h"
#include "client__gui__guibrief.h"
#include "client__gui__guicon.h"
#include "client__gui__guisave.h"
#include "client__gui__guispell.h"
#include "client__gui__servopts__access.h"
#include "client__gui__servopts__general.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__servopts__playrlst.h"
#include "client__gui__window.h"
#include "client__shell__mainmenu.h"
#include "common__gamemech__pausefx.h"
#include "common__net_list.h"
#include "common__strman.h"
#include "common__crypt.h"
#include "operators.h"
#include "client__audio__audevent.h"
#include "client__video__draw_common.h"
#include "client__system__ctrlevnt.h"
#include "common__magic__speltree.h"
#include "input_common.h"
#include <string.h>
#include "game2_quickbar_native.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

// The C fixtures share the same control slots as the callbacks.
var quickbarControls = (*C.nox_quickbar_controls_t)(unsafe.Pointer(quickbarControlStorage))

//export nox_quickbar_controls_storage
func nox_quickbar_controls_storage() *C.nox_quickbar_controls_t { return quickbarControls }

// C retains registry addresses across calls. The native storage lives for the process.
var quickbarWindowSets = (*[8]C.nox_quickbar_window_set)(unsafe.Pointer(quickbarWindowStorage))

var (
	_ [C.sizeof_nox_quickbar_controls_t - unsafe.Sizeof(quickbarControlState{})]struct{}
	_ [unsafe.Sizeof(quickbarControlState{}) - C.sizeof_nox_quickbar_controls_t]struct{}
	_ [C.sizeof_nox_quickbar_window_set - unsafe.Sizeof(quickbarWindowSet{})]struct{}
	_ [unsafe.Sizeof(quickbarWindowSet{}) - C.sizeof_nox_quickbar_window_set]struct{}
	_ [unsafe.Offsetof(C.nox_quickbar_controls_t{}.expanded) - unsafe.Offsetof(quickbarControlState{}.expanded)]struct{}
	_ [unsafe.Offsetof(quickbarControlState{}.expanded) - unsafe.Offsetof(C.nox_quickbar_controls_t{}.expanded)]struct{}
)

//export nox_quickbar_window_storage
func nox_quickbar_window_storage() *C.nox_quickbar_window_set {
	return &quickbarWindowSets[0]
}

func g2qDestroy(w *C.nox_window) int32 {
	return destroyQuickbarWindow(asWindow(w))
}
func g2qHidden(w *C.nox_window, hidden int32) int32 { return setQuickbarHidden(asWindow(w), hidden) }

func g2qStyle(w *C.nox_window, on int32) int32 {
	return quickbarIconStyle(asWindow(w), on)
}
func g2qRow(p unsafe.Pointer) unsafe.Pointer { return unsafe.Pointer(nox_quickbar_selected_row(p)) }
func g2qPlayer() *C.nox_playerInfo {
	return *(**C.nox_playerInfo)(unsafe.Pointer(&worldOwnerStorage.local_player_word))
}

// Keep window pointers in the eight native registry entries and match nil keys
// in the same order as any other key.
func g2qWindows(data unsafe.Pointer, create bool) *C.nox_quickbar_window_set {
	return (*C.nox_quickbar_window_set)(unsafe.Pointer(quickbarWindowsFor(data, create)))
}

//export nox_quickbar_root
func nox_quickbar_root(data unsafe.Pointer) *C.nox_window {
	if p := g2qWindows(data, false); p != nil {
		return p.root
	}
	return nil
}

//export nox_quickbar_button
func nox_quickbar_button(data unsafe.Pointer, index C.int) *C.nox_window {
	if p := g2qWindows(data, false); p != nil && index >= 0 && index < 5 {
		return p.buttons[index]
	}
	return nil
}

//export nox_quickbar_nugget
func nox_quickbar_nugget(data unsafe.Pointer, index C.int) *C.nox_window {
	if p := g2qWindows(data, false); p != nil && index >= 0 && index < 5 {
		return p.nuggets[index]
	}
	return nil
}

//export nox_quickbar_nugget_child
func nox_quickbar_nugget_child(data unsafe.Pointer, index C.int) *C.nox_window {
	if p := g2qWindows(data, false); p != nil && index >= 0 && index < 5 {
		return p.nugget_children[index]
	}
	return nil
}

//export nox_quickbar_set_nugget
func nox_quickbar_set_nugget(data unsafe.Pointer, index C.int, win *C.nox_window) {
	if p := g2qWindows(data, true); p != nil && index >= 0 && index < 5 {
		p.nuggets[index] = win
	}
}

//export nox_quickbar_set_nugget_child
func nox_quickbar_set_nugget_child(data unsafe.Pointer, index C.int, win *C.nox_window) {
	if p := g2qWindows(data, true); p != nil && index >= 0 && index < 5 {
		p.nugget_children[index] = win
	}
}

//export nox_quickbar_data_for_window
func nox_quickbar_data_for_window(win *C.nox_window) unsafe.Pointer {
	return quickbarDataForWindow(asWindow(win))
}

//export nox_quickbar_windows_clear
func nox_quickbar_windows_clear(data unsafe.Pointer) {
	if p := g2qWindows(data, false); p != nil {
		*p = C.nox_quickbar_window_set{}
	}
}

//export nox_quickbar_windows_destroy_all
func nox_quickbar_windows_destroy_all() {
	destroyQuickbarWindows()
}

//export nox_xxx_book_45DBE0
func nox_xxx_book_45DBE0(kind C.uintptr_t, spell, slot C.int) C.uintptr_t {
	return C.uintptr_t(quickbarInsertBook45DBE0(uintptr(kind), int32(spell), int32(slot)))
}

//export nox_xxx_spellKeyPackSetSpell_45DC40
func nox_xxx_spellKeyPackSetSpell_45DC40(data unsafe.Pointer, spell, slot C.int) {
	quickbarSetSpell45DC40(data, int32(spell), int32(slot))
}

//export nox_xxx_bookSpellDrop_45DCA0
func nox_xxx_bookSpellDrop_45DCA0(spell C.int, flags C.char, x, y C.int, source unsafe.Pointer) C.int {
	return C.int(quickbarDropSpell(int32(spell), byte(flags), int32(x), int32(y), source))
}

//export nox_xxx_updateSpellIcons_45DDF0
func nox_xxx_updateSpellIcons_45DDF0(data unsafe.Pointer) C.int {
	return C.int(updateQuickbarIcons(data))
}

//export nox_xxx_updateSpellIconDir_45DE10
func nox_xxx_updateSpellIconDir_45DE10(index C.int, data unsafe.Pointer) C.int {
	return C.int(updateQuickbarIcon(int32(index), data))
}

//export nox_xxx_spellBoxPointToWnd_45DE60
func nox_xxx_spellBoxPointToWnd_45DE60(data unsafe.Pointer, x, y C.int) C.int {
	return C.int(quickbarSlotAtPoint(data, int32(x), int32(y)))
}

//export nox_xxx_guiSpellSetCursor_45DF60
func nox_xxx_guiSpellSetCursor_45DF60(spell C.int, flags C.char) C.int {
	return C.int(setQuickbarSpellCursor(int32(spell), byte(flags)))
}

//export sub_45DFC0
func sub_45DFC0(ability C.int) C.int {
	return C.int(setQuickbarAbilityCursor(int32(ability)))
}

//export nox_xxx_clientUpdateButtonRow_45E110
func nox_xxx_clientUpdateButtonRow_45E110(index C.int) C.int {
	return C.int(setQuickbarRow(int32(index)))
}

//export nox_xxx_buttonsGetSelectedRow_45E180
func nox_xxx_buttonsGetSelectedRow_45E180() C.int {
	return C.int(quickbarRow())
}

//export nox_xxx_quickbarButtonBookDraw_45EF30
func nox_xxx_quickbarButtonBookDraw_45EF30() C.int { return 1 }

//export sub_45EF40
func sub_45EF40() C.int { return 0 }

//export nox_xxx_quickBarWnd_45EF50
func nox_xxx_quickBarWnd_45EF50(win *C.nox_window, event C.int, pos C.uint) C.int {
	return C.int(handleQuickbarSlot(asWindow(win), int(event), uint32(pos)))
}

//export nox_xxx_clientSwapQuickbarKeys_45F300
func nox_xxx_clientSwapQuickbarKeys_45F300(data unsafe.Pointer, a, b C.int) {
	swapQuickbarSlots(data, int32(a), int32(b))
}

//export sub_45F390
func sub_45F390(a, b unsafe.Pointer, sa, sb C.int) {
	p, q := unsafe.Add(a, uintptr(8*sa)), unsafe.Add(b, uintptr(8*sb))
	tmp := *(*[8]byte)(q)
	*(*[8]byte)(q) = *(*[8]byte)(p)
	*(*[8]byte)(p) = tmp
	if w := nox_quickbar_button(g2qMain(), sb); w != nil {
		g2qTooltip(asWindow(w), *g2qW(q, 0))
	}
}

//export nox_xxx_quickbarButtonBookWnd_45F450
func nox_xxx_quickbarButtonBookWnd_45F450(unused1 *C.nox_window, event C.uint) C.int {
	if event >= 5 {
		if event <= 6 {
			return 1
		}
		if event == 7 {
			C.nox_client_toggleSpellbook_45AC70()
			return 1
		}
	}
	return 0
}

//export sub_45F500
func sub_45F500(slot C.int, data unsafe.Pointer) C.int {
	if w := nox_quickbar_nugget(data, slot); w != nil {
		return C.int((w.draw_data.field_0 >> 1) & 1)
	}
	return 0
}

//export sub_45F520
func sub_45F520(win *C.nox_window, event C.uint) C.int {
	if win == nil {
		return 0
	}
	ri, slot := uint32(win.field_92)>>16, uint32(win.field_92)&0xffff
	if ri >= 5 || slot >= 5 {
		return 0
	}
	data := g2qExpanded(int(ri))
	row := g2qRow(data)
	if row == nil {
		return 0
	}
	entry := unsafe.Add(row, uintptr(8*slot))
	spell := *g2qW(entry, 0)
	if spell == 0 {
		return 0
	}
	if event != 5 {
		if event > 5 && event <= 7 {
			return 1
		}
		return 0
	}
	if g2qFlags(spell, 0x200400) != 0 {
		g2qSound(925, 100)
	} else {
		*g2qB(entry, 4) ^= 1
		nox_xxx_updateSpellIconDir_45DE10(C.int(slot), data)
		g2qSound(921, 100)
	}
	return 1
}

//export sub_45F5D0
func sub_45F5D0(win *C.nox_window, unused1 *C.nox_window_data) C.int {
	if win == nil {
		return 0
	}
	var x, y C.uint
	nox_client_wndGetPosition_46AA60(win, &x, &y)
	if text := C.sub_42E8E0(C.int(win.field_92+28), 1); text != nil {
		nox_xxx_drawSetTextColor_434390(int32(renderPalette.white))
		nox_xxx_drawString_43F6E0(quickbarControls.font, (*C.wchar2_t)(unsafe.Pointer(text)), int32(x), int32(y))
	}
	return 1
}

//export nox_xxx_quickbarTrapUpDownProc_45F630
func nox_xxx_quickbarTrapUpDownProc_45F630(win *C.nox_window, event C.uint) C.int {
	if win == nil {
		return 0
	}
	control := uint32(win.field_92)
	if C.nox_client_localPlayerHasFlags30(2) == 0 && C.sub_4AE3D0() == 0 {
		if event == 5 {
			if control <= 2 && quickbarControls.left != nil {
				quickbarControls.left.draw_data.bg_image = nil
			}
			switch control {
			case 0:
				nox_client_spellSetPrev_460540()
			case 1:
				nox_client_spellSetNext_4604F0()
			case 2:
				sub_460920()
			case 3:
				nox_client_trapSetPrev_4603F0()
			case 4:
				nox_client_trapSetNext_4603A0()
			}
			*memmap.PtrUint32(0x5D4594, 1049700) = 2
			*memmap.PtrUint32(0x5D4594, 1049704) = control
		} else if event <= 5 || event > 7 {
			return 0
		}
	}
	return 1
}

//export nox_xxx_quickbarTrapUpDownDraw_45F6F0
func nox_xxx_quickbarTrapUpDownDraw_45F6F0(win *C.nox_window, data *C.nox_window_data) C.int {
	if win == nil {
		return 0
	}
	if data == nil {
		data = &win.draw_data
	}
	var x, y C.uint
	nox_client_wndGetPosition_46AA60(win, &x, &y)
	dx, dy := C.int(int32(x)+int32(data.img_px)), C.int(int32(y)+int32(data.img_py))
	if memmap.Int32(0x5D4594, 1049700) <= 0 || memmap.Int32(0x5D4594, 1049704) != int32(win.field_92) {
		if data.bg_image != nil {
			nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(data.bg_image), int32(dx), int32(dy))
		}
	} else {
		if data.hl_image != nil {
			nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(data.hl_image), int32(dx), int32(dy))
		}
		p := memmap.PtrUint32(0x5D4594, 1049700)
		*p--
		if *p == 0 && memmap.Uint32(0x5D4594, 1049704) <= 2 && quickbarControls.left != nil {
			quickbarControls.left.draw_data.bg_image = quickbarControls.left.draw_data.hl_image
		}
	}
	g2qStyle(quickbarControls.book_button, int32(C.sub_45CFC0()))
	return 1
}

//export nox_xxx_quickbarTrapButtonProc_45F7A0
func nox_xxx_quickbarTrapButtonProc_45F7A0(win *C.nox_window, event, pos C.uint) C.int {
	if win == nil {
		return 0
	}
	if event < 5 {
		g2qStyle(quickbarControls.right, 0)
		return 0
	}
	if event <= 6 {
		return 1
	}
	if event != 7 {
		g2qStyle(quickbarControls.right, 0)
		return 0
	}
	if memmap.Uint32(0x5D4594, 1047928) != 0 {
		if !bool(nox_xxx_wndPointInWnd_46AAB0(win, C.int(uint16(pos)), C.int(uint32(pos)>>16))) {
			nox_client_buildTrap_45E040()
		}
		nox_xxx_wndClearCaptureMain_46ADE0(win)
		quickbarControls.dragged_slot = nil
		*memmap.PtrUint32(0x5D4594, 1047928) = 0
		return 1
	}
	g2qStyle(quickbarControls.right, 1)
	player := g2qPlayer()
	if player == nil {
		return 1
	}
	if game2PlayerClass(player) == 1 && sub_45F890() != 0 {
		nox_xxx_wndSetCaptureMain_46ADC0(win)
		quickbarControls.dragged_slot = win
		*memmap.PtrUint32(0x5D4594, 1047928) = 1
	} else {
		nox_client_buildTrap_45E040()
	}
	return 1
}

//export sub_45F890
func sub_45F890() C.int {
	row := unsafe.Pointer(nox_quickbar_trap_selected_row())
	if row == nil {
		return 0
	}
	for i := 0; i < 3; i++ {
		spell := *g2qW(row, uintptr(i*8))
		if spell != 0 && uint32(C.nox_xxx_spellFlags_424A70(C.int(spell)))&8 == 8 {
			return 1
		}
	}
	return 0
}

//export nox_xxx_quickbar_45F8D0
func nox_xxx_quickbar_45F8D0(unused1 *C.nox_window, event C.int, unused2 C.uintptr_t, unused3 C.uintptr_t) C.int {
	if event != 8 && event != 12 && event != 16 {
		return 1
	}
	return 0
}

//export sub_45F8F0
func sub_45F8F0() C.int { sub_45F900(); return 1 }

//export sub_45F900
func sub_45F900() {
	data := g2qMain()
	if data == nil {
		return
	}
	sequence := uint32(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	old := memmap.Uint32(0x5D4594, 1049492)
	if quickbarControls.expanded != 0 {
		if old == sequence {
			return
		}
		quickbarControls.expanded = 0
	} else {
		if old != sequence {
			return
		}
		quickbarControls.expanded = 1
	}
	row := g2qRow(data)
	if row == nil {
		return
	}
	for i := 0; i < 5; i++ {
		spell := *g2qW(row, uintptr(8*i))
		if spell != 0 && g2qFlags(spell, 0x200400) == 0 {
			*g2qB(row, uintptr(8*i+4)) ^= 1
			nox_xxx_updateSpellIconDir_45DE10(C.int(i), data)
		}
	}
	nox_xxx_updateSpellIcons_45DDF0(data)
	g2qSound(921, 100)
}

//export nox_xxx_quickbarTrapProc_45FB90
func nox_xxx_quickbarTrapProc_45FB90(win *C.nox_window, event C.uint, unused1 C.uintptr_t, unused2 C.uintptr_t) C.int {
	if event >= 5 {
		if event <= 6 {
			return 1
		}
		if event == 7 {
			if win != nil && C.int(wndIsShown_nox_xxx_wndIsShown_46ACC0(win)) == 0 {
				sub_461060()
			}
			return 1
		}
	}
	return 0
}

//export nox_xxx_quickbarDrawFn_460000
func nox_xxx_quickbarDrawFn_460000(unused1 *C.nox_window, unused2 *C.nox_window_data) C.int {
	win := quickbarControls.right
	if win == nil {
		return 0
	}
	y := int32(win.off_y)
	delta := y - int32(legacyWords.dword_5d4594_1049536)
	if delta >= 0 {
		if delta <= 0 {
			if uint32(legacyWords.dword_5d4594_1049536) > uint32(clientDisplayStorage.height) {
				sub_460070()
				legacyWords.dword_5d4594_1049536 = C.uint32_t(clientDisplayStorage.height - 74)
			}
		} else {
			nox_window_setPos_46A9B0(win, int32(win.off_x), int32(y-1))
		}
	} else {
		nox_window_setPos_46A9B0(win, int32(win.off_x), int32(y+1))
	}
	return 1
}

//export nox_xxx_quickBarInitWindow_4601F0
func nox_xxx_quickBarInitWindow_4601F0(data unsafe.Pointer, x, y, count, spacing C.int, proc, draw unsafe.Pointer) C.int {
	set := g2qWindows(data, true)
	if data == nil || set == nil || count < 0 || count > 5 {
		return 0
	}
	set.root = nox_window_new(nil, 1224, x-10, y-15, 199, 59, nil)
	if set.root == nil {
		nox_quickbar_windows_clear(data)
		return 0
	}
	nox_xxx_wndSetIcon_46AE60(set.root, loadImageHandle("QuickBarBase"))
	nox_xxx_wndSetOffsetMB_46AE40(set.root, -61, -18)
	nox_xxx_wndSetWindowProc_46B300(set.root, unsafe.Pointer(C.nox_xxx_quickbar_45F8D0))
	bx := spacing + 10
	for i := C.int(0); i < count; i++ {
		set.buttons[i] = nox_window_new(set.root, 1032, bx, 15, 34, 34, nil)
		if set.buttons[i] == nil {
			return 0
		}
		registerQuickbarDragCleanup(set.buttons[i])
		nox_window_set_all_funcs(set.buttons[i], proc, draw, nil)
		if unsafe.Sizeof(uintptr(0)) == 4 {
			*(*unsafe.Pointer)(unsafe.Add(data, uintptr(212+4*i))) = unsafe.Pointer(set.buttons[i])
			set.buttons[i].field_92 = C.uint(uintptr(data))
		}
		bx += C.int(memmap.Uint32(0x587000, 133488+uintptr(4*i)))
	}
	if unsafe.Sizeof(uintptr(0)) == 4 {
		*(*unsafe.Pointer)(unsafe.Add(data, 208)) = unsafe.Pointer(set.root)
		g2qMirror(data)
	}
	return C.int(*g2qB(data, 200))
}

//export sub_4602F0
func sub_4602F0() unsafe.Pointer { return clearQuickbarForSaveLoad() }

//export sub_460380
func sub_460380() unsafe.Pointer {
	return resetQuickbarCooldowns()
}

//export nox_client_trapSetNext_4603A0
func nox_client_trapSetNext_4603A0() {
	p := memmap.PtrUint8(0x5D4594, 1048140)
	if *p == 2 {
		*p = 0
	} else {
		*p++
	}
	g2qTrapMirror()
	g2qSound(798, 100)
}

//export nox_client_trapSetPrev_4603F0
func nox_client_trapSetPrev_4603F0() {
	p := memmap.PtrUint8(0x5D4594, 1048140)
	if *p != 0 {
		*p--
	} else {
		*p = 2
	}
	g2qTrapMirror()
	g2qSound(798, 100)
}

//export nox_client_trapSetSelect_4604B0
func nox_client_trapSetSelect_4604B0(index C.int) C.int {
	return C.int(setQuickbarTrapRow(int32(index)))
}

//export sub_4604E0
func sub_4604E0() C.int { return C.int(memmap.Uint8(0x5D4594, 1048140)) }

//export nox_client_spellSetNext_4604F0
func nox_client_spellSetNext_4604F0() C.int {
	return C.int(stepQuickbarRow(1))
}

//export nox_client_spellSetPrev_460540
func nox_client_spellSetPrev_460540() C.int {
	return C.int(stepQuickbarRow(-1))
}

//export nox_client_spellSetSelect_460590
func nox_client_spellSetSelect_460590() {
	Nox_client_spellSetSelect_460590()
}

//export sub_460630
func sub_460630() {
	Sub_460630()
}

//export nox_xxx_guiSpell_460650
func nox_xxx_guiSpell_460650() C.int { return C.int(memmap.Uint32(0x5D4594, 1047928)) }

func registerQuickbarDragCleanup(win *nox_window) {
	asWindow(win).AddCleanup(func() {
		if quickbarControls.dragged_slot == win {
			clearQuickbarDragState()
		}
	})
}

//export sub_460660
func sub_460660() C.int {
	return C.int(bool2int(cancelQuickbarInputDrag()))
}

//export nox_xxx_quickBarClose_4606B0
func nox_xxx_quickBarClose_4606B0() C.int { return C.int(closeQuickbar()) }

//export sub_461010
func sub_461010() {
	closeTrapQuickbar()
}

//export sub_461060
func sub_461060() {
	toggleTrapQuickbar()
}

//export sub_460920
func sub_460920() {
	Nox_xxx_quickBarToggle_460920()
}

//export sub_460940
func sub_460940(_ unsafe.Pointer) C.int {
	return C.int(saveQuickbarContent(cryptfile.Global()))
}

//export sub_460A10
func sub_460A10(data unsafe.Pointer, rows, slots C.int, kind C.char) C.int {
	return C.int(saveQuickbarRows(cryptfile.Global(), data, int32(rows), int32(slots), byte(kind)))
}

//export sub_460B90
func sub_460B90(show C.int) C.int {
	setQuickbarVisible(show != 0)
	return 1
}
