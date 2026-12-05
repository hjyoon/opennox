package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	performanceWindowResourceBase             = 0x587000
	networkPerformanceResourcesOffset_5B2F50  = 0x5B2F50 - performanceWindowResourceBase
	internetPerformanceResourcesOffset_5B2F78 = 0x5B2F78 - performanceWindowResourceBase
	performanceAudioThresholdSliderID         = 2119
	performanceAudioThresholdDescriptionID    = 2120
	serverPerformanceStrings                  = `C:\NoxPost\src\client\Gui\ServOpts\advserv.c`
)

var serverPerformanceProcC, serverPerformanceClickC unsafe.Pointer

func OpenServerPerformanceOptions_4BDFD0() { openServerPerformanceOptions_4BDFD0() }

// openServerPerformanceOptions_4BDFD0 loads and positions the modal at GAME.EXE
// 004BDFD0 (PE32 offset 0xBDFD0).
func openServerPerformanceOptions_4BDFD0() int32 {
	settings := serverSettingsAddress_416640()
	language := int(GetServer().S().Strings().Lang())
	render := GetClient().R2()
	if render.FontHeight(render.GetFonts().AsFont(nil)) > 10 {
		language = 2
	}
	resourceTable := networkPerformanceResourcesOffset_5B2F50
	position := image.Pt(15, 80)
	if usesInternetServerControls() {
		resourceTable = internetPerformanceResourcesOffset_5B2F78
		position.Y = 55
	}
	resource := alloc.GoString((*byte)(*memmap.PtrPtr(performanceWindowResourceBase, uintptr(resourceTable+4*language))))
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
	root.SetPos(host.Offs().Add(position))
	if panel := root.ChildByID(2104); panel != nil {
		panel.DrawData().Window = root
		setPerformanceCallback(panel)
	}
	if audioSlider := root.ChildByID(performanceAudioThresholdSliderID); audioSlider != nil {
		audioSlider.DrawData().Window = root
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
	settings := (*server.Settings)(ptr)
	setOptionRadio(root.ChildByID(2102), binary.LittleEndian.Uint32(settings.PlayerSkeletons[:]) != 0)
	setOptionRadio(root.ChildByID(2103), binary.LittleEndian.Uint32(settings.BroadcastGestures[:]) != 0)
	entry := root.ChildByID(2110)
	if entry != nil {
		serverOptionIntText(entry, int32(binary.LittleEndian.Uint32(settings.LatencyCompensationDelay[:])), ^uintptr(0))
	}
	mode := binary.LittleEndian.Uint32(settings.LatencyCompensationMode[:])
	for id := uint(2106); id <= 2109; id++ {
		setOptionRadio(root.ChildByID(id), false)
	}
	if mode <= 3 {
		setOptionRadio(root.ChildByID(2106+uint(mode)), true)
	}
	entry.SetEnabled(mode == 3)
	if audioSlider := root.ChildByID(performanceAudioThresholdSliderID); audioSlider != nil {
		threshold := binary.LittleEndian.Uint32(settings.AudioThreshold[:])
		serverOptionEvent(audioSlider, 16394, uintptr(threshold), 0)
		return updateServerAudioFalloff(int32(threshold))
	}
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
	settings := (*server.Settings)(serverSettingsAddress_416640())
	if event > 0x4007 {
		switch event {
		case gui.EventSliderChanged:
			updateServerAudioFalloff(int32(second))
			Nox_xxx_gameSetAudioFadeoutMb_501AC0(int(int32(second)))
		case gui.EventEntryCommit:
			if entry := AsWindowP(alloc.PointerFromNativeWord(first)); entry != nil {
				if value, ok := performanceRate(entry); ok && entry.ID() == 2110 {
					binary.LittleEndian.PutUint32(settings.LatencyCompensationDelay[:], value)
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
			binary.LittleEndian.PutUint32(settings.LatencyCompensationDelay[:], value)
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
		field := settings.PlayerSkeletons[:]
		binary.LittleEndian.PutUint32(field, binary.LittleEndian.Uint32(field)^1)
	case 2103:
		field := settings.BroadcastGestures[:]
		binary.LittleEndian.PutUint32(field, binary.LittleEndian.Uint32(field)^1)
	case 2106, 2107, 2108, 2109:
		serverOptionChild(serverPerformanceWindow, 2110).SetEnabled(id == 2109)
		binary.LittleEndian.PutUint32(settings.LatencyCompensationMode[:], uint32(id-2106))
		setLatencyCompensationReportPendingNative_40A6A0(1)
	case 2130:
		CloseServerPerformanceOptions_4BE610()
	}
	return 1
}

func updateServerAudioFalloff(value int32) int32 {
	settings := (*server.Settings)(serverSettingsAddress_416640())
	binary.LittleEndian.PutUint32(settings.AudioThreshold[:], uint32(value))
	dst := serverOptionsTextBuffer(1316716)
	format := loadLocalizedString("AudCullDesc", serverPerformanceStrings)
	formatServerOptionLabel(dst, format, formatValue{number: value})
	control := serverOptionChild(serverPerformanceWindow, performanceAudioThresholdDescriptionID)
	return int32(serverOptionText(control, 16385, unsafe.Pointer(dst), ^uintptr(0)))
}
