package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/questwire"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	questGameOverCountdownTextOffset_7122F0         = 0x7122F0 - questStateBase_5D4594 // 0049B781 passes the timer label text.
	questGameOverSecretsTextOffset_712330           = 0x712330 - questStateBase_5D4594 // 0049B583 formats the secrets count.
	questGameOverGeneratorsTextOffset_712430        = 0x712430 - questStateBase_5D4594 // 0049B555 formats the generator count.
	questGameOverKillsTextOffset_712530             = 0x712530 - questStateBase_5D4594 // 0049B5B1 formats the kill count.
	questGameOverHighStageTextOffset_712630         = 0x712630 - questStateBase_5D4594 // 0049B616 passes the high stage text.
	questGameOverConsecutiveStagesTextOffset_712730 = 0x712730 - questStateBase_5D4594 // 0049B5F4 passes the consecutive stages text.
	questGameOverTotalScoreTextOffset_712830        = 0x712830 - questStateBase_5D4594 // 0049B67B passes the total score text.
	questGameOverShownFrameOffset_712934            = 0x712934 - questStateBase_5D4594 // 0049B69C stores the frame when the results are shown.
	questGameOverTotalScoreFormatOffset_712938      = 0x712938 - questStateBase_5D4594 // 0049B5BB passes the format for total score text.
	questGameOverEmptyCountdownOffset_71293C        = 0x71293C - questStateBase_5D4594 // 0049B737 passes the host's empty timer string.
)

const (
	questGameOverExitButtonID        = 10701 // 0049B448 tests the Exit button.
	questGameOverContinueButtonID    = 10702 // 0049B450–0049B451 recognize Continue.
	questGameOverConsecutiveStagesID = 10705 // 0049B5F9 finds the consecutive stages label.
	questGameOverHighStageID         = 10706 // 0049B61B finds the high stage label.
	questGameOverSecretsID           = 10707 // 0049B63C finds the secrets label.
	questGameOverKillsID             = 10708 // 0049B65E finds the kills label.
	questGameOverGeneratorsID        = 10710 // 0049B5D7 finds the generators label.
	questGameOverTotalScoreID        = 10711 // 0049B680 finds the total score label.
	questGameOverCountdownID         = 10712 // 0049B786 finds the countdown label.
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
	questGameOverWindow_712930.SetEnabled(false)
	return 1
}

func questGameOverEvent_49B420(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	sender, _ := event.EventArgsC()
	return gui.RawEventResp(handleQuestGameOverEvent_49B420(event.EventCode(), sender))
}

func handleQuestGameOverEvent_49B420(eventCode int, sender uintptr) int {
	if eventCode != gui.EventControlActivated {
		return 0
	}
	buttonID := AsWindowP(alloc.PointerFromNativeWord(sender)).ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundButtonPress, 100)
	switch buttonID {
	case questGameOverExitButtonID:
		RequestClientQuit_4460C0()
		hideQuestGameOverWindow_49B6B0()
	case questGameOverContinueButtonID:
		packet := [questwire.RequestSize]byte{byte(netmsg.MSG_GAUNTLET), questwire.Continue}
		Nox_xxx_netClientSend2_4E53C0(server.HostPlayerIndex, packet[:], nil, 1)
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
	questGameOverWindow_712930.Hide()
	questGameOverWindow_712930.SetEnabled(false)
	GetClient().Cli().GUI.Focus(nil)
}

func showQuestGameOverResults_49B4B0(resultPacket *byte) int32 {
	questGameOverWindow_712930.Show()
	questGameOverWindow_712930.SetEnabled(true)
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundQuestFinalDeath, 100)
	size, display := questGameOverWindow_712930.Size(), clientDisplayStorageNative
	questGameOverWindow_712930.SetPos(image.Pt(int(display.width/2-int32(size.X)/2), int(display.height/2-int32(size.Y)/2)))
	// The result text uses the packet prefix before the stage field.
	packet := unsafe.Slice(resultPacket, questwire.GameOverStageOffset)
	counts := [...]struct {
		packetOffset int
		stringKey    string
		textOffset   uintptr
	}{
		{questwire.GameOverGeneratorsOffset, "GGOver.wnd:GeneratorsDestroyed", questGameOverGeneratorsTextOffset_712430},
		{questwire.GameOverSecretsOffset, "GGOver.wnd:NumSecretsFound", questGameOverSecretsTextOffset_712330},
		{questwire.GameOverKillsOffset, "GGOver.wnd:Kills", questGameOverKillsTextOffset_712530},
	}
	for _, count := range counts {
		number := int32(binary.LittleEndian.Uint16(packet[count.packetOffset:]))
		text := loadOriginalLocalizedString_40F1D0(count.stringKey, questGameOverStringsFile)
		formatWithArgs(memmap.PtrUint16(questStateBase_5D4594, count.textOffset), 0x3fffffff, text,
			formatArguments{values: []formatValue{{number: number}}})
	}
	formatWithArgs(memmap.PtrUint16(questStateBase_5D4594, questGameOverTotalScoreTextOffset_712830), 0x3fffffff,
		memmap.PtrUint16(questStateBase_5D4594, questGameOverTotalScoreFormatOffset_712938), formatArguments{})
	for _, text := range [...]struct {
		childID    uint
		textOffset uintptr
	}{
		{questGameOverGeneratorsID, questGameOverGeneratorsTextOffset_712430},
		{questGameOverConsecutiveStagesID, questGameOverConsecutiveStagesTextOffset_712730},
		{questGameOverHighStageID, questGameOverHighStageTextOffset_712630},
		{questGameOverSecretsID, questGameOverSecretsTextOffset_712330},
		{questGameOverKillsID, questGameOverKillsTextOffset_712530},
		{questGameOverTotalScoreID, questGameOverTotalScoreTextOffset_712830},
	} {
		child := legacyWindowChildByID(questGameOverWindow_712930, int32(text.childID))
		ownedServerWindowText(child, gui.EventStaticTextSetText, memmap.PtrOff(questStateBase_5D4594, text.textOffset), 0)
	}
	shownFrame := gameFrame()
	*legacyQuestStateWord(questGameOverShownFrameOffset_712934) = shownFrame
	return int32(shownFrame)
}
