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

var questGameOverWindow *gui.Window
var questGameOverProcC unsafe.Pointer

func Sub_49B3E0() int {
	proc := questGameOverEvent
	if questGameOverProcC != nil {
		proc = gui.WrapFuncC(questGameOverProcC)
	}
	root := Nox_new_window_from_file("GGOver.wnd", proc)
	storeGUIWindowReference(&questGameOverWindow, root)
	if root == nil {
		return 0
	}
	if questGameOverProcC != nil {
		root.SetMessageProcC(questGameOverProcC)
	}
	root.Hide()
	root.SetEnabled(false)
	return 1
}

func questGameOverEvent(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	sender, _ := ev.EventArgsC()
	return gui.RawEventResp(handleQuestGameOver(ev.EventCode(), sender))
}

func handleQuestGameOver(event int, sender uintptr) int {
	if event != 16391 {
		return 0
	}
	id := AsWindowP(alloc.PointerFromNativeWord(sender)).ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch id {
	case 10701:
		RequestClientQuit_4460C0()
		hideQuestGameOver()
	case 10702:
		packet := [...]byte{byte(netmsg.MSG_GAUNTLET), 3}
		Nox_xxx_netClientSend2_4E53C0(31, packet[:], nil, 1)
		hideQuestGameOver()
	}
	return 0
}

func Sub_49B490() { destroyQuestGameOver() }

func destroyQuestGameOver() int32 {
	result := destroyClientWindow(questGameOverWindow)
	questGameOverWindow = nil
	return result
}

func hideQuestGameOver() {
	win := questGameOverWindow
	win.Hide()
	win.SetEnabled(false)
	GetClient().Cli().GUI.Focus(nil)
}

func showQuestGameOver(raw *byte) int32 {
	window := questGameOverWindow
	window.Show()
	window.SetEnabled(true)
	Nox_xxx_clientPlaySoundSpecial_452D80(1007, 100)
	size, display := window.Size(), clientDisplayStorageNative
	window.SetPos(image.Pt(int(display.width/2-int32(size.X)/2), int(display.height/2-int32(size.Y)/2)))
	words := unsafe.Slice(raw, 8)
	counts := [...]struct {
		key    string
		offset uintptr
	}{
		{"GGOver.wnd:GeneratorsDestroyed", 1302172},
		{"GGOver.wnd:NumSecretsFound", 1301916},
		{"GGOver.wnd:Kills", 1302428},
	}
	for i, count := range counts {
		number := int32(binary.LittleEndian.Uint16(words[2+2*i : 4+2*i]))
		text := loadLocalizedString(count.key, questGameOverTimerSource49B6E0)
		formatWithArgs(memmap.PtrUint16(0x5D4594, count.offset), 0x3fffffff, text,
			formatArguments{values: []formatValue{{number: number}}})
	}
	formatWithArgs(memmap.PtrUint16(0x5D4594, 1303196), 0x3fffffff,
		memmap.PtrUint16(0x5D4594, 1303460), formatArguments{})
	for _, text := range [...]struct {
		id     uint
		offset uintptr
	}{{10710, 1302172}, {10705, 1302940}, {10706, 1302684}, {10707, 1301916}, {10708, 1302428}, {10711, 1303196}} {
		ownedServerWindowText(legacyWindowChildByID(window, int32(text.id)), 16385, memmap.PtrOff(0x5D4594, text.offset), 0)
	}
	result := int32(gameFrame())
	*memmap.PtrUint32(0x5D4594, 1303456) = gameFrame()
	return result
}
