package opennox

import (
	"image"
	"strings"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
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
	npcDialogPortraitID   = 3905 // GAME.EXE 00479DDA looks up the portrait.
	npcDialogTitleID      = 3910 // GAME.EXE 00479D4C captures the speaker label.
)

const (
	modalDialogFlagsOffset_69F0B4  = 830240
	npcDialogSavedHUDOffset_5AC75C = 153436
	npcDialogSoundIDOffset_6E6A5C  = 1123528
	npcDialogStringsFile_5AC834    = `C:\NoxPost\src\client\Gui\GUIDlg.c`
)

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
	openModalDialogWithText_449A10(owner, optionalDialogText(title), optionalDialogText(text), flags, confirm, cancel)
}

func optionalDialogText(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

// openModalDialogWithText_449A10 preserves the distinction between a missing
// text pointer and a supplied empty string in the original modal API.
func openModalDialogWithText_449A10(owner *gui.Window, title, text *string, flags gui.DialogFlags, confirm, cancel func()) {
	var body gui.WindowEvent
	if text != nil {
		body = &gui.StaticTextSetText{Str: *text, Val: -1}
	}
	newDialogWindow_449A10(owner, title, body, flags, confirm, cancel)
}

// newDialogWindow_449A10 accepts a caption event for an existing native buffer.
// GAME.EXE PE32 file offset 0x049A10.
func newDialogWindow_449A10(owner *gui.Window, title *string, body gui.WindowEvent, flags gui.DialogFlags, confirm, cancel func()) {
	// The original saves the language before invoking the previous cancel handler.
	language := strMan.Lang()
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
		if title != nil {
			setModalDialogTitle_449E00(*title)
		}
		if body != nil {
			activeModalDialog_69F0A4.ChildByID(guiDialogTextID).DispatchWindowMessage(body)
		}
		return
	}
	*memmap.PtrUint32(0x5D4594, modalDialogFlagsOffset_69F0B4) = 0
	wfile := modalDialogResource_449AAE(language, dialogGUI.Render().FontHeight(nil))
	dialog := newWindowFromFile(dialogGUI, wfile, handleModalDialogEvent_449CA0)
	activeModalDialog_69F0A4 = dialog
	if dialog == nil {
		return
	}
	dialog.SetInputProc(handleModalDialogKey_449BE0)
	dialog.ChildByID(guiDialogTextEntry1ID).SetInputProc(handleModalDialogEntry_449C30)
	dialog.ChildByID(guiDialogTextEntry2ID).SetInputProc(handleModalDialogEntry_449C30)
	if title != nil {
		dialog.ChildByID(guiDialogTitleID).DispatchWindowMessage(&gui.StaticTextSetText{Str: *title, Val: -1})
	}
	if body != nil {
		dialog.ChildByID(guiDialogTextID).DispatchWindowMessage(body)
	}
	dialog.SetParent(nil)
	dialog.ShowModal()
	dialog.StackPush()
	viewportSize := videoCanvasSize()
	dialogSize := dialog.Size()
	dialog.SetPos(image.Pt((viewportSize.X-dialogSize.X)/2, (viewportSize.Y-dialogSize.Y)/2))
	setModalDialogFlags_449EA0(flags)
	previousCapture := dialogGUI.Captured()
	modalDialogPreviousCapture_69F0B0 = previousCapture
	if previousCapture != nil {
		previousCapture.Capture(false)
	}
}

// modalDialogResource_449AAE uses the table at GAME.EXE 005A2950 (PE32
// 0x1A2950). The selector at 00449AA4 (PE32 0x049AA4) forces entry 2
// when the default font exceeds ten pixels.
func modalDialogResource_449AAE(language, defaultFontHeight int) string {
	if defaultFontHeight > 10 {
		return "ldlg.wnd"
	}
	switch language {
	case 2, 6, 8:
		return "ldlg.wnd"
	default:
		return "dlg.wnd"
	}
}

func setModalDialogTitle_449E00(title string) int {
	titleControl := activeModalDialog_69F0A4.ChildByID(4005)
	return gui.EventRespInt(titleControl.DispatchWindowMessage(&gui.StaticTextSetText{Str: title, Val: -1}))
}

func setModalDialogText_449E30(text string) int {
	textControl := activeModalDialog_69F0A4.ChildByID(4004)
	return gui.EventRespInt(textControl.DispatchWindowMessage(&gui.StaticTextSetText{Str: text, Val: -1}))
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
	return entry.DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntryGetData, 0, 0))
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
		sz := videoCanvasSize()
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
			win.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN, Pos: mpos})
		}
		return nil
	}
}

