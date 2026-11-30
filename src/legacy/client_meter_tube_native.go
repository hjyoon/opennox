package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guimeter.h"

*/
import "C"

import (
	"strconv"
	"unsafe"

	"github.com/opennox/libs/player"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

const clientMeterSource = `C:\NoxPost\src\Client\Gui\guimeter.c`

func meterRootNative() *nox_window { return (*nox_window)(clientMeterRoot.C()) }

var clientMeterRecords = (*[7]C.nox_window_yyy)(unsafe.Pointer(clientTubeMeters))

type clientMeterState struct {
	font                              unsafe.Pointer
	barsVisible, iconPhase, iconTicks C.uint32_t
	poisoned                          C.uint32_t
	healthColor, healthShadow         C.uint32_t
	bluePotion, curePotion            C.uint32_t
	apple, meat                       C.uint32_t
}

var meterState = (*clientMeterState)(unsafe.Pointer(clientTubeState))

var (
	_ [unsafe.Sizeof(clientMeterState{})]byte = [unsafe.Sizeof(clientTubeStorage{})]byte{}
	_ [C.sizeof_nox_window_yyy]byte           = [unsafe.Sizeof(clientTubeRecord{})]byte{}
)

//export nox_client_meter_visible_storage
func nox_client_meter_visible_storage() *C.uint32_t { return &meterState.barsVisible }

func clientMeterString(key string, line int32) *wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(key), nil, internCStr(clientMeterSource), line)
}

//export nox_client_guiHealthManaState
func nox_client_guiHealthManaState(index C.int, state *C.nox_client_gui_health_mana_state) C.int {
	root := meterRootNative()
	if state == nil || root == nil || index < 0 || index >= 2 {
		return 0
	}
	meter := &clientMeterRecords[index]
	if meter.win == nil {
		return 0
	}
	state.current, state.maximum = meter.field_1, meter.field_2
	state.primary_color, state.secondary_color = meter.color_1, meter.color_2
	state.poisoned = C.int(bool2int(meterState.poisoned != 0))
	state.meter_x, state.meter_y = meterWindowPosition(meter.win)
	state.root_x, state.root_y = meterWindowPosition(root)
	state.poison_tube_ready = C.int(bool2int(clientPoisonTube != nil))
	return 1
}

//export sub_4710B0
func sub_4710B0() C.int {
	current := sub_4615C0()
	if current == nil {
		nox_xxx_cursorSetTooltip_4776B0(clientMeterString("ToolTipCurWeapon", 881))
		return 1
	}
	text := (*wchar2_t)(memmap.PtrOff(0x5D4594, 1091968))
	nox_wcscpy(text, nox_xxx_clientAskInfoMb_4BF050(current))
	if current.flags29&0xc != 0 {
		quiverType := memmap.PtrUint32(0x5D4594, 1096292)
		if *quiverType == 0 {
			*quiverType = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Quiver")))
		}
		if quiver := sub_461600(C.int(*quiverType)); quiver != nil {
			nox_wcscat(text, internWStr("\n"))
			nox_wcscat(text, nox_xxx_clientAskInfoMb_4BF050(quiver))
		}
	}
	nox_xxx_cursorSetTooltip_4776B0(text)
	return 1
}

func configureClientMeterWindow(win *nox_window, index int, procedure, draw unsafe.Pointer, label string, line int32) {
	if win == nil {
		return
	}
	nox_window_set_all_funcs(win, procedure, draw, nil)
	if label != "" {
		nox_xxx_wndWddSetTooltip_46B000(&win.draw_data, clientMeterString(label, line))
	}
	*(*uintptr)(unsafe.Pointer(&win.widget_data)) = uintptr(index)
}

func clientMeterWindow(parent *nox_window, flags, x, y, w, h C.int, index int,
	procedure, draw unsafe.Pointer, label string, line int32) *nox_window {
	win := nox_window_new(parent, flags, x, y, w, h, nil)
	configureClientMeterWindow(win, index, procedure, draw, label, line)
	return win
}

//export sub_471160
func sub_471160(parent *C.nox_window, x, y, w, h C.int) C.int {
	charges := &clientMeterRecords[5]
	icon := &clientMeterRecords[6]
	storeWindowReference(&charges.win, nox_window_new(parent, 1032, x, y, w, h, nil))
	storeWindowReference(&icon.win, nox_window_new(parent, 1032, x-17, y-15, 15, 15, nil))
	configureClientMeterWindow(charges.win, 5, nil, C.sub_471250, "ToolTipCharges", 921)
	configureClientMeterWindow(icon.win, 6, nil, C.sub_471450, "ToolTipCharges", 925)
	return C.int(bool2int(charges.win != nil))
}

func clientMeterBottle(root *nox_window, x C.int, index int, label string, line int32) {
	clientMeterWindow(root, 8, x, 166, 28, 30, index,
		C.nox_xxx_guiBottleSlotProc_471B90, C.nox_xxx_guiBottleSlotDrawFn_471A80, label, line)
}

func clientMeterAssignPotion(slot int, countOffset, typeOffset uintptr, thingType C.uint32_t) {
	*memmap.PtrUint16(0x5D4594, countOffset) = 0
	if thing := nox_get_thing(int32(thingType)); thing != nil {
		drawable := (*C.nox_drawable)(unsafe.Pointer(&quickPotionDrawables[slot]))
		nox_drawable_link_thing(drawable, int32(thing.field_1c))
		drawable.flags30 |= 0x40000000
	}
	*memmap.PtrUint32(0x5D4594, typeOffset) = uint32(thingType)
}

