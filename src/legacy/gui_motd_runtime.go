package legacy

import (
	"image"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// GAME.EXE 004360BF checks this request before showing the message of the day.
const ClientMOTDRequestedOffset_69E068 = 0x69E068 - 0x5D4594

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
	root := Nox_new_window_from_file("motd.wnd", motdWindowProc)
	storeGUIWindowReference(&motdRoot, root)
	if root == nil {
		return nil
	}
	if motdWindowProcC != nil {
		root.SetMessageProcC(motdWindowProcC)
	}
	list := root.ChildByID(4203)
	storeGUIWindowReference(&motdList, list)
	if list == nil {
		return nil
	}
	widget := (*gui.ScrollListBoxData)(list.WidgetData)
	slider := Nox_xxx_gLoadImg("UISlider").C()
	lit := Nox_xxx_gLoadImg("UISliderLit").C()
	thumb := root.ChildByID(4204)
	down := root.ChildByID(4205)
	up := root.ChildByID(4206)
	if widget == nil || thumb == nil || down == nil || up == nil || thumb.LastChildPtr == nil {
		return nil
	}
	thumb.LastChildPtr.SizeVal = image.Pt(16, 10)
	gui.SetChildButtonImages_4B5700(thumb, nil, nil, slider, lit, lit)
	thumb.DrawData().Window = list
	down.DrawData().Window = list
	up.DrawData().Window = list
	widget.ScrollSlider, widget.ScrollUpButton, widget.ScrollDownButton = thumb.C(), down.C(), up.C()
	gui.SetScrollListBoxTextMode(list)
	return root.C()
}

func motdWindowProc(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() == 16391 {
		Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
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

func appendMOTDLine(line string) uintptr {
	text, free := game1ByteWide(line)
	defer free()
	ev := gui.AsWindowPointerEvent(16397, unsafe.Pointer(&text[0]), ^uintptr(0))
	if response := motdList.DispatchWindowMessage(ev); response != nil {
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
	list.DispatchWindowMessage(gui.AsWindowEvent(16399, 0, 0))
	return true
}

func ShowClientMOTD_4467F0() {
	if EscapeMenuVisible_446360() != 0 || (*legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 && noxflags.HasGame(noxflags.GameModeChat)) {
		return
	}
	root, list := motdRoot, motdList
	if !noxflags.HasEngine(noxflags.EngineNoRendering) && root != nil && list != nil &&
		root.GetFlags().IsHidden() && HasModalDialog_44A4A0() == 0 && gameSetupWindows.help == nil && gameSetupWindows.connectionDialog_7131E8 == nil {
		root.ShowModal()
		if other := root.GUI().ChildByID(4100); other != nil {
			other.ShowModal()
		}
		root.Flags |= gui.StatusEnabled
		list.Flags |= gui.StatusEnabled
		if p := IncomingTransferBuffer_69E05C(ClientMOTDTransferSlot); p != nil {
			text := alloc.GoString((*byte)(p))
			for len(text) != 0 {
				end := strings.IndexAny(text, "\r\n")
				if end < 0 {
					appendMOTDLine(text)
					break
				}
				line := text[:end]
				n := end + 1
				if text[end] == '\r' && n < len(text) && text[n] == '\n' {
					n++
				}
				text = text[n:]
				if line == "" {
					line = " "
				}
				appendMOTDLine(line)
			}
		}
		root.GUI().Focus(root.ChildByID(4202))
	}
	*memmap.PtrUint32(0x5D4594, ClientMOTDRequestedOffset_69E068) = 0
}

func ConsoleShowMOTD(_, count int, _ func(int) *uint16) bool {
	if count != 2 {
		return false
	}
	ShowClientMOTD_4467F0()
	return true
}
