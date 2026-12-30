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
	return *(**C.nox_playerInfo)(unsafe.Pointer(&worldOwnerStorage.localClientPlayerWord_853BB0))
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
	return C.int(setQuickbarSpellCursor_45DF60(int32(spell), byte(flags)))
}

//export sub_45DFC0
func sub_45DFC0(ability C.int) C.int {
	return C.int(setQuickbarAbilityCursor_45DFC0(int32(ability)))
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
	return C.int(handleQuickbarSlot_45EF50(asWindow(win), int(event), uint32(pos), asPlayerS(g2qPlayer())))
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
	if w := nox_quickbar_button(mainQuickbarData_5A7968(), sb); w != nil {
		setQuickbarSpellTooltip(asWindow(w), *quickbarWordAt(q, 0))
	}
}

//export nox_xxx_quickbarButtonBookWnd_45F450
func nox_xxx_quickbarButtonBookWnd_45F450(unused1 *C.nox_window, event C.uint) C.int {
	return C.int(handleQuickbarBookButton_45F450(uint32(event)))
}

//export sub_45F500
func sub_45F500(slot C.int, data unsafe.Pointer) C.int {
	return C.int(quickbarTargetToggleSelected_45F500(int32(slot), data))
}

//export sub_45F520
func sub_45F520(win *C.nox_window, event C.uint) C.int {
	return C.int(handleQuickbarTargetToggle_45F520(asWindow(win), uint32(event)))
}

//export sub_45F5D0
func sub_45F5D0(win *C.nox_window, unused1 *C.nox_window_data) C.int {
	return C.int(drawQuickbarKey_45F5D0(asWindow(win), nil))
}

//export nox_xxx_quickbarTrapUpDownProc_45F630
func nox_xxx_quickbarTrapUpDownProc_45F630(win *C.nox_window, event C.uint) C.int {
	return C.int(handleQuickbarArrow_45F630(asWindow(win), uint32(event)))
}

//export nox_xxx_quickbarTrapUpDownDraw_45F6F0
func nox_xxx_quickbarTrapUpDownDraw_45F6F0(win *C.nox_window, _ *C.nox_window_data) C.int {
	return C.int(drawQuickbarArrow_45F6F0(asWindow(win), nil))
}

//export nox_xxx_quickbarTrapButtonProc_45F7A0
func nox_xxx_quickbarTrapButtonProc_45F7A0(win *C.nox_window, event, pos C.uint) C.int {
	return C.int(handleQuickbarTrapActivate_45F7A0(asWindow(win), uint32(event), uint32(pos)))
}

//export sub_45F890
func sub_45F890() C.int {
	return C.int(bool2int(quickbarTrapNeedsTarget_45F890()))
}

//export nox_xxx_quickbar_45F8D0
func nox_xxx_quickbar_45F8D0(unused1 *C.nox_window, event C.int, unused2 C.uintptr_t, unused3 C.uintptr_t) C.int {
	return C.int(handleQuickbarFrameEvent_45F8D0(int(event)))
}

//export sub_45F8F0
func sub_45F8F0() C.int { sub_45F900(); return 1 }

//export sub_45F900
func sub_45F900() {
	updateQuickbarDragMode_45F900()
}

//export nox_xxx_quickbarTrapProc_45FB90
func nox_xxx_quickbarTrapProc_45FB90(win *C.nox_window, event C.uint, unused1 C.uintptr_t, unused2 C.uintptr_t) C.int {
	return C.int(handleQuickbarTrapConstruct(asWindow(win), uint32(event)))
}

//export nox_xxx_quickbarDrawFn_460000
func nox_xxx_quickbarDrawFn_460000(unused1 *C.nox_window, unused2 *C.nox_window_data) C.int {
	return C.int(advanceTrapQuickbarSlide_460000(nil, nil))
}

//export nox_xxx_quickBarInitWindow_4601F0
func nox_xxx_quickBarInitWindow_4601F0(data unsafe.Pointer, x, y, count, spacing C.int, proc, draw unsafe.Pointer) C.int {
	return C.int(newQuickbarRowWindow_4601F0(data, int32(x), int32(y), int32(count), int32(spacing),
		quickbarWindowCallbacks{event: proc, draw: draw}, nil, nil))
}

//export sub_4602F0
func sub_4602F0() unsafe.Pointer { return ClearQuickbarSlots_4602F0() }

//export sub_460380
func sub_460380() unsafe.Pointer {
	return ClearQuickbarAndAbilityLevels_460380()
}

//export nox_client_trapSetNext_4603A0
func nox_client_trapSetNext_4603A0() {
	quickbarTrapNext()
}

//export nox_client_trapSetPrev_4603F0
func nox_client_trapSetPrev_4603F0() {
	quickbarTrapPrev()
}

//export nox_client_trapSetSelect_4604B0
func nox_client_trapSetSelect_4604B0(index C.int) C.int {
	return C.int(setQuickbarTrapRow(int32(index)))
}

//export sub_4604E0
func sub_4604E0() C.int { return C.int(memmap.Uint8(0x5D4594, trapQuickbarSelectedRowOffset_6D43E0)) }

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
	MarkSpellTargetInversion_460630()
}

//export nox_xxx_guiSpell_460650
func nox_xxx_guiSpell_460650() C.int {
	return C.int(memmap.Uint32(0x5D4594, quickbarSpellTargetingOffset_6D430C))
}

//export sub_460660
func sub_460660() C.int {
	return C.int(bool2int(cancelQuickbarInputDrag()))
}

//export nox_xxx_quickBarClose_4606B0
func nox_xxx_quickBarClose_4606B0() C.int { return C.int(closeQuickbar()) }

//export sub_461010
func sub_461010() {
	closeTrapQuickbar_461010()
}

//export sub_461060
func sub_461060() {
	toggleTrapQuickbar_461060()
}

//export sub_460920
func sub_460920() {
	Nox_xxx_quickBarToggle_460920()
}

//export sub_460940
func sub_460940(_ unsafe.Pointer) C.int {
	return C.int(transferSavedQuickbarContent_460940(cryptfile.Global()))
}

//export sub_460A10
func sub_460A10(data unsafe.Pointer, rows, slots C.int, kind C.char) C.int {
	return C.int(transferSavedQuickbarRows_460A10(cryptfile.Global(), data, int32(rows), int32(slots), byte(kind)))
}

//export sub_460B90
func sub_460B90(show C.int) C.int {
	setQuickbarVisible_460B90(show != 0)
	return 1
}
