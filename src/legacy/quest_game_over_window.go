package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	questGameOverCountdownTextOffset_7122F0         = 0x7122F0 - 0x5D4594 // 0049B781 passes the timer label text.
	questGameOverSecretsTextOffset_712330           = 0x712330 - 0x5D4594 // 0049B583 formats the secrets count.
	questGameOverGeneratorsTextOffset_712430        = 0x712430 - 0x5D4594 // 0049B555 formats the generator count.
	questGameOverKillsTextOffset_712530             = 0x712530 - 0x5D4594 // 0049B5B1 formats the kill count.
	questGameOverHighStageTextOffset_712630         = 0x712630 - 0x5D4594 // 0049B616 passes child 10706's text.
	questGameOverConsecutiveStagesTextOffset_712730 = 0x712730 - 0x5D4594 // 0049B5F4 passes child 10705's text.
	questGameOverTotalScoreTextOffset_712830        = 0x712830 - 0x5D4594 // 0049B67B passes child 10711's text.
	questGameOverShownFrameOffset_712934            = 0x712934 - 0x5D4594 // 0049B69C stores the frame when the results are shown.
	questGameOverTotalScoreFormatOffset_712938      = 0x712938 - 0x5D4594 // 0049B5BB passes the format for total score text.
	questGameOverEmptyCountdownOffset_71293C        = 0x71293C - 0x5D4594 // 0049B737 passes the host's empty timer string.
)

var questGameOverWindow_712930 *gui.Window // Stored at 0049B3F2 and cleared at 0049B49E.
var questGameOverEventProcC_49B420 unsafe.Pointer

func LoadQuestGameOverWindow_49B3E0() int {
	proc := questGameOverEvent_49B420
	if questGameOverEventProcC_49B420 != nil {
		proc = gui.WrapFuncC(questGameOverEventProcC_49B420)
	}
	root := Nox_new_window_from_file("GGOver.wnd", proc)
	storeGUIWindowReference(&questGameOverWindow_712930, root)
	if root == nil {
		return 0
	}
	if questGameOverEventProcC_49B420 != nil {
		root.SetMessageProcC(questGameOverEventProcC_49B420)
	}
	root.Hide()
	root.SetEnabled(false)
	return 1
}

func questGameOverEvent_49B420(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	sender, _ := event.EventArgsC()
	return gui.RawEventResp(handleQuestGameOverEvent_49B420(event.EventCode(), sender))
}

func handleQuestGameOverEvent_49B420(eventCode int, sender uintptr) int {
	if eventCode != 16391 {
		return 0
	}
	buttonID := AsWindowP(alloc.PointerFromNativeWord(sender)).ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch buttonID {
	case 10701: // Exit.
		RequestClientQuit_4460C0()
		hideQuestGameOverWindow_49B6B0()
	case 10702: // Continue.
		packet := [...]byte{byte(netmsg.MSG_GAUNTLET), 3}
		Nox_xxx_netClientSend2_4E53C0(31, packet[:], nil, 1)
		hideQuestGameOverWindow_49B6B0()
	}
	return 0
}

func DestroyQuestGameOverWindow_49B490() { destroyQuestGameOverWindow_49B490() }

func destroyQuestGameOverWindow_49B490() int32 {
	result := destroyClientWindow(questGameOverWindow_712930)
	questGameOverWindow_712930 = nil
	return result
}

func hideQuestGameOverWindow_49B6B0() {
	win := questGameOverWindow_712930
	win.Hide()
	win.SetEnabled(false)
	GetClient().Cli().GUI.Focus(nil)
}

func showQuestGameOverResults_49B4B0(resultPacket *byte) int32 {
	questGameOverWindow_712930.Show()
	questGameOverWindow_712930.SetEnabled(true)
	Nox_xxx_clientPlaySoundSpecial_452D80(1007, 100)
	size, display := questGameOverWindow_712930.Size(), clientDisplayStorageNative
	questGameOverWindow_712930.SetPos(image.Pt(int(display.width/2-int32(size.X)/2), int(display.height/2-int32(size.Y)/2)))
	packet := unsafe.Slice(resultPacket, 8)
	counts := [...]struct {
		stringKey  string
		textOffset uintptr
	}{
		{"GGOver.wnd:GeneratorsDestroyed", questGameOverGeneratorsTextOffset_712430},
		{"GGOver.wnd:NumSecretsFound", questGameOverSecretsTextOffset_712330},
		{"GGOver.wnd:Kills", questGameOverKillsTextOffset_712530},
	}
	for i, count := range counts {
		number := int32(binary.LittleEndian.Uint16(packet[2+2*i : 4+2*i]))
		text := loadLocalizedString(count.stringKey, questGameOverTimerSource49B6E0)
		formatWithArgs(memmap.PtrUint16(0x5D4594, count.textOffset), 0x3fffffff, text,
			formatArguments{values: []formatValue{{number: number}}})
	}
	formatWithArgs(memmap.PtrUint16(0x5D4594, questGameOverTotalScoreTextOffset_712830), 0x3fffffff,
		memmap.PtrUint16(0x5D4594, questGameOverTotalScoreFormatOffset_712938), formatArguments{})
	for _, text := range [...]struct {
		childID    uint
		textOffset uintptr
	}{
		{10710, questGameOverGeneratorsTextOffset_712430},
		{10705, questGameOverConsecutiveStagesTextOffset_712730},
		{10706, questGameOverHighStageTextOffset_712630},
		{10707, questGameOverSecretsTextOffset_712330},
		{10708, questGameOverKillsTextOffset_712530},
		{10711, questGameOverTotalScoreTextOffset_712830},
	} {
		child := legacyWindowChildByID(questGameOverWindow_712930, int32(text.childID))
		ownedServerWindowText(child, 16385, memmap.PtrOff(0x5D4594, text.textOffset), 0)
	}
	shownFrame := gameFrame()
	*memmap.PtrUint32(0x5D4594, questGameOverShownFrameOffset_712934) = shownFrame
	return int32(shownFrame)
}
