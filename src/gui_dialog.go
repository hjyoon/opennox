package opennox

import (
	"image"
	"strings"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	guiDialogID           = 4000
	guiDialogOKID         = 4001
	guiDialogCancelID     = 4002
	guiDialogTextEntry1ID = 4003
	guiDialogTextEntry2ID = 4008
	guiDialogTextID       = 4004
	guiDialogTitleID      = 4005
	guiDialogNoID         = 4006
	guiDialogYesID        = 4007
	guiDialogDisconnectID = 4009
	guiDialogHelpID       = 4010
)

const modalDialogFlagsOffset_69F0B4 = 830240

var (
	activeModalDialog_69F0A4          *gui.Window
	modalDialogOwner_69F0A8           *gui.Window
	modalDialogDismissFocus_69F0AC    *gui.Window
	modalDialogPreviousCapture_69F0B0 *gui.Window
	modalDialogConfirm_69F0A0         func()
	modalDialogCancel_69F09C          func()
)

func hasModalDialogLegacy_44A4A0() int {
	return bool2int(activeModalDialog_69F0A4 != nil)
}

func hasModalDialog_44A4A0() bool {
	return activeModalDialog_69F0A4 != nil
}

func winNewDialogID(win *gui.Window, id strman.ID, file string) {
	str := strMan.GetStringInFile(id, file)
	NewDialogWindow(win, "", str, 0, nil, nil)
}

// NewDialogWindow opens or updates the modal dialog from GAME.EXE 00449A10.
func NewDialogWindow(owner *gui.Window, title string, text string, flags gui.DialogFlags, confirm, cancel func()) {
	dialogGUI := owner.GUI()
	if dialogGUI == nil {
		dialogGUI = noxClient.GUI
	}
	if activeModalDialog_69F0A4 != nil && modalDialogCancel_69F09C != nil {
		modalDialogCancel_69F09C()
	}
	modalDialogOwner_69F0A8 = owner
	modalDialogDismissFocus_69F0AC = nil
	modalDialogConfirm_69F0A0 = confirm
	modalDialogCancel_69F09C = cancel
	if activeModalDialog_69F0A4 != nil {
		setModalDialogFlags_449EA0(flags)
		if title != "" {
			setModalDialogTitle_449E00(title)
		}
		if text != "" {
			setModalDialogText_449E30(text)
		}
		return
	}
	*memmap.PtrUint32(0x5D4594, modalDialogFlagsOffset_69F0B4) = 0
	lang := strMan.Lang()
	if dialogGUI.Render().FontHeight(nil) > 10 {
		lang = 2
	}
	wfile := "dlg.wnd"
	_ = lang
	// TODO: check array at 0x587000, 112976 + 4 * lang
	//if lang == xxx {
	//	wfile = "ldlg.wnd"
	//}
	dialog := newWindowFromFile(dialogGUI, wfile, handleModalDialogEvent_449CA0)
	activeModalDialog_69F0A4 = dialog
	if dialog == nil {
		return
	}
	dialog.SetFunc93(handleModalDialogKey_449BE0)
	dialog.ChildByID(guiDialogTextEntry1ID).SetFunc93(handleModalDialogEntry_449C30)
	dialog.ChildByID(guiDialogTextEntry2ID).SetFunc93(handleModalDialogEntry_449C30)
	if title != "" {
		dialog.ChildByID(guiDialogTitleID).Func94(&gui.StaticTextSetText{Str: title, Val: -1})
	}
	if text != "" {
		dialog.ChildByID(guiDialogTextID).Func94(&gui.StaticTextSetText{Str: text, Val: -1})
	}
	dialog.SetParent(nil)
	dialog.ShowModal()
	dialog.StackPush()
	viewportSize := videoGetWindowSize()
	dialogSize := dialog.Size()
	dialog.SetPos(image.Pt((viewportSize.X-dialogSize.X)/2, (viewportSize.Y-dialogSize.Y)/2))
	setModalDialogFlags_449EA0(flags)
	previousCapture := dialogGUI.Captured()
	modalDialogPreviousCapture_69F0B0 = previousCapture
	if previousCapture != nil {
		previousCapture.Capture(false)
	}
}

func setModalDialogTitle_449E00(title string) int {
	titleControl := activeModalDialog_69F0A4.ChildByID(4005)
	return gui.EventRespInt(titleControl.Func94(&gui.StaticTextSetText{Str: title, Val: -1}))
}

func setModalDialogText_449E30(text string) int {
	textControl := activeModalDialog_69F0A4.ChildByID(4004)
	return gui.EventRespInt(textControl.Func94(&gui.StaticTextSetText{Str: text, Val: -1}))
}

func modalDialogEntryTextPointer_449E60(entrySelector int8) uintptr {
	resp := modalDialogEntryTextResponse_449E60(entrySelector)
	if resp == nil {
		return 0
	}
	return resp.EventRespC()
}

