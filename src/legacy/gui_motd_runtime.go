package legacy

import (
	"image"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	// GAME.EXE 004360BF checks the MOTD transfer slot's ready word.
	ClientMOTDRequestedOffset_69E068 = incomingTransferReadyOffset_69E064 + 4*ClientMOTDTransferSlot

	motdAssociatedWindowID = 4100
	motdFocusID            = 4202
	motdListID             = 4203
	motdScrollbarID        = 4204
	motdScrollUpID         = 4205
	motdScrollDownID       = 4206
)

type gameSetupWindowSlots struct {
	help                    *gui.Window
	connectionDialog_7131E8 *gui.Window // GAME.EXE 0049C834 stores the active connection dialog.
}

var gameSetupWindows, _ = alloc.New(gameSetupWindowSlots{})

func storeGUIWindowReference(slot **gui.Window, win *gui.Window) {
	*slot = win
	win.AddCleanup(func() {
		if *slot == win {
			*slot = nil
		}
	})
}

var (
	motdRoot, motdList *gui.Window
	motdWindowProcC    unsafe.Pointer
)

func Nox_xxx_guiMotdLoad_4465C0() unsafe.Pointer {
	root := Nox_new_window_from_file("motd.wnd", motdWindowProc_4466C0)
	storeGUIWindowReference(&motdRoot, root)
	if root == nil {
		return nil
	}
	if motdWindowProcC != nil {
		root.SetMessageProcC(motdWindowProcC)
	}
	list := root.ChildByID(motdListID)
	storeGUIWindowReference(&motdList, list)
	if list == nil {
		return nil
	}
	widget := (*gui.ScrollListBoxData)(list.WidgetData)
	slider := Nox_xxx_gLoadImg("UISlider").C()
	lit := Nox_xxx_gLoadImg("UISliderLit").C()
	scrollbar := root.ChildByID(motdScrollbarID)
	up := root.ChildByID(motdScrollUpID)
	down := root.ChildByID(motdScrollDownID)
	if widget == nil || scrollbar == nil || up == nil || down == nil || scrollbar.LastChildPtr == nil {
		return nil
	}
	scrollbar.LastChildPtr.SizeVal = image.Pt(16, 10)
	gui.SetChildButtonImages_4B5700(scrollbar, nil, nil, slider, lit, lit)
	scrollbar.DrawData().Window = list
	up.DrawData().Window = list
	down.DrawData().Window = list
	widget.ScrollSlider, widget.ScrollUpButton, widget.ScrollDownButton = scrollbar.C(), up.C(), down.C()
	gui.SetScrollListBoxTextMode(list)
	return root.C()
}

func motdWindowProc_4466C0(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() == gui.EventControlActivated {
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundButtonPress, 100)
		closeMOTD()
	}
	return nil
}

func game1ByteWide(text string) ([]uint16, func()) {
	wide, free := alloc.Make([]uint16{}, len(text)+1)
	for i := range len(text) {
		wide[i] = uint16(text[i])
	}
	return wide, free
}

func appendMOTDLine(list *gui.Window, line string) uintptr {
	text, free := game1ByteWide(line)
	defer free()
	ev := gui.AsWindowPointerEvent(gui.EventListAddText, unsafe.Pointer(&text[0]), ^uintptr(0))
	if response := list.DispatchWindowMessage(ev); response != nil {
		return response.EventRespC()
	}
	return 0
}

func closeMOTD() bool {
	root, list := motdRoot, motdList
	if root == nil || list == nil || root.GetFlags().IsHidden() {
		return false
	}
	root.GUI().Focus(nil)
	root.Hide()
	root.Flags &^= gui.StatusEnabled
	list.Flags &^= gui.StatusEnabled
	list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	return true
}

func ClientMOTDRequested_69E068() bool {
	return memmap.Uint32(incomingTransferBase, ClientMOTDRequestedOffset_69E068) != 0
}

func clientMOTDVisible_446950() bool {
	return motdRoot != nil && !motdRoot.GetFlags().IsHidden()
}

func ShowClientMOTD_4467F0() {
	if EscapeMenuVisible_446360() != 0 || (*legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 && noxflags.HasGame(noxflags.GameModeChat)) {
		return
	}
	root, list := motdRoot, motdList
	if !noxflags.HasEngine(noxflags.EngineNoRendering) && root != nil && list != nil &&
		root.GetFlags().IsHidden() && HasModalDialog_44A4A0() == 0 && gameSetupWindows.help == nil && gameSetupWindows.connectionDialog_7131E8 == nil {
		root.ShowModal()
		if other := root.GUI().ChildByID(motdAssociatedWindowID); other != nil {
			other.ShowModal()
		}
		root.Flags |= gui.StatusEnabled
		list.Flags |= gui.StatusEnabled
		appendMOTDLines(list, alloc.GoStringS(incomingTransferPayload_4464F0(ClientMOTDTransferSlot)))
		root.GUI().Focus(root.ChildByID(motdFocusID))
	}
	*memmap.PtrUint32(incomingTransferBase, ClientMOTDRequestedOffset_69E068) = 0
}

// splitClientMOTDLine_4466F0 consumes CRLF as one terminator within the received span.
func splitClientMOTDLine_4466F0(text string) (line, rest string) {
	end := strings.IndexAny(text, "\r\n")
	if end < 0 {
		return text, ""
	}
	next := end + 1
	if text[end] == '\r' && next < len(text) && text[next] == '\n' {
		next++
	}
	return text[:end], text[next:]
}

func appendMOTDLines(list *gui.Window, text string) {
	for len(text) != 0 {
		line, rest := splitClientMOTDLine_4466F0(text)
		if line == "" {
			// GAME.EXE 004468D8 displays a terminated empty line as one space.
			line = " "
		}
		appendMOTDLine(list, line)
		text = rest
	}
}

func ConsoleShowMOTD(_, count int, _ func(int) *uint16) bool {
	if count != 2 {
		return false
	}
	ShowClientMOTD_4467F0()
	return true
}
