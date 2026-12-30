package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	clientChatSettingsOffset_6D853C = 0x6D853C - 0x5D4594
	clientChatEntryID               = 9201
	clientChatCompositionStart      = 0x200 / 2 // PE32 WCHAR index in the entry buffer at 006D8534.
)

type clientChatSettings struct {
	teamOnly int32         // PE32 +0x00 (006D853C), written at 0046A497.
	anchor   ntype.Point32 // PE32 +0x04 (006D8540) and +0x08 (006D8544), initialized at 0046A744 and 0046A75F.
}

func clientChatSettings_6D853C() *clientChatSettings {
	return memmap.PtrT[clientChatSettings](0x5D4594, clientChatSettingsOffset_6D853C)
}

var (
	clientChatRoot                              *gui.Window // PE32 006D852C. GuiChat.wnd root stored at 0046A76D.
	clientChatEntry                             *gui.Window // PE32 006D8530. Entry 9201 stored at 0046A79F.
	clientChatActive_6D8538, _                  = alloc.New(uint32(0))
	clientChatWindowProcC, clientChatEntryProcC unsafe.Pointer
	clientChatEntryDrawC_46A5D0                 unsafe.Pointer
)

// ClientChatActive_6D8538 reads the original chat input visibility flag.
func ClientChatActive_6D8538() int { return int(*clientChatActive_6D8538) }

func clientChatEntryData() *gui.EntryFieldData {
	if clientChatEntry == nil {
		return nil
	}
	return (*gui.EntryFieldData)(clientChatEntry.WidgetData)
}

func Nox_client_chatStart_46A430(team int) {
	if noxflags.HasGame(noxflags.GameModeCoop) || *clientChatActive_6D8538 != 0 {
		return
	}
	data := clientChatEntryData()
	if data == nil {
		return
	}
	data.Text[0] = 0
	data.TextLengths &^= 0xffff
	root := clientChatRoot
	root.ShowModal()
	root.StackPush()
	GetClient().Cli().GUI.Focus(clientChatEntry)
	*clientChatActive_6D8538 = 1
	clientChatSettings_6D853C().teamOnly = int32(team)
}

func clientChatMessage(text []uint16, narrow, team bool, code, x, y uint16) *noxnet.MsgText {
	for len(text) != 0 && text[0] == ' ' {
		text = text[1:]
	}
	if len(text) == 0 {
		return nil
	}
	const utf16Flag = noxnet.TextFlags(4)
	flag, stride := utf16Flag, 2
	if narrow {
		flag, stride = noxnet.TextUTF8, 1
	}
	if team {
		flag |= noxnet.TextTeam
	}
	size := byte(len(text) + 1)
	data := make([]byte, stride*int(size))
	for i, unit := range text[:min(len(text), int(size))] {
		if narrow {
			data[i] = byte(unit)
		} else {
			binary.LittleEndian.PutUint16(data[2*i:], unit)
		}
	}
	return &noxnet.MsgText{NetCode: code, Flags: flag, PosX: x, PosY: y, Size: size, Data: data}
}

func sendClientChat_46A4B0(ptr *uint16, team bool) uintptr {
	code := clientPlayerNetCode
	drawable := GetClient().Cli().Objs.ByNetCodeDynamic(int(int32(code)))
	var x, y uint16 = 0xffff, 0xffff
	if drawable != nil {
		x, y = uint16(drawable.WorldPosition.X), uint16(drawable.WorldPosition.Y)
	}
	n := alloc.StrLen(ptr)
	if n == 0 {
		return 0
	}
	units := unsafe.Slice(ptr, n)
	message := clientChatMessage(units, cliCanTalkNative4100F0(ptr) != 0, team, uint16(code), x, y)
	if message == nil {
		return uintptr(n)
	}
	packet, err := netmsg.Append(nil, message)
	if err != nil {
		return 0
	}
	return uintptr(bool2int(GetServer().S().NetList.AddToMsgListCli(ntype.PlayerInd(31), netlist.Kind(0), packet)))
}

// layoutClientChatEntry_46A5D0 centers the chat entry after measuring both text blocks.
// GAME.EXE PE32 file offset 0x06A5D0.
func layoutClientChatEntry_46A5D0(win *gui.Window) bool {
	if clientChatRoot == nil || clientChatEntryData() == nil {
		return false
	}
	clientChatRoot.ShowModal()
	front := GetClient()
	front.Cli().GUI.Focus(clientChatEntry)
	render := front.R2()
	data := clientChatEntryData()
	if data == nil {
		return false
	}
	// 0046A5F5 and 0046A608 resolve the entry storage separately for the two measurements.
	committedSize, _ := measureWrappedTextNative_43F840(render, nil, &data.Text[0], 0, noxrender.TextPlain)
	data = clientChatEntryData()
	if data == nil {
		return false
	}
	var compositionSize image.Point
	if preview, usesPreview := gui.EntryFieldIMEPreview(clientChatEntry); usesPreview {
		compositionSize = render.GetStringSizeWrapped(nil, preview, 0)
	} else {
		compositionSize, _ = measureWrappedTextNative_43F840(render, nil, &data.Text[clientChatCompositionStart], 0, noxrender.TextPlain)
	}
	root := clientChatRoot // 0046A652 reloads the root after measuring both blocks.
	if root == nil {
		return false
	}
	width := min(320, max(100, int32(committedSize.X+compositionSize.X)+10))
	root.SetPos(image.Pt(int((clientDisplayStorageNative.width-width)/2), int(int32(root.Offs().Y))))
	win.SetSize(image.Pt(int(width), 20))
	return true
}

