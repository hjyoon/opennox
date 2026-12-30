package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	performanceSkeletonsID                 = 2102
	performanceGesturesID                  = 2103
	performanceLatencyPanelID              = 2104
	performanceLatencyOffID                = 2106
	performanceLatencyMinimumID            = 2107
	performanceLatencyAverageID            = 2108
	performanceLatencyFixedID              = 2109
	performanceLatencyDelayID              = 2110
	performanceAudioThresholdSliderID      = 2119
	performanceAudioThresholdDescriptionID = 2120
	performanceDoneID                      = 2130
	performanceAudioCaptionOffset_715D00   = 0x715D00 - 0x5D4594
	serverPerformanceStrings               = `C:\NoxPost\src\client\Gui\ServOpts\advserv.c`
)

var (
	serverPerformanceProcC, serverPerformanceClickC unsafe.Pointer
	networkServerPerformanceFiles_5B2F50            = serverOptionWindowFiles{regular: "advserv.wnd", tall: "ladvserv.wnd"}
	internetServerPerformanceFiles_5B2F78           = serverOptionWindowFiles{regular: "wadvserv.wnd", tall: "lwadvsrv.wnd"}
)

func OpenServerPerformanceOptions_4BDFD0() { openServerPerformanceOptions_4BDFD0() }

// openServerPerformanceOptions_4BDFD0 loads and positions the modal at GAME.EXE
// 004BDFD0 (PE32 offset 0xBDFD0).
func openServerPerformanceOptions_4BDFD0() int32 {
	settings := PublishedServerSettings_416640()
	language := serverOptionWindowLanguage()
	files := networkServerPerformanceFiles_5B2F50
	if usesInternetServerControls() {
		files = internetServerPerformanceFiles_5B2F78
	}
	resource := files.forLanguage(language)
	if resource == "" {
		return 0
	}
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
		root.SetInputProc(consumeServerPerformanceInput_4BE320)
	}
	host := serverOptionChild(nil, 10100)
	position := image.Pt(15, 80)
	if usesInternetServerControls() {
		position.Y = 55
	}
	root.SetPos(host.Offs().Add(position))
	if panel := root.ChildByID(performanceLatencyPanelID); panel != nil {
		panel.DrawData().Window = root
		setPerformanceCallback(panel)
	}
	if usesInternetServerControls() {
		if audioSlider := root.ChildByID(performanceAudioThresholdSliderID); audioSlider != nil {
			audioSlider.DrawData().Window = root
		}
	}
	return refreshServerPerformance_4BE120(settings)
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

func refreshServerPerformance_4BE120(settings *server.Settings) int32 {
	root := serverPerformanceWindow
	if settings == nil || root == nil {
		return 0
	}
	setOptionRadio(root.ChildByID(performanceSkeletonsID), binary.LittleEndian.Uint32(settings.PlayerSkeletons[:]) != 0)
	setOptionRadio(root.ChildByID(performanceGesturesID), binary.LittleEndian.Uint32(settings.BroadcastGestures[:]) != 0)
	entry := root.ChildByID(performanceLatencyDelayID)
	if entry != nil {
		serverOptionIntText(entry, int32(settings.LatencyDelay()), ^uintptr(0))
	}
	mode := settings.LatencyMode()
	if mode <= server.LatencyCompensationFixed {
		// GAME.EXE 004BE26A sets only the selected bit after updating the entry.
		entry.SetEnabled(mode == server.LatencyCompensationFixed)
		setOptionRadio(root.ChildByID(performanceLatencyOffID+uint(mode)), true)
	}
	if !usesInternetServerControls() {
		return int32(ConnectionMode_43AF70())
	}
	audioSlider := root.ChildByID(performanceAudioThresholdSliderID)
	serverOptionEvent(audioSlider, gui.EventSliderSetValue, uintptr(binary.LittleEndian.Uint32(settings.AudioThreshold[:])), 0)
	return updateServerAudioFalloff_4BE2C0(int32(binary.LittleEndian.Uint32(settings.AudioThreshold[:])))
}