func modalDialogEntryTextResponse_449E60(entrySelector int8) gui.WindowEventResp {
	var entry *gui.Window
	if entrySelector >= 0 {
		entry = activeModalDialog_69F0A4.ChildByID(guiDialogTextEntry1ID)
	} else {
		entry = activeModalDialog_69F0A4.ChildByID(guiDialogTextEntry2ID)
	}
	return entry.Func94(gui.AsWindowEvent(gui.EventEntryGetData, 0, 0))
}

func setModalDialogFlags_449EA0(flags gui.DialogFlags) {
	changedFlags := flags ^ gui.DialogFlags(*memmap.PtrUint16(0x5D4594, modalDialogFlagsOffset_69F0B4))
	if changedFlags.Has(gui.DialogOKButton) {
		activeModalDialog_69F0A4.ChildByID(guiDialogOKID).ToggleHidden()
	}
	if changedFlags.Has(gui.DialogCancelButton) {
		activeModalDialog_69F0A4.ChildByID(guiDialogCancelID).ToggleHidden()
	}
	if changedFlags.Has(gui.DialogDisconnectButton) {
		activeModalDialog_69F0A4.ChildByID(guiDialogDisconnectID).ToggleHidden()
	}
	if changedFlags.Has(gui.DialogHelpButton) {
		activeModalDialog_69F0A4.ChildByID(guiDialogHelpID).ToggleHidden()
	}
	if changedFlags.Has(gui.DialogYesButton) {
		activeModalDialog_69F0A4.ChildByID(guiDialogYesID).ToggleHidden()
	}
	if changedFlags.Has(gui.DialogNoButton) {
		activeModalDialog_69F0A4.ChildByID(guiDialogNoID).ToggleHidden()
	}
	if changedFlags.Has(gui.DialogTextEntry1) {
		activeModalDialog_69F0A4.ChildByID(guiDialogTextEntry1ID).ToggleHidden()
	}
	if changedFlags.Has(gui.DialogTextEntry2) {
		activeModalDialog_69F0A4.ChildByID(guiDialogTextEntry2ID).ToggleHidden()
	}
	if flags.Has(gui.DialogLockMouse) {
		off := activeModalDialog_69F0A4.Offs()
		end := activeModalDialog_69F0A4.End()
		noxClient.SetMouseBounds(image.Rect(off.X, off.Y, end.X, end.Y))
	} else {
		sz := videoGetWindowSize()
		noxClient.SetMouseBounds(image.Rect(0, 0, sz.X-1, sz.Y-1))
	}
	*memmap.PtrUint32(0x5D4594, modalDialogFlagsOffset_69F0B4) = uint32(flags)
}

func clearModalDialogFlags_44A200(flags gui.DialogFlags) {
	if flags.Has(gui.DialogOKButton) {
		activeModalDialog_69F0A4.ChildByID(4001).Hide()
	}
	if flags.Has(gui.DialogCancelButton) {
		activeModalDialog_69F0A4.ChildByID(4002).Hide()
	}
	if flags.Has(gui.DialogDisconnectButton) {
		activeModalDialog_69F0A4.ChildByID(4009).Hide()
	}
	if flags.Has(gui.DialogHelpButton) {
		activeModalDialog_69F0A4.ChildByID(4010).Hide()
	}
	if flags.Has(gui.DialogYesButton) {
		activeModalDialog_69F0A4.ChildByID(4007).Hide()
	}
	if flags.Has(gui.DialogNoButton) {
		activeModalDialog_69F0A4.ChildByID(4006).Hide()
	}
	if flags.Has(gui.DialogTextEntry1) {
		activeModalDialog_69F0A4.ChildByID(4003).Hide()
	}
	if flags.Has(gui.DialogTextEntry2) {
		activeModalDialog_69F0A4.ChildByID(4008).Hide()
	}
	if flags.Has(gui.DialogLockMouse) {
		noxClient.SetMouseBounds(image.Rect(0, 0, nox_win_width-1, nox_win_height-1))
	}
	*memmap.PtrUint32(0x5D4594, modalDialogFlagsOffset_69F0B4) &^= uint32(flags)
}

func handleModalDialogKey_449BE0(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	default:
		return nil
	case gui.WindowKeyPress:
		switch ev.Key {
		case keybind.KeyEsc:
			return gui.RawEventResp(1)
		case keybind.KeySpace:
			mpos := noxClient.GetMousePos()
			win.Func93(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN, Pos: mpos})
		}
		return nil
	}
}

func handleModalDialogEntry_449C30(entry *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case gui.WindowKeyPress:
		if ev.Key == keybind.KeyEnter {
			dialog := activeModalDialog_69F0A4
			okButton := dialog.ChildByID(guiDialogOKID)
			if okButton.GetFlags().IsEnabled() && !okButton.GetFlags().IsHidden() {
				dialog.Func94(&WindowControlActivated{Control: okButton})
			}
		}
	}
	return legacy.Nox_xxx_wndEditProc_487D70(entry, ev)
}