func handleModalDialogEntry_449C30(entry *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case gui.WindowKeyPress:
		if ev.Key == keybind.KeyEnter && !ev.IMEConfirmRelease {
			dialog := activeModalDialog_69F0A4
			okButton := dialog.ChildByID(guiDialogOKID)
			if okButton.GetFlags().IsEnabled() && !okButton.GetFlags().IsHidden() {
				dialog.DispatchWindowMessage(&WindowControlActivated{Control: okButton})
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
			dispatchModalDialogChoice(ev, &modalDialogConfirm_69F0A0)
		case guiDialogCancelID, guiDialogNoID: // Cancel or No
			dispatchModalDialogChoice(ev, &modalDialogCancel_69F09C)
		case guiDialogDisconnectID: // Disconnect
			if st := noxWorldNative; st != nil && st.online && st.refreshDialog == window && activeModalDialog_69F0A4 == window {
				st.disconnectRefresh_449D99()
				return nil
			}
			changeWOLState_41E300(9)
			lobbyState := legacy.WOLState_41E2F0()
			legacy.EnqueueWOLStateEvent_41DA70(lobbyState, 8)
			clearModalDialogFlags_44A200(gui.DialogDisconnectButton)
			dismissActiveDialog_44A400()
		case guiDialogHelpID: // Help
			modalDialogOwner_69F0A8.DispatchWindowMessage(ev)
		}
		return nil
	}
}

// GAME.EXE 00449CDB and 00449D2D (PE32 0x049CDB and 0x049D2D) read
// the callback after dispatch and the close flag again after the callback.
func dispatchModalDialogChoice(ev *WindowControlActivated, callback *func()) {
	flags := memmap.PtrUint8(0x5D4594, modalDialogFlagsOffset_69F0B4)
	if gui.DialogFlags(*flags).Has(gui.DialogCloseOnResponse) {
		activeModalDialog_69F0A4.StackPop()
	}
	modalDialogOwner_69F0A8.DispatchWindowMessage(ev)
	if action := *callback; action != nil {
		action()
	}
	if gui.DialogFlags(*flags).Has(gui.DialogCloseOnResponse) {
		dismissActiveDialog_44A400()
	}
}