//export nox_xxx_guiHealthManaInit_4714E0
func nox_xxx_guiHealthManaInit_4714E0() C.int {
	pl := Get_dword_8531A0_2576()
	if pl == nil {
		return 0
	}
	meterState.font = nox_xxx_guiFontPtrByName_43F360(internCStr("small"))
	meterState.poisoned, meterState.iconPhase, meterState.iconTicks = 0, 0, 0
	width, height := clientDisplayStorage.width, clientDisplayStorage.height
	*memmap.PtrT[[6]uint32](0x5D4594, 1091908) = [6]uint32{0, 0, uint32(width), uint32(height), 0, 0}
	*memmap.PtrUint32(0x5D4594, 1091940) = uint32(width)
	*memmap.PtrUint32(0x5D4594, 1091944) = uint32(height)
	for i := range clientHealthManaImages {
		clientHealthManaImages[i] = Nox_xxx_gLoadImg("HealthMana" + strconv.Itoa(i+1))
	}
	if red := memmap.PtrUint32(0x5D4594, 1096268); *red == 0 {
		*red = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("RedPotion")))
		meterState.bluePotion = C.uint32_t(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("BluePotion")))
		meterState.curePotion = C.uint32_t(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("CurePoisonPotion")))
		meterState.apple = C.uint32_t(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("RedApple")))
		meterState.meat = C.uint32_t(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("Meat")))
	}
	root := nox_window_new(nil, 136, width-91, height-201, 91, 201, nil)
	storeGUIWindowReference(&clientMeterRoot, asWindow(root))
	if root == nil {
		return 0
	}
	asWindow(root).DrawData().SetBackgroundImage(clientHealthManaImages[0])
	clientMeterBottle(root, 6, 2, "CurePoisonSlotTT", 1029)
	clientMeterAssignPotion(2, 1091384, 1091380, meterState.curePotion)
	clientMeterBottle(root, 34, 0, "HealthSlotTT", 1060)
	*memmap.PtrUint16(0x5D4594, 1090312) = 0
	*memmap.PtrUint32(0x5D4594, 1090296) = 0
	*memmap.PtrUint32(0x5D4594, 1090308) = 0

	mana := pl.PlayerClass() != player.Warrior
	parentIcon, poisonIcon := "WarriorHealthTube", "WarriorPoisonTube"
	healthTipLine := int32(1173)
	floatingFlags := C.int(24)
	if mana {
		clientMeterBottle(root, 62, 1, "ManaSlotTT", 1083)
		clientMeterAssignPotion(1, 1090848, 1090844, meterState.bluePotion)
		parentIcon, poisonIcon = "HealthManaTubes", "PoisonTube"
		healthTipLine = 1135
		floatingFlags = 8
	}
	clientPoisonTube = Nox_xxx_gLoadImg(poisonIcon)
	panel := nox_window_new(root, 136, 0, 0, 91, 159, nil)
	nox_xxx_wndSetIcon_46AE60(panel, nox_xxx_gLoadImg_42F970(internCStr(parentIcon)))
	if mana {
		window := clientMeterWindow(panel, 8, 60, 34, 25, 125, 1,
			C.nox_xxx_guiHealthManaTubeProc_472100, C.nox_xxx_guiHealthManaTubeDraw_471D10,
			"ToolTipMana", 1122)
		storeWindowReference(&clientMeterRecords[1].win, window)
	} else {
		clientMeterRecords[1].win = nil
	}
	healthTube := clientMeterWindow(panel, 8, 34, 34, 25, 125, 0,
		C.nox_xxx_guiHealthManaTubeProc_472100, C.nox_xxx_guiHealthManaTubeDraw_471D10,
		"ToolTipHealth", healthTipLine)
	storeWindowReference(&clientMeterRecords[0].win, healthTube)
	healthBar := clientMeterWindow(nil, floatingFlags, 0, 0, 0, 0, 0,
		nil, C.nox_xxx_drawHealthManaBar_471C00, "", 0)
	storeWindowReference(&clientMeterRecords[2].win, healthBar)
	if mana {
		window := clientMeterWindow(nil, 8, 0, 0, 0, 0, 1,
			nil, C.nox_xxx_drawHealthManaBar_471C00, "", 0)
		storeWindowReference(&clientMeterRecords[3].win, window)
		*memmap.PtrUint32(0x5D4594, 1093176) = 1
	} else {
		clientMeterRecords[3].win = nil
	}
	sub_472280()
	nox_xxx_guiHealthManaColorInit_470B00()
	if noxflags.HasGame(noxflags.GameModeQuest) {
		meterState.barsVisible = 1
	} else {
		meterState.barsVisible = 0
		nox_window_set_hidden(clientMeterRecords[2].win, 1)
		nox_window_set_hidden(clientMeterRecords[3].win, 1)
	}
	return 1
}

//export nox_xxx_guiHealthManaTubeDraw_471D10
func nox_xxx_guiHealthManaTubeDraw_471D10(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawClientTube(asWindow(win), asWindowData(draw)))
}