func handleModalDialogEvent_449CA0(window *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	default:
		return nil
	case gui.WindowFocus:
		return gui.RawEventResp(1)
	case *WindowControlActivated:
		switch ev.Control.ID() {
		case guiDialogOKID, guiDialogYesID: // OK or Yes
			if memmap.Uint8(0x5D4594, modalDialogFlagsOffset_69F0B4)&0x20 != 0 {
				activeModalDialog_69F0A4.StackPop()
			}
			modalDialogOwner_69F0A8.Func94(ev)
			if modalDialogConfirm_69F0A0 != nil {
				modalDialogConfirm_69F0A0()
			}
			if memmap.Uint8(0x5D4594, modalDialogFlagsOffset_69F0B4)&0x20 == 0 {
				return nil
			}
			dismissActiveDialog_44A400()
		case guiDialogCancelID, guiDialogNoID: // Cancel or No
			if memmap.Uint8(0x5D4594, modalDialogFlagsOffset_69F0B4)&0x20 != 0 {
				activeModalDialog_69F0A4.StackPop()
			}
			modalDialogOwner_69F0A8.Func94(ev)
			if modalDialogCancel_69F09C != nil {
				modalDialogCancel_69F09C()
			}
			if memmap.Uint8(0x5D4594, modalDialogFlagsOffset_69F0B4)&0x20 == 0 {
				return nil
			}
			dismissActiveDialog_44A400()
		case guiDialogDisconnectID: // Disconnect
			changeWOLState_41E300(9)
			v5 := legacy.WOLState_41E2F0()
			legacy.EnqueueWOLStateEvent_41DA70(v5, 8)
			clearModalDialogFlags_44A200(gui.DialogDisconnectButton)
			dismissActiveDialog_44A400()
		case guiDialogHelpID: // Help
			modalDialogOwner_69F0A8.Func94(ev)
		}
		return nil
	}
}

func cancelModalDialog_44A4E0() int {
	if !hasModalDialog_44A4A0() {
		return 0
	}
	cancelButton := activeModalDialog_69F0A4.ChildByID(4002)
	activeModalDialog_69F0A4.Func94(&WindowControlActivated{Control: cancelButton})
	return 1
}

func restoreModalDialog_44A4B0() {
	if activeModalDialog_69F0A4 != nil {
		activeModalDialog_69F0A4.ShowModal()
	}
}

func setModalDialogFont_44A360(useLargeFont int) {
	fontName := noxfont.DefaultName
	if useLargeFont == 1 {
		fontName = noxfont.LargeName
	}
	font := noxClient.r.Fonts.FontPtrByName(fontName)
	activeModalDialog_69F0A4.ChildByID(guiDialogTitleID).DrawData().SetFont(font)
	activeModalDialog_69F0A4.ChildByID(guiDialogTextID).DrawData().SetFont(font)
}

func guiCloseNPCDialog() {
	root := legacy.Get_dword_5d4594_1123524()
	sub := root.ChildByID(3901)
	sub.Func94(gui.AsWindowEvent(0x400F, 0, 0))
	legacy.Nox_xxx_wnd_46ABB0(root, 0)
	root.SetHidden(true)
	legacy.Dialogs.ClearDialogRequest_44D8F0()
	legacy.Set_dword_5d4594_1123520(0)
	if !nox_client_renderGUI_80828 && memmap.Uint32(0x587000, 153436) == 1 {
		nox_client_renderGUI_80828 = true
	}
}

func guiOpenNPCDialogID(title string, snd sound.ID, str strman.ID, pic string, flags server.DialogFlags) {
	guiNPCDialogSetTextID(str)
	guiOpenNPCDialogRaw(title, snd, pic, flags)
}

func guiOpenNPCDialog(title string, snd sound.ID, str string, pic string, flags server.DialogFlags) {
	guiNPCDialogSetText(str)
	guiOpenNPCDialogRaw(title, snd, pic, flags)
}

