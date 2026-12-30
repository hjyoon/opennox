package legacy

/*
#include "cgo_const.h"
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
int nox_client_getBriefDuration(void);
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

var briefingState = (*C.nox_briefing_state_t)(unsafe.Pointer(briefingStorage))

var (
	// The C entry exposes the shared prefix through dialog_enabled.
	_ [unsafe.Offsetof(briefingStateNative{}.textSlot)]byte             = [C.sizeof_nox_briefing_state_t]byte{}
	_ [unsafe.Offsetof(briefingStateNative{}.outer)]byte                = [unsafe.Offsetof(C.nox_briefing_state_t{}.outer)]byte{}
	_ [unsafe.Offsetof(briefingStateNative{}.panel)]byte                = [unsafe.Offsetof(C.nox_briefing_state_t{}.panel)]byte{}
	_ [unsafe.Offsetof(briefingStateNative{}.previewFont)]byte          = [unsafe.Offsetof(C.nox_briefing_state_t{}.preview_font)]byte{}
	_ [unsafe.Offsetof(briefingStateNative{}.dialogPath)]byte           = [unsafe.Offsetof(C.nox_briefing_state_t{}.dialog_path)]byte{}
	_ [unsafe.Offsetof(briefingStateNative{}.mode)]byte                 = [unsafe.Offsetof(C.nox_briefing_state_t{}.mode)]byte{}
	_ [unsafe.Offsetof(briefingStateNative{}.readyForDialogEnd)]byte    = [unsafe.Offsetof(C.nox_briefing_state_t{}.ready_for_dialog_end)]byte{}
	_ [unsafe.Offsetof(briefingStateNative{}.active)]byte               = [unsafe.Offsetof(C.nox_briefing_state_t{}.active)]byte{}
	_ [unsafe.Offsetof(briefingStateNative{}.dialogEnabled_5A4FE0)]byte = [unsafe.Offsetof(C.nox_briefing_state_t{}.dialog_enabled)]byte{}
)

//export nox_briefing_storage
func nox_briefing_storage() *C.nox_briefing_state_t { return briefingState }

func g2bThing(id C.int) *C.nox_thing {
	if h := game2BriefingTestHooks; h != nil && h.Thing != nil {
		return (*C.nox_thing)(h.Thing(int32(id)))
	}
	return C.nox_get_thing(id)
}
func g2bDelete(p unsafe.Pointer) int32 {
	if h := game2BriefingTestHooks; h != nil && h.DeleteSprite != nil {
		return h.DeleteSprite(p)
	}
	return int32(C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(p)))
}

//export sub_44D040
func sub_44D040(typeIndex C.int) C.int {
	objectType := (*client.ObjectType)(unsafe.Pointer(g2bThing(typeIndex)))
	return C.int(bool2int(isImmobileMapObjectType_44D040(objectType)))
}

//export sub_44D060
func sub_44D060(typeIndex C.int) C.int {
	objectType := (*client.ObjectType)(unsafe.Pointer(g2bThing(typeIndex)))
	return C.int(bool2int(isImmobileObeliskType_44D060(objectType)))
}

//export sub_44D090
func sub_44D090(typeIndex C.int) C.int {
	objectType := (*client.ObjectType)(unsafe.Pointer(g2bThing(typeIndex)))
	return C.int(bool2int(isClientMapObjectType_44D090(objectType)))
}

//export sub_44D960
func sub_44D960() { DisableDialogAudio_44D960() }

//export sub_44D970
func sub_44D970() C.int { return C.int(enableDialogAudio_44D970()) }

//export sub_44D990
func sub_44D990() C.int { return C.int(DialogAudioEnabled_44D990()) }

//export sub_44E110
func sub_44E110() *C.uint32_t { return nox_client_questPreview_native_44E110() }

//export nox_xxx_playGMCAPsmth_44E3E0
func nox_xxx_playGMCAPsmth_44E3E0() C.int {
	return C.int(startBriefingDialog_44E3E0())
}

//export sub_44E560
func sub_44E560() *C.nox_window {
	return (*C.nox_window)(CreateBriefingWindow_44E560())
}

//export nox_client_wndQuestBriefProc_44E630
func nox_client_wndQuestBriefProc_44E630(unused1 *C.nox_window, event C.int, unused2 C.uintptr_t, unused3 C.uintptr_t) C.int {
	return C.int(handleBriefingInput_44E630(int(event)))
}

//export nox_xxx_wndProc_44E6E0
func nox_xxx_wndProc_44E6E0(unused1 *C.nox_window, event C.int, unused2 C.uintptr_t, unused3 C.uintptr_t) C.uintptr_t {
	return C.uintptr_t(acceptBriefingWindowFocus_44E6E0(int(event)))
}

//export sub_44E6F0
func sub_44E6F0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawClientBriefing_44E6F0(asWindow(win), asWindowData(draw)))
}

//export sub_44E8B0
func sub_44E8B0() C.double {
	if briefingStorage.mode == BriefingModeCredits {
		return 1
	}
	return 0
}

//export sub_44E8D0
func sub_44E8D0(unused1 *C.nox_window, unused2 *C.nox_window_data) C.int { return 1 }

//export nox_client_lockScreenBriefing_450160
func nox_client_lockScreenBriefing_450160(screen, mode C.int, flags C.char) C.int {
	return C.int(lockClientBriefing_450160(int32(screen), int32(mode), byte(flags)))
}

//export sub_4505E0
func sub_4505E0() C.int {
	return C.int(closeClientBriefingScreen(func(drawable *client.Drawable) int32 {
		return g2bDelete(drawable.C())
	}))
}

//export sub_450750
func sub_450750() C.uchar { return C.uchar(memmap.Uint8(0x5D4594, CampaignSaveStageOffset_69F4A8)) }

//export sub_450760
func sub_450760(value C.char) C.char {
	*memmap.PtrUint8(0x5D4594, CampaignSaveStageOffset_69F4A8) = byte(value)
	return value
}

//export sub_450960
func sub_450960(a, b *C.nox_cgo_const_void) C.int {
	return C.int(questWinCompareRows450960((*questWinRowBytes450770)(unsafe.Pointer(a)), (*questWinRowBytes450770)(unsafe.Pointer(b))))
}

//export sub_450AD0
func sub_450AD0(image *C.nox_video_bag_image_t) *C.nox_video_bag_image_t {
	return (*C.nox_video_bag_image_t)(setQuestBriefingImage_450AD0(unsafe.Pointer(image)))
}

//export sub_450AF0
func sub_450AF0(text *C.wchar2_t) *C.wchar2_t {
	*memmap.PtrPtr(0x5D4594, questBriefingTextOffset_69F964) = unsafe.Pointer(text)
	return text
}

//export nox_gui_setQuestStage_450B00
func nox_gui_setQuestStage_450B00(value C.int) {
	*memmap.PtrUint32(0x5D4594, questBriefingStageOffset_69F968) = uint32(value)
}

//export nox_gui_getQuestStage_450B10
func nox_gui_getQuestStage_450B10() C.int {
	return C.int(memmap.Uint32(0x5D4594, questBriefingStageOffset_69F968))
}

func init() {
	briefingWindowCallbacks.focus = unsafe.Pointer(C.nox_xxx_wndProc_44E6E0)
	briefingWindowCallbacks.input = unsafe.Pointer(C.nox_client_wndQuestBriefProc_44E630)
	briefingWindowCallbacks.draw = unsafe.Pointer(C.sub_44E6F0)
	briefingWindowCallbacks.drawDone = unsafe.Pointer(C.sub_44E8D0)
}
