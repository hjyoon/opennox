package legacy

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestClientMOTDReadsOnlyTransferredBytes_4467F0(t *testing.T) {
	const slot = ClientMOTDTransferSlot
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)

	oldRoot, oldList, oldEscape := motdRoot, motdList, escapeMenuWindow_69DF34
	oldHelp, oldConnection, oldModal := gameSetupWindows.help, gameSetupWindows.connectionDialog_7131E8, HasModalDialog_44A4A0
	oldNoRendering := noxflags.HasEngine(noxflags.EngineNoRendering)
	quest := legacyQuestStateWord(QuestModeSelectionOffset_750454)
	oldQuest := *quest
	transfer := incomingTransferPointerSlot(slot)
	length := memmap.PtrUint32(incomingTransferBase, incomingTransferLengthOffset_69E054+4*slot)
	request := memmap.PtrUint32(incomingTransferBase, ClientMOTDRequestedOffset_69E068)
	oldBuffer, oldLength, oldRequest := *transfer, *length, *request
	t.Cleanup(func() {
		ReleaseIncomingTransferBuffer_446580(slot)
		*transfer, *length, *request = oldBuffer, oldLength, oldRequest
		motdRoot, motdList, escapeMenuWindow_69DF34 = oldRoot, oldList, oldEscape
		gameSetupWindows.help, gameSetupWindows.connectionDialog_7131E8, HasModalDialog_44A4A0 = oldHelp, oldConnection, oldModal
		*quest = oldQuest
		if oldNoRendering {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		}
	})
	*transfer = nil
	*quest = 0
	escapeMenuWindow_69DF34, gameSetupWindows.help, gameSetupWindows.connectionDialog_7131E8 = nil, nil, nil
	HasModalDialog_44A4A0 = func() int { return 0 }
	noxflags.UnsetEngine(noxflags.EngineNoRendering)

	var lines []string
	motdRoot = g.NewWindowRaw(nil, gui.StatusHidden, 10, 50, 500, 300, nil)
	motdRoot.SetID(4202)
	motdList = g.NewWindowRaw(motdRoot, 0, 15, 30, 465, 230, func(_ *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
		if e.EventCode() == gui.EventListAddText {
			text, _ := e.EventArgsC()
			lines = append(lines, alloc.GoString16((*uint16)(unsafe.Pointer(text))))
		}
		return nil
	})
	motdList.SetID(4203)
	const received = "Hello\r\n\r\nX\xe9\xff"
	StoreIncomingTransferBuffer_446520(slot, []byte(received+"outside this transfer\x00"))
	// Leave readable bytes after the input span so the test can detect when
	// text parsing includes data beyond the recorded length.
	*length = uint32(len(received))
	ShowClientMOTD_4467F0()
	if want := []string{"Hello", " ", "Xéÿ"}; !slices.Equal(lines, want) {
		t.Errorf("MOTD lines = %q, want %q", lines, want)
	}
	if *request != 0 || motdRoot.Flags.IsHidden() || !motdList.Flags.Has(gui.StatusEnabled) {
		t.Fatal("MOTD request was not consumed by showing the window")
	}
}
