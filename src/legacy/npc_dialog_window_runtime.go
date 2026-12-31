package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	NPCDialogVoiceFileOffset_6E4A44 = 1115312 // GAME.EXE 0047A06C passes this slot to string lookup.
	npcDialogChoiceOffset_6E6A50    = 1123516
)

var npcDialogWindow_6E6A58 *gui.Window
var npcDialogProcC, npcDialogTooltipC unsafe.Pointer

func NPCDialogWindow_6E6A58() *gui.Window { return npcDialogWindow_6E6A58 }
func CreateNPCDialogWindow_4799A0() int   { return bool2int(createNPCDialogWindow()) }
func DestroyNPCDialogWindow_479D10()      { destroyNPCDialogWindow() }

func closeNPCDialogChoice_479950() bool {
	win := npcDialogWindow_6E6A58
	if win == nil || win.GetFlags().IsHidden() {
		return false
	}
	npcDialogSendResponse(0)
	return true
}

func createNPCDialogWindow() bool {
	*memmap.PtrUint32(0x5D4594, 1107052) = uint32(noxcolor.RGB5551Color(240, 128, 64).Color32())
	root := Nox_new_window_from_file("Dialog.wnd", npcDialogWindowProc)
	npcDialogWindow_6E6A58 = root
	if root == nil {
		return false
	}
	root.AddCleanup(func() {
		if npcDialogWindow_6E6A58 == root {
			npcDialogWindow_6E6A58, clientUIWords.npcDialogActive_6E6A54 = nil, 0
		}
	})
	if npcDialogProcC != nil {
		root.SetMessageProcC(npcDialogProcC)
	}
	root.SetInputProc(handleNPCDialogPointerEvent_479BE0)
	root.SetDraw(drawNPCDialogBackground_479CB0)
	if npcDialogTooltipC != nil {
		root.SetTooltipFunc(npcDialogTooltipC)
	} else {
		root.SetTooltip(ignoreNPCDialogTooltip_479D00)
	}

	slider, up, down := root.ChildByID(3904), root.ChildByID(3903), root.ChildByID(3902)
	list, done := root.ChildByID(gui.NPCDialogTextListID), root.ChildByID(gui.NPCDialogDoneButtonID)
	if slider == nil || up == nil || down == nil || done == nil || list == nil || list.WidgetData == nil {
		destroyClientWindow(root)
		npcDialogWindow_6E6A58 = nil
		return false
	}
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	lit := Nox_xxx_gLoadImg("UISliderLit").C()
	normal := Nox_xxx_gLoadImg("UISlider").C()
	gui.SetChildButtonImages_4B5700(slider, nil, nil, normal, lit, lit)
	slider.DrawData().Window, up.DrawData().Window, down.DrawData().Window = list, list, list
	data.ScrollSlider, data.ScrollUpButton, data.ScrollDownButton = slider.C(), up.C(), down.C()
	gui.SetScrollListBoxTextMode(list)
	done.SetDraw(drawNPCDialogDoneButton_479C40)
	root.SetEnabled(false)
	root.Hide()
	clientUIWords.npcDialogActive_6E6A54 = 0
	return true
}

func handleNPCDialogPointerEvent_479BE0(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event != nil {
		// GAME.EXE 00479C2C checks down, drag-end and up for all three
		// buttons. The modal dialog consumes both hits and misses.
		switch event.EventCode() {
		case 5, 6, 7, 9, 10, 11, 13, 14, 15:
			pos, _ := event.EventArgsC()
			_ = win.ContainsScreenPoint(image.Pt(int(uint16(pos)), int(uint16(pos>>16))))
		}
	}
	return gui.RawEventResp(1)
}

func ignoreNPCDialogTooltip_479D00(*gui.Window, *gui.WindowData, uintptr) {}

func npcDialogWindowProc(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() != 0x4007 {
		return nil
	}
	word, _ := event.EventArgsC()
	button := AsWindowP(alloc.PointerFromNativeWord(word))
	return gui.RawEventResp(gui.NPCDialogProc479B00(event.EventCode(), button, npcDialogRuntime479B00()))
}

func drawNPCDialogDoneButton_479C40(win *gui.Window, draw *gui.WindowData) int {
	frame := byte(GetClient().GetInputSeq())
	if !Dialogs.DialogAudioActive_44D930() && frame&0x7f < 30 && frame&8 != 0 {
		origin, size := win.GlobalPos(), win.Size()
		drawRectangleRayHalo_49CD30(int32(origin.X), int32(origin.Y), int32(size.X), int32(size.Y)-2, memmap.Int32(0x5D4594, 1107052), 4)
	}
	return gui.DrawButtonWithoutImage_4A81D0(win, draw)
}

func drawNPCDialogBackground_479CB0(_ *gui.Window, draw *gui.WindowData) int {
	pos := image.Pt(int(clientDisplayStorageNative.width)-seat.DefaultWidth, int(clientDisplayStorageNative.height)-seat.DefaultHeight)
	render := GetClient().R2()
	render.DrawImageAt(render.GetBag().AsImage(draw.BgImageHnd), pos)
	return 1
}

func destroyNPCDialogWindow() {
	destroyClientWindow(npcDialogWindow_6E6A58)
	npcDialogWindow_6E6A58, clientUIWords.npcDialogActive_6E6A54 = nil, 0
}

func npcDialogRuntime479B00() gui.NPCDialogRuntime479B00 {
	return gui.NPCDialogRuntime479B00{
		Paused: BookRewardActive_45D9B0,
		ClickSound: func() {
			Nox_xxx_clientPlaySoundSpecial_452D80(sound.ID(766), 100)
		},
		Done: func() { closeNPCDialogChoice_479950() },
		Repeat: func() {
			// Use the same native pointer slot as showNPCDialog_479D30. The
			// packed PE32 DWORD is neither this slot nor a host-width pointer.
			file := (*byte)(*memmap.PtrPtr(0x5D4594, NPCDialogVoiceFileOffset_6E4A44))
			Dialogs.QueueDialogFileRef_44D900(file, 100)
		},
		Answer: npcDialogSendResponse,
	}
}

func npcDialogSendResponse(choice byte) {
	*memmap.PtrUint8(0x5D4594, npcDialogChoiceOffset_6E6A50) = choice
	packet := [3]byte{byte(netmsg.MSG_DIALOG), 2, choice}
	GetServer().S().NetList.AddToMsgListCli(ntype.PlayerInd(31), netlist.Kind0, packet[:])
}

func drawRectangleRayHalo_49CD30(x, y, width, height, color, level int32) {
	if width == 0 || height == 0 {
		return
	}
	r := GetClient().R2()
	draw := r.Data()
	right, bottom := x+width, y+height
	if draw.Clip() {
		clip := draw.ImageClipBounds()
		if max(int(x), clip.Min.X) >= min(int(right), clip.Max.X) ||
			max(int(y), clip.Min.Y) >= min(int(bottom), clip.Max.Y) {
			return
		}
	}
	rgb := noxrender.SplitColor(noxcolor.RGBA5551(color))
	draw.SetParticleColor_433F10(noxrender.RGB{R: int(rgb.R), G: int(rgb.G), B: int(rgb.B)})
	draw.SetParticleRadius_434080(int(level))
	line := func(x0, y0, x1, y1 int32) {
		r.AddPoint(image.Pt(int(x0), int(y0)))
		r.AddPoint(image.Pt(int(x1), int(y1)))
		r.DrawGlowLine_49ED80(64)
	}
	line(x, y, right-1, y)
	line(right, y, right, bottom-1)
	line(right, bottom, x, bottom)
	line(x, bottom-1, x, y+1)
}
