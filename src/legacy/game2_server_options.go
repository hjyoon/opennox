package legacy

/*
#include "cgo_const.h"
#include "game2_server_bridge.h"
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func serverOptionsNameInputC() *nox_window { return (*nox_window)(serverOptionsNameEntry.C()) }

func g2ServerAt(p *C.char, off uintptr) unsafe.Pointer { return unsafe.Add(unsafe.Pointer(p), off) }
func g2ServerMode(p *C.char) uint16                    { return *(*uint16)(g2ServerAt(p, 52)) }

//export sub_457460
func sub_457460(p *C.nox_cgo_const_char) C.int {
	return C.int(applyServerOptionLimits((*server.Settings2)(unsafe.Pointer(p))))
}

//export nox_xxx_guiServerOptionsTryHide_4574D0
func nox_xxx_guiServerOptionsTryHide_4574D0() C.int {
	return C.int(Nox_xxx_guiServerOptionsTryHide_4574D0())
}

//export sub_457B60
func sub_457B60(input *C.char) C.int {
	return C.int(refreshServerOptionControls((*server.Settings2)(unsafe.Pointer(input))))
}

//export sub_457F30
func sub_457F30(value C.int) C.int {
	return C.int(showServerOptionQuestControls(int32(value)))
}

//export nox_xxx_windowServerOptionsDrawProc_458500
func nox_xxx_windowServerOptionsDrawProc_458500(w *C.nox_window, unused1 C.int) C.int {
	pos := C.nox_client_getMousePos_4309F0()
	var x, y C.uint
	nox_client_wndGetPosition_46AA60(w, &x, &y)
	nox_client_drawRectFilledAlpha_49CF10(int32(x), int32(C.int(y)+25), int32(w.width), int32(C.int(w.height)-25))
	v := g2ServerChild(serverSharedWindows.options, 10120)
	if C.int(wndIsShown_nox_xxx_wndIsShown_46ACC0(v)) == 0 && !bool(nox_xxx_wndPointInWnd_46AAB0(v, pos.x, pos.y)) {
		nox_xxx_wndClearCaptureMain_46ADE0(v)
		g2ServerHidden(v, true)
	}
	return 1
}

//export nox_xxx_guiServerOptionsProc_458590
func nox_xxx_guiServerOptionsProc_458590(unused1 *C.nox_window, event C.int, a, b C.uintptr_t) C.int {
	if event == 21 {
		if a != 1 {
			return 0
		}
		if b == 2 {
			nox_xxx_clientPlaySoundSpecial_452D80(231, 100)
			nox_xxx_guiServerOptionsHide_4597E0(0)
		}
	}
	return 1
}

//export sub_459150
func sub_459150() C.char {
	data := (*C.char)(sub4165B0Native())
	if *(*byte)(g2ServerAt(data, 52))&byte(noxflags.GameModeCTF|noxflags.GameModeFlagBall) != 0 {
		for i := nox_xxx_getTeamCounter_417DD0(); i < 2; i++ {
			team := nox_xxx_teamCreate_4186D0(0)
			which := int32(1)
			if i != 0 {
				which = 2
			}
			if sub40A740Native() != 0 {
				sub_418800((*C.wchar2_t)(unsafe.Pointer(team)), (*C.wchar2_t)(g2ServerMem(1046564)), 0)
			} else {
				sub_418800((*C.wchar2_t)(unsafe.Pointer(team)), nox_server_teamTitle_418C20(which), 1)
			}
			team.def_ind = C.uint8_t(which)
			sub4184D0Native(asTeam(team))
		}
		noxflags.SetGamePlay(noxflags.GameplayFlag4)
	}
	result := C.char(*(*byte)(g2ServerAt(data, 57)))
	current := data
	if result != 0 {
		current = sub_409B80()
	}
	if *current == 0 {
		return result
	}
	different := nox_strcmpi(current, nox_xxx_mapGetMapName_409B40())
	sub4165F0Native(1, 0)
	settings := (*C.char)(sub4165D0Native(0))
	nox_xxx_gameSetServername_40A440((*C.char)(g2ServerAt(settings, 9)))
	mode := g2ServerMode(settings)
	if mode&0x1000 == 0 {
		sub_409FB0_settings(C.short(mode), C.ushort(*(*uint16)(g2ServerAt(settings, 54))))
		sub_40A040_settings(C.short(mode), C.uchar(*(*byte)(g2ServerAt(settings, 56))))
	}
	if noxflags.HasGame(noxflags.GameModeChat) {
		const optionFlags = noxflags.GameFlag15 | noxflags.GameFlag16
		noxflags.UnsetGame(optionFlags)
		noxflags.SetGame(noxflags.GameFlag(mode) & optionFlags)
	}
	*(*byte)(g2ServerAt(settings, 57)) = 0
	if different != 0 {
		suffix := unsafe.Slice((*byte)(g2ServerMemOff(0x587000, 131668)), 5)
		filename := GoString(current) + string(suffix[:alloc.StrLenS(suffix)])
		GetServer().SwitchMap(filename)
		sub416690Native()
		sub4165D0Native(1)
	} else {
		nox_xxx_spellEnableAll_424BD0()
		sub_4537F0()
		notes := (*C.int)(unsafe.Pointer(serverOptionsRules))
		userRules := internCStr("user.rul")
		sub_57AAA0(userRules, nox_xxx_cliGamedataGet_416590(1), notes)
		sub_57A950(nox_server_currentMapGetFilename_409B30())
		flags := C.short(noxflags.GetGame())
		sub_57A1E0((*C.int)(unsafe.Pointer(nox_xxx_cliGamedataGet_416590(0))), userRules, notes, 3, flags)
	}
	return C.char(uintptr(unsafe.Pointer(nox_xxx_guiServerOptionsHide_4597E0(0))))
}

//export sub_4593B0
func sub_4593B0(tab C.int) C.int {
	root := serverSharedWindows.options
	if root == nil {
		return 0
	}
	v1, v2, v3 := g2ServerChild(root, 10163), g2ServerChild(root, 10161), g2ServerChild(root, 10162)
	if v1 == nil || v2 == nil || v3 == nil {
		return 0
	}
	if tab == 1 {
		v1.draw_data.bg_image = serverOptionsTabImage3
		v3.draw_data.bg_image = serverOptionsTabImage2
		if serverOptionsChildren.playersTab != nil {
			sub_456D60(1)
			serverOptionsChildren.playersTab = nil
		}
		if serverOptionsChildren.generalTab != nil {
			C.sub_4AD820()
			serverOptionsChildren.generalTab = nil
		}
		serverOptionsChildren.accessTab = nox_xxx_guiServerAccessLoad_4541D0(root)
		return sub_459560(10161)
	}
	if tab == 2 {
		v1.draw_data.bg_image = serverOptionsTabImage3
		if g2ServerGame(1) {
			v2.draw_data.bg_image = serverOptionsTabImage3
		} else {
			v2.draw_data.dis_image = serverOptionsTabImage3
		}
		if serverOptionsChildren.accessTab != nil {
			sub_4557D0(1)
			serverOptionsChildren.accessTab = nil
		}
		if serverOptionsChildren.generalTab != nil {
			C.sub_4AD820()
			serverOptionsChildren.generalTab = nil
		}
		serverOptionsChildren.playersTab = nox_xxx_guiServerPlayersLoad_456270(root)
		return sub_459560(10162)
	}
	if tab != 0 {
		return tab - 2
	}
	if g2ServerGame(1) {
		v2.draw_data.bg_image = serverOptionsTabImage2
	} else {
		v2.draw_data.dis_image = serverOptionsTabImage2
	}
	v3.draw_data.bg_image = serverOptionsTabImage2
	if serverOptionsChildren.playersTab != nil {
		sub_456D60(1)
		serverOptionsChildren.playersTab = nil
	} else if serverOptionsChildren.accessTab != nil {
		sub_4557D0(1)
		serverOptionsChildren.accessTab = nil
	}
	serverOptionsChildren.generalTab = nox_xxx_gui_4AD320(root)
	return sub_459560(10163)
}

//export sub_459560
func sub_459560(id C.int) C.int {
	root := serverSharedWindows.options
	if root == nil {
		return 0
	}
	selected := g2ServerChild(root, int(id))
	if selected == nil || selected.parent == nil {
		return 0
	}
	parent := selected.parent
	var first, second *C.nox_window
	switch id {
	case 10161:
		first = g2ServerChild(root, 10163)
		second = g2ServerChild(root, 10162)
	case 10162:
		first = g2ServerChild(root, 10163)
		second = g2ServerChild(root, 10161)
	case 10163:
		first = g2ServerChild(root, 10162)
		second = g2ServerChild(root, 10161)
	default:
		return 0
	}
	if first == nil || second == nil {
		return 0
	}
	sub_46B120(first, nil)
	sub_46B120(first, parent)
	sub_46B120(second, nil)
	sub_46B120(second, parent)
	sub_46B120(selected, nil)
	return C.int(sub_46B120(selected, parent))
}

//export sub_459700
func sub_459700() C.int {
	C.sub_416580()
	data := C.sub_4165B0()
	index := int(g2ServerEvent(serverOptionsChildren.mapList, 16404, 0, 0))
	line := (*C.wchar2_t)(unsafe.Pointer(g2ServerEvent(serverOptionsChildren.mapList, 16406, uintptr(index), 0)))
	buf, free := g2ServerTemp(256)
	defer free()
	if line != nil {
		nox_wcsncpy((*C.wchar2_t)(unsafe.Pointer(&buf[0])), line, 255)
		buf[255] = 0
	}
	g2ServerEvent(serverOptionsChildren.mapList, 16398, uintptr(int32(index)), 0)
	g2ServerEvent(serverOptionsChildren.mapList, 16402, uintptr(int32(index)), 0)
	g2ServerText(serverOptionsChildren.mapList, 16397, unsafe.Pointer(&buf[0]), ^uintptr(0))
	g2ServerEvent(serverOptionsChildren.mapList, 16403, uintptr(int32(index)), 0)
	C.sub_57A9F0(data, internCStr("user.rul"))
	C.sub_57A1E0((*C.int)(unsafe.Pointer(data)), internCStr("user.rul"), nil, 5, C.short(g2ServerMode(data)))
	sub_459880(data)
	return sub_459D50(1)
}

//export nox_xxx_guiServerOptionsHide_4597E0
func nox_xxx_guiServerOptionsHide_4597E0(save C.int) *C.int {
	return (*C.int)(unsafe.Pointer(closeServerOptionsWindow(save != 0)))
}

//export sub_459870
func sub_459870() *C.char { return (*C.char)(unsafe.Pointer(serverOptionsRules)) }

//export sub_459A40
func sub_459A40(name *C.char) C.int {
	return C.int(setServerOptionName((*byte)(unsafe.Pointer(name))))
}

//export sub_459AA0
func sub_459AA0(output unsafe.Pointer) C.int {
	return C.int(game2ServerApply459AA0(output))
}

//export sub_459C30
func sub_459C30() C.int {
	data := C.nox_xxx_cliGamedataGet_416590(1)
	sub_453F70((*C.nox_cgo_const_void)(g2ServerAt(data, 24)))
	sub_4535E0((*C.int)(unsafe.Add(unsafe.Pointer(data), 44)))
	sub_4535F0(C.int(*(*uint32)(unsafe.Add(unsafe.Pointer(data), 48))))
	if serverSharedWindows.options == nil {
		return 0
	}
	sub_459880(data)
	C.sub_4BDF70((*C.int)(unsafe.Pointer(data)))
	nox_client_guiserv_updateMapList_458230(C.int(*(*uint16)(unsafe.Add(unsafe.Pointer(data), 52))), data, false)
	sub_457460(data)
	name := nox_xxx_guiServerOptionsGetGametypeName_4573C0(C.short(*(*uint16)(unsafe.Add(unsafe.Pointer(data), 52))))
	return C.int(g2ServerText(g2ServerChild(serverSharedWindows.options, 10119), 16385, unsafe.Pointer(name), 0))
}

//export sub_459D50
func sub_459D50(v C.int) C.int { Sub_459D50(int(v)); return v }

//export sub_459D60
func sub_459D60() C.int { return C.int(Sub_459D60()) }

//export sub_459D80
func sub_459D80(hidden C.int) C.int {
	return C.int(setServerOptionsHidden(hidden != 0))
}

//export sub_459DA0
func sub_459DA0() C.int { return C.int(Sub_459DA0()) }