func cancelModalDialog_44A4E0() int {
	if !hasModalDialog_44A4A0() {
		return 0
	}
	cancelButton := activeModalDialog_69F0A4.ChildByID(4002)
	activeModalDialog_69F0A4.DispatchWindowMessage(&WindowControlActivated{Control: cancelButton})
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

func closeNPCDialog_47A1F0() {
	textList := legacy.NPCDialogWindow_6E6A58().ChildByID(gui.NPCDialogTextListID)
	textList.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	root := legacy.NPCDialogWindow_6E6A58()
	root.SetEnabled(false)
	root.Hide()
	legacy.Dialogs.ClearDialogRequest_44D8F0()
	legacy.SetNPCDialogActive_6E6A54(0)
	if !renderGUIEnabled_59ABBC && memmap.Uint32(0x587000, npcDialogSavedHUDOffset_5AC75C) == 1 {
		renderGUIEnabled_59ABBC = true
	}
}

func showNPCDialog_479D30(title string, voiceSound sound.ID, textKey, portraitName string, flags server.DialogFlags) {
	c := noxClient
	root := legacy.NPCDialogWindow_6E6A58()
	textList := root.ChildByID(gui.NPCDialogTextListID)
	titleControl := root.ChildByID(npcDialogTitleID)
	legacy.HideEscapeMenu_445C20()
	textList.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	// 00479D6F takes the current dialog after clearing the old list, then
	// 00479DAF fills the text before loading the portrait.
	root = legacy.NPCDialogWindow_6E6A58()
	root.SetPos(videoCanvasSize().Sub(root.Size()))
	appendNPCDialogTextRows_47A020(c.r.NoxRender, root.ChildByID(gui.NPCDialogTextListID), func() string {
		variant := c.Server.OriginalLocalizedVariant_40F1D0(textKey, npcDialogStringsFile_5AC834)
		*memmap.PtrPtr(0x5D4594, legacy.NPCDialogVoiceFileOffset_6E4A44) = unsafe.Pointer(legacy.DialogFileRef_40F2A9(variant))
		return variant.Str
	})
	portrait := loadNamedImage_42F970(portraitName)
	legacy.NPCDialogWindow_6E6A58().ChildByID(npcDialogPortraitID).DrawData().SetBackgroundImage(portrait)
	titleControl.DispatchWindowMessage(&gui.StaticTextSetText{Str: title})
	root = legacy.NPCDialogWindow_6E6A58()
	yesButton := root.ChildByID(gui.NPCDialogYesButtonID)
	if flags&server.DialogYesNo != 0 {
		yesButton.SetEnabled(true)
		yesButton.Show()
		setNPCDialogWindowY479D30(yesButton, 5)

		noButton := root.ChildByID(gui.NPCDialogNoButtonID)
		noButton.SetEnabled(true)
		noButton.Show()
		setNPCDialogWindowY479D30(noButton, 35)
	} else {
		yesButton.SetEnabled(false)
		yesButton.Hide()

		noButton := root.ChildByID(gui.NPCDialogNoButtonID)
		noButton.SetEnabled(false)
		noButton.Hide()
	}
	doneButton := root.ChildByID(gui.NPCDialogDoneButtonID)
	doneLabel := c.Server.OriginalLocalizedText_40F1D0("Dialog.wnd:Done", npcDialogStringsFile_5AC834)
	setWindowText_46AEE0(doneButton, doneLabel)
	doneButton.SetEnabled(true)
	doneButton.Show()
	setNPCDialogWindowY479D30(doneButton, 95)
	repeatButton := root.ChildByID(gui.NPCDialogRepeatButtonID)
	repeatButton.SetEnabled(true)
	repeatButton.Show()
	setNPCDialogWindowY479D30(repeatButton, 65)
	if flags&server.DialogNext != 0 {
		nextButton := root.ChildByID(gui.NPCDialogDoneButtonID)
		nextLabel := c.Server.OriginalLocalizedText_40F1D0("Dialog.wnd:Next", npcDialogStringsFile_5AC834)
		setWindowText_46AEE0(nextButton, nextLabel)
	}
	legacy.CloseInventoryTray_467C10()
	legacy.Nox_xxx_bookHideMB_45ACA0(0)
	*memmap.PtrUint32(0x587000, npcDialogSavedHUDOffset_5AC75C) = uint32(nox_client_getRenderGUI())
	renderGUIEnabled_59ABBC = false
	root = legacy.NPCDialogWindow_6E6A58()
	root.SetEnabled(true)
	root.ShowModal()
	*memmap.PtrUint32(0x5D4594, npcDialogSoundIDOffset_6E6A5C) = uint32(voiceSound)
	legacy.Dialogs.QueueDialogFileRef_44D900((*byte)(*memmap.PtrPtr(0x5D4594, legacy.NPCDialogVoiceFileOffset_6E4A44)), 100)
	legacy.SetNPCDialogActive_6E6A54(1)
}

// GAME.EXE 00479E32, 00479E5C, 00479EA6 and 00479F6D write only Window.Off.Y.
// PE32 byte offset 20 can refer to SizeVal.Y on a 64-bit host.
func setNPCDialogWindowY479D30(win *gui.Window, y int) {
	off := win.Offs()
	off.Y = y
	win.SetOffs(off)
}

// appendNPCDialogTextRows_47A020 walks the nonempty CR/LF tokens and dispatches
// the original wide rows. GAME.EXE PE32 file offset 0x07A020.
func appendNPCDialogTextRows_47A020(render *noxrender.NoxRender, textList *gui.Window, loadText func() string) {
	const horizontalPadding = 10 // GAME.EXE 0047A069.
	listData := (*gui.ScrollListBoxData)(textList.WidgetData)
	maxLineWidth := int(int32(textList.Size().X) - horizontalPadding)
	text, _, _ := strings.Cut(loadText(), "\x00")
	sourceLines := strings.FieldsFunc(text, func(char rune) bool { return char == '\r' || char == '\n' })
	var row []uint16
	addedRows := 0
	for _, sourceLine := range sourceLines {
		for remaining := utf16.Encode([]rune(sourceLine)); len(remaining) != 0; {
			end := npcDialogRowEnd_47A0AE(render, textList.DrawData().Font(), remaining, maxLineWidth)
			row = append(row[:0], remaining[:end]...)
			row = append(row, 0)
			remaining = remaining[end:]
			if len(remaining) != 0 && remaining[0] == ' ' {
				remaining = remaining[1:]
			}
			// 0047A189 reads the signed capacity before each insertion.
			if addedRows >= int(int16(listData.Capacity)) {
				return
			}
			textList.DispatchWindowMessage(&WindowListAddText{cstr: &row[0], ColorIndex: -1})
			addedRows++
		}
	}
}

// npcDialogRowEnd_47A0AE searches backward for an ASCII space, then falls back
// to the original WCHAR count. GAME.EXE PE32 file offset 0x07A0AE.
func npcDialogRowEnd_47A0AE(render *noxrender.NoxRender, face font.Face, text []uint16, maxWidth int) int {
	if render.GetStringSizeWrappedUTF16(face, text, 0, noxrender.TextPlain).X <= maxWidth {
		return len(text)
	}
	for end := len(text) - 1; end > 0; end-- {
		if text[end] == ' ' && render.GetStringSizeWrappedUTF16(face, text[:end], 0, noxrender.TextPlain).X <= maxWidth {
			return end
		}
	}
	return render.FittingTextPrefixUTF16_43F9E0(face, text, maxWidth)
}
