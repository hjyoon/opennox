package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	advancedPerfDrawMode  = 58 // PE32 +0x3A. Read at 004BE147.
	advancedPerfLockMode  = 62 // PE32 +0x3E. Read at 004BE16B.
	advancedPerfRateMode  = 66 // PE32 +0x42. Read at 004BE1B9.
	advancedPerfRateValue = 70 // PE32 +0x46. Read at 004BE194.
)

var serverPerformanceProcC, serverPerformanceClickC unsafe.Pointer

func performanceRecord(ptr unsafe.Pointer) []byte {
	return unsafe.Slice((*byte)(ptr), advancedPerfRateValue+4)
}

func OpenServerPerformanceOptions_4BDFD0() { openServerPerformanceOptions_4BDFD0() }

func openServerPerformanceOptions_4BDFD0() int32 {
	settings := serverSettingsAddress_416640()
	language := int(GetServer().S().Strings().Lang())
	render := GetClient().R2()
	if render.FontHeight(render.GetFonts().AsFont(nil)) > 10 {
		language = 2
	}
	resource := alloc.GoString((*byte)(*memmap.PtrPtr(0x587000, uintptr(180048+4*language))))
	root := Nox_new_window_from_file(resource, serverPerformanceEvent)
	if root == nil {
		return 0
	}
	storeGUIWindowReference(&serverPerformanceWindow, root)
	setPerformanceCallback(root)
	root.SetParent(nil)
	root.StackPush()
	root.ShowModal()
	root.Focus()
	if serverPerformanceClickC != nil {
		root.SetInputProcC(serverPerformanceClickC)
	} else {
		root.SetInputProc(func(*gui.Window, gui.WindowEvent) gui.WindowEventResp { return gui.RawEventResp(1) })
	}
	host := serverOptionChild(nil, 10100)
	origin := host.Offs()
	root.SetPos(image.Pt(int(int32(origin.X)+15), int(int32(origin.Y)+80)))
	if panel := root.ChildByID(2104); panel != nil {
		panel.DrawData().Window = root
		setPerformanceCallback(panel)
	}
	return refreshServerPerformance(settings)
}

func setPerformanceCallback(win *gui.Window) {
	if serverPerformanceProcC != nil {
		win.SetMessageProcC(serverPerformanceProcC)
	} else {
		win.SetMessageProc(serverPerformanceEvent)
	}
}

func setOptionRadio(win *gui.Window, selected bool) {
	if win == nil {
		return
	}
	if selected {
		win.DrawData().StateFlags |= 4
	} else {
		win.DrawData().StateFlags &^= 4
	}
}

func refreshServerPerformance(ptr unsafe.Pointer) int32 {
	root := serverPerformanceWindow
	if ptr == nil || root == nil {
		return 0
	}
	settings := performanceRecord(ptr)
	setOptionRadio(root.ChildByID(2102), binary.LittleEndian.Uint32(settings[advancedPerfDrawMode:]) != 0)
	setOptionRadio(root.ChildByID(2103), binary.LittleEndian.Uint32(settings[advancedPerfLockMode:]) != 0)
	entry := root.ChildByID(2110)
	if entry != nil {
		serverOptionIntText(entry, int32(binary.LittleEndian.Uint32(settings[advancedPerfRateValue:])), ^uintptr(0))
	}
	mode := binary.LittleEndian.Uint32(settings[advancedPerfRateMode:])
	for id := uint(2106); id <= 2109; id++ {
		setOptionRadio(root.ChildByID(id), false)
	}
	if mode <= 3 {
		setOptionRadio(root.ChildByID(2106+uint(mode)), true)
	}
	entry.SetEnabled(mode == 3)
	return 0
}

func performanceRate(entry *gui.Window) (uint32, bool) {
	text := (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(entry, gui.EventEntryGetData, 0, 0)))
	if text == nil || *text == 0 {
		return 0, false
	}
	return uint32(max(0, int32(readServerOptionDecimal(text)))), true
}

func serverPerformanceEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	first, second := event.EventArgsC()
	return gui.RawEventResp(handleServerPerformanceEvent(int32(event.EventCode()), first, second))
}

func handleServerPerformanceEvent(event int32, first, second uintptr) int32 {
	settings := performanceRecord(serverSettingsAddress_416640())
	if event > 0x4007 {
		switch event {
		case 16393:
			updateServerAudioFalloff(int32(second))
			Nox_xxx_gameSetAudioFadeoutMb_501AC0(int(int32(second)))
		case gui.EventEntryCommit:
			if entry := AsWindowP(alloc.PointerFromNativeWord(first)); entry != nil {
				if value, ok := performanceRate(entry); ok && entry.ID() == 2110 {
					binary.LittleEndian.PutUint32(settings[advancedPerfRateValue:], value)
				}
			}
		}
		return 1
	}
	if event == 16387 {
		entry := serverOptionChild(serverPerformanceWindow, uint(int32(second)))
		if entry == nil || uint16(first) == 1 {
			return 0
		}
		if value, ok := performanceRate(entry); ok && second == 2110 {
			binary.LittleEndian.PutUint32(settings[advancedPerfRateValue:], value)
		}
		return 1
	}
	control := AsWindowP(alloc.PointerFromNativeWord(first))
	if event != 16391 || control == nil {
		return 1
	}
	id := control.ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch id {
	case 2102:
		field := settings[advancedPerfDrawMode:]
		binary.LittleEndian.PutUint32(field, binary.LittleEndian.Uint32(field)^1)
	case 2103:
		field := settings[advancedPerfLockMode:]
		binary.LittleEndian.PutUint32(field, binary.LittleEndian.Uint32(field)^1)
	case 2106, 2107, 2108, 2109:
		serverOptionChild(serverPerformanceWindow, 2110).SetEnabled(id == 2109)
		binary.LittleEndian.PutUint32(settings[advancedPerfRateMode:], uint32(id-2106))
		setLatencyCompensationReportPendingNative_40A6A0(1)
	case 2130:
		CloseServerPerformanceOptions_4BE610()
	}
	return 1
}

func updateServerAudioFalloff(value int32) int32 {
	field := unsafe.Slice((*byte)(unsafe.Add(serverSettingsAddress_416640(), 74)), 4)
	binary.LittleEndian.PutUint32(field, uint32(value))
	dst := serverOptionsTextBuffer(1316716)
	format := loadLocalizedString("AudCullDesc", serverGeneralStrings)
	formatServerOptionLabel(dst, format, formatValue{number: value})
	control := serverOptionChild(serverPerformanceWindow, 2120)
	return int32(serverOptionText(control, 16385, unsafe.Pointer(dst), ^uintptr(0)))
}