func readServerPerformanceDelay(entry *gui.Window) (uint32, bool) {
	reply := entry.DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntryGetData, 0, 0))
	text := (*uint16)(gui.EventRespPtr(reply))
	if text == nil || *text == 0 {
		return 0, false
	}
	return uint32(max(0, readServerOptionDecimal_56782E(text))), true
}

func serverPerformanceEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	first, second := event.EventArgsC()
	return gui.RawEventResp(handleServerPerformanceEvent_4BE330(int32(event.EventCode()), first, second))
}

func handleServerPerformanceEvent_4BE330(event int32, first, second uintptr) int32 {
	switch event {
	case gui.EventControlFocusChanged:
		entryID := uint(int32(second))
		entry := serverOptionChild(serverPerformanceWindow, entryID)
		settings := PublishedServerSettings_416640()
		if entry == nil || uint16(first) == 1 {
			return 0
		}
		if value, ok := readServerPerformanceDelay(entry); ok && entryID == performanceLatencyDelayID {
			settings.SetLatencyDelay(value)
		}
	case gui.EventEntryCommit:
		settings := PublishedServerSettings_416640()
		if entry := AsWindowP(alloc.PointerFromNativeWord(first)); entry != nil {
			if value, ok := readServerPerformanceDelay(entry); ok && entry.ID() == performanceLatencyDelayID {
				settings.SetLatencyDelay(value)
			}
		}
	case gui.EventSliderChanged:
		threshold := int32(second)
		updateServerAudioFalloff_4BE2C0(threshold)
		Nox_xxx_gameSetAudioFadeoutMb_501AC0(int(threshold))
	case gui.EventControlActivated:
		control := AsWindowP(alloc.PointerFromNativeWord(first))
		pressServerPerformanceControl_4BE3E6(control.ID())
	}
	return 1
}

func pressServerPerformanceControl_4BE3E6(id uint) {
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundButtonPress, 100)
	switch id {
	case performanceSkeletonsID:
		field := PublishedServerSettings_416640().PlayerSkeletons[:]
		binary.LittleEndian.PutUint32(field, binary.LittleEndian.Uint32(field)^1)
	case performanceGesturesID:
		field := PublishedServerSettings_416640().BroadcastGestures[:]
		binary.LittleEndian.PutUint32(field, binary.LittleEndian.Uint32(field)^1)
	case performanceLatencyOffID, performanceLatencyMinimumID, performanceLatencyAverageID, performanceLatencyFixedID:
		settings := PublishedServerSettings_416640()
		mode := server.LatencyCompensationMode(id - performanceLatencyOffID)
		serverOptionChild(serverPerformanceWindow, performanceLatencyDelayID).SetEnabled(mode == server.LatencyCompensationFixed)
		settings.SetLatencyMode(mode)
		setLatencyCompensationReportPendingNative_40A6A0(1)
	case performanceDoneID:
		CloseServerPerformanceOptions_4BE610()
	}
}

func consumeServerPerformanceInput_4BE320(*gui.Window, gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(1)
}

func updateServerAudioFalloff_4BE2C0(value int32) int32 {
	settings := PublishedServerSettings_416640()
	binary.LittleEndian.PutUint32(settings.AudioThreshold[:], uint32(value))
	dst := serverOptionsTextBuffer(performanceAudioCaptionOffset_715D00)
	format := loadLocalizedString("AudCullDesc", serverPerformanceStrings)
	formatServerOptionLabel(dst, format, formatValue{number: value})
	control := serverOptionChild(serverPerformanceWindow, performanceAudioThresholdDescriptionID)
	return int32(serverOptionText(control, gui.EventStaticTextSetText, unsafe.Pointer(dst), ^uintptr(0)))
}