func guiOpenNPCDialogRaw(title string, snd sound.ID, pic string, flags server.DialogFlags) {
	c := noxClient
	root := legacy.Get_dword_5d4594_1123524()
	legacy.HideEscapeMenu_445C20()
	root.SetPos(videoGetWindowSize().Sub(root.Size()))
	img := nox_xxx_gLoadImg(pic)
	root.ChildByID(3905).DrawData().SetBackgroundImage(img)
	root.ChildByID(3910).Func94(&gui.StaticTextSetText{Str: title})
	v8 := root.ChildByID(3908)
	if flags&0x1 != 0 {
		legacy.Nox_xxx_wnd_46ABB0(v8, 1)
		v8.SetHidden(false)
		v8.Off.Y = 5

		v9 := root.ChildByID(3909)
		legacy.Nox_xxx_wnd_46ABB0(v9, 1)
		v9.SetHidden(false)
		v9.Off.Y = 35
	} else {
		legacy.Nox_xxx_wnd_46ABB0(v8, 0)
		v8.SetHidden(true)

		v12 := root.ChildByID(3909)
		legacy.Nox_xxx_wnd_46ABB0(v12, 0)
		v12.SetHidden(true)
	}
	v10 := root.ChildByID(3906)
	v11 := c.Strings().GetStringInFile("Dialog.wnd:Done", "GUIDlg.c")
	sub_46AEE0(v10, v11)
	legacy.Nox_xxx_wnd_46ABB0(v10, 1)
	v10.SetHidden(false)
	setNPCDialogWindowY479D30(v10, 95)
	v13 := root.ChildByID(3907)
	legacy.Nox_xxx_wnd_46ABB0(v13, 1)
	v13.SetHidden(false)
	setNPCDialogWindowY479D30(v13, 65)
	if flags&0x2 != 0 {
		v14 := root.ChildByID(3906)
		v15 := c.Strings().GetStringInFile("Dialog.wnd:Next", "GUIDlg.c")
		sub_46AEE0(v14, v15)
	}
	legacy.CloseInventoryTray_467C10()
	legacy.Nox_xxx_bookHideMB_45ACA0(0)
	*memmap.PtrUint32(0x587000, 153436) = uint32(nox_client_getRenderGUI())
	nox_client_renderGUI_80828 = false
	legacy.Nox_xxx_wnd_46ABB0(root, 1)
	root.ShowModal()
	*memmap.PtrUint32(0x5D4594, 1123528) = uint32(snd)
	legacy.Dialogs.QueueDialogFile_44D900(alloc.GoString((*byte)(*memmap.PtrPtr(0x5D4594, 1115312))), 100)
	legacy.Set_dword_5d4594_1123520(1)
}

// setNPCDialogWindowY479D30 preserves the two direct PE32 stores at
// GAME.EXE 00479EA6 and 00479F6D. They update only Window.Off.Y; treating
// offset 20 as a native structure offset corrupts SizeVal.Y on 64-bit hosts.
func setNPCDialogWindowY479D30(win *gui.Window, y int) {
	off := win.Offs()
	off.Y = y
	win.SetOffs(off)
}

func guiNPCDialogSetTextID(str strman.ID) {
	c := noxClient
	v, _ := c.Strings().GetVariantInFile(str, "GUIDlg.c")
	text := v.Str
	*memmap.PtrPtr(0x5D4594, 1115312) = unsafe.Pointer(alloc.InternCString(v.Str2))
	guiNPCDialogSetText(text)
}

func guiNPCDialogSetText(text string) {
	c := noxClient
	root := legacy.Get_dword_5d4594_1123524()
	win := root.ChildByID(3901)
	win.Func94(gui.AsWindowEvent(0x400F, 0, 0))
	font := win.DrawData().Font()
	line := ""
	wd := win.WidgetData
	winW := win.Size().X - 10
	text = strings.ReplaceAll(text, "\r", "")
	sub := strings.Split(text, "\n")
	cur := -1
	nextLine := func() (string, bool) {
		cur++
		if cur >= len(sub) {
			return "", false
		}
		return sub[cur], true
	}
	result, _ := nextLine()
	v10 := result
	str1115324 := ""
	v11 := 0
	for {
		if line == "" {
			line = result
		}
		v6 := len(line)
		strW := c.r.GetStringSizeWrapped(font, line, 0).X
		v7 := v6
	loopX:
		for strW > winW {
			v6 = v7
			if v7 == 0 {
				v6 = c.r.GetStringSizeWrapped(font, line, winW).X
				break
			}
			if v6 == len(line) {
				v6--
			}
			for line[v6] != ' ' {
				v6--
				if v6 == 0 {
					break loopX
				}
			}
			if v6 == 0 {
				v6 = c.r.GetStringSizeWrapped(font, line, winW).X
				break
			}
			v7 = v6 - 1
			str1115324 = line[:v6]
			strW = c.r.GetStringSizeWrapped(font, str1115324, 0).X
		}
		str1115324 = line[:v6]
		line = strings.TrimPrefix(line[v6:], " ")
		if v11 >= int(*(*int16)(wd)) {
			break
		}
		win.Func94(&WindowListAddText{Text: str1115324, ColorIndex: -1})
		if len(line) != 0 {
			result = v10
		} else {
			var ok bool
			result, ok = nextLine()
			if !ok {
				break
			}
			v10 = result
			line = result
		}
		v11++
		//if result == "" {
		//	break
		//}
		result = v10
	}
}