func drawClientChatEntry_46A5D0(win *gui.Window, data *gui.WindowData) int {
	if !layoutClientChatEntry_46A5D0(win) {
		return 0
	}
	return gui.EntryFieldDraw(win, data)
}

func closeClientChat_46A6A0() bool {
	root := clientChatRoot
	if root == nil || root.GetFlags().IsHidden() {
		return false
	}
	entry := clientChatEntry
	g := GetClient().Cli().GUI
	if g.Focused() == entry {
		g.Focus(nil)
	}
	root.StackPop()
	root.Hide()
	root.Flags &^= gui.StatusEnabled
	if entry != nil {
		entry.Flags &^= gui.StatusEnabled
	}
	g.ViewportMarginsDirty_973F78 = 1
	*clientChatActive_6D8538 = 0
	return true
}

func clientChatRootProc(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	handleClientChatEvent_46A820(event.EventCode())
	return nil
}

func handleClientChatEvent_46A820(event int) {
	if event != gui.EventEntryCommit {
		return
	}
	if data := clientChatEntryData(); data != nil && uint16(data.TextLengths) != 0 {
		sendClientChat_46A4B0(&data.Text[0], clientChatSettings_6D853C().teamOnly != 0)
	}
	closeClientChat_46A6A0()
}

func handleClientChatEntry_46A7E0(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() != 21 {
		return gui.EntryFieldProc(win, event)
	}
	key, pressed := event.EventArgsC()
	if key != 1 {
		return gui.EntryFieldProc(win, event)
	}
	if pressed == 2 && memmap.Uint32(0x5D4594, InGameHUDHiddenOffset_6E0174) == 0 && Nox_video_inFadeTransition_44E0D0() == 0 {
		cancelQuickbarInputDrag()
		closeClientChat_46A6A0()
	}
	return gui.RawEventResp(1)
}

func CreateClientChatWindow_46A730() unsafe.Pointer {
	x, y := clientDisplayStorageNative.width/2, 2*clientDisplayStorageNative.height/3
	clientChatSettings_6D853C().anchor = ntype.Point32{X: x, Y: y}
	root := Nox_new_window_from_file("GuiChat.wnd", clientChatRootProc)
	clientChatRoot = root
	if root == nil {
		return nil
	}
	if clientChatWindowProcC != nil {
		root.SetMessageProcC(clientChatWindowProcC)
	}
	root.AddCleanup(func() {
		if clientChatRoot == root {
			resetClientChatWindow()
		}
	})
	root.SetPos(image.Pt(int(x), int(y)))
	root.OnCanvasResize(func(previous, size image.Point) {
		before := image.Pt(previous.X/2, 2*previous.Y/3)
		pos := image.Pt(size.X/2, 2*size.Y/3)
		clientChatSettings_6D853C().anchor = ntype.Point32{X: int32(pos.X), Y: int32(pos.Y)}
		root.SetPos(root.Offs().Add(pos.Sub(before)))
	})
	entry := root.ChildByID(clientChatEntryID)
	storeGUIWindowReference(&clientChatEntry, entry)
	if entry == nil {
		return nil
	}
	// GAME.EXE installs the layout and draw callback at 0046A7AF (PE32 0x06A7AF).
	if clientChatEntryDrawC_46A5D0 != nil {
		entry.SetDrawC(clientChatEntryDrawC_46A5D0)
	} else {
		entry.SetDraw(drawClientChatEntry_46A5D0)
	}
	if clientChatEntryProcC != nil {
		entry.SetInputProcC(clientChatEntryProcC)
	} else {
		entry.SetInputProc(handleClientChatEntry_46A7E0)
	}
	return root.C()
}

func resetClientChatWindow() {
	clientChatRoot, clientChatEntry = nil, nil
	*clientChatActive_6D8538 = 0
	clientChatSettings_6D853C().teamOnly = 0
}

func destroyClientChatWindow_46A860() int32 {
	var result int32
	if root := clientChatRoot; root != nil {
		if GetClient().Cli().GUI.OwnsWindow(root) {
			root.Destroy()
		} else {
			result = -2
		}
	}
	resetClientChatWindow()
	return result
}

func DestroyClientChatWindow_46A860() { destroyClientChatWindow_46A860() }

func Nox_xxx_cmdSayDo_46A4B0(input string, team int) {
	text, free := alloc.CString16(input)
	defer free()
	sendClientChat_46A4B0(text, int32(team) != 0)
}
