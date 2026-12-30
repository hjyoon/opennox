package legacy

import (
	"image"
	"slices"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type inputBindingCallbacks struct {
	gameWindowProc_4C3A90     unsafe.Pointer
	shellWindowProc_4CBE70    unsafe.Pointer
	gameListProc_4C3CD0       unsafe.Pointer
	shellListProc_4CBF60      unsafe.Pointer
	gameKeyColumnProc_4C3A60  unsafe.Pointer
	shellKeyColumnProc_4CC140 unsafe.Pointer
	gameCaptureProc_4C3EB0    unsafe.Pointer
	shellCaptureProc_4CC170   unsafe.Pointer
	shellStartOut_4CBB70      unsafe.Pointer
	shellDoneOut_4CBBB0       unsafe.Pointer
	shellEntry_4CB880         unsafe.Pointer
}

type inputBindingPanel struct {
	windowSlot              **gui.Window   // GAME.EXE root slots 00716EA0 and 00748140.
	scrollOwner             *gui.Window    // Scroll list ID 910. Installed at 004C3787 and 004CB918.
	actionLabels            *gui.Window    // Scroll list ID 911. Installed at 004C37A8 and 004CB92E.
	captureDialog           *gui.Window    // PE32 00716EA4 and 00748148. Installed at 004C3994 and 004CBB02.
	captureColumn           *gui.Window    // PE32 00716EB8 and 0074815C. Set on selection at 004C3DBA and 004CC04A.
	keyColumns              [2]*gui.Window // PE32 00716EB0/00716EB4 and 00748154/00748158 in primary, secondary order.
	promptBufferOffset      uintptr
	promptBufferUnits       int
	keyboardBlankTextOffset uintptr
	mouseBlankTextOffset    uintptr
	resourceSource          string
	restoreShellFocus       bool
}

const (
	inputConfigShellState       = gui.StateID(900) // GAME.EXE 004CB885 adds this menu state.
	inputBindingScrollOwnerID   = 910
	inputBindingActionLabelsID  = 911
	inputBindingPrimaryKeyID    = 912
	inputBindingSecondaryKeyID  = 913
	inputBindingScrollbarID     = 920
	inputBindingScrollUpID      = 921
	inputBindingScrollDownID    = 922
	InputConfigResetID          = 931
	InputConfigBackID           = 932
	InputConfigDefaultsID       = 933
	InputConfigPickupLeftID     = 971
	InputConfigPickupRightID    = 972
	InputConfigPickupMiddleID   = 973
	inputBindingCaptureDialogID = 980
	inputBindingCaptureTextID   = 981
)

const (
	inputPrimaryKeyColumn = iota
	inputSecondaryKeyColumn
)

const (
	gameInputPromptOffset_716EBC    = 0x716EBC - 0x5D4594 // Formatted at 004C3DFE.
	gameInputPromptEnd_716FC4       = 0x716FC4 - 0x5D4594
	shellInputPromptOffset_748160   = 0x748160 - 0x5D4594 // Formatted at 004CC08E.
	shellInputPromptEnd_748260      = 0x748260 - 0x5D4594
	gameKeyboardBlankOffset_5B4464  = 0x5B4464 - 0x587000 // Primary and secondary text pointers in 004C3FC0.
	gameMouseBlankOffset_5B446C     = 0x5B446C - 0x587000 // Primary and secondary text pointers in 004C4100.
	shellKeyboardBlankOffset_5B4DB0 = 0x5B4DB0 - 0x587000 // Primary and secondary text pointers in 004CC280.
	shellMouseBlankOffset_5B4DB8    = 0x5B4DB8 - 0x587000 // Primary and secondary text pointers in 004CC3C0.
	inputBlankTextStride            = 4                   // Each original blank is a UTF-16 space and terminator.
)

var gameInputBindings = inputBindingPanel{
	windowSlot:              &gameInputWindow_716EA0,
	promptBufferOffset:      gameInputPromptOffset_716EBC,
	promptBufferUnits:       (gameInputPromptEnd_716FC4 - gameInputPromptOffset_716EBC) / 2,
	keyboardBlankTextOffset: gameKeyboardBlankOffset_5B4464,
	mouseBlankTextOffset:    gameMouseBlankOffset_5B446C,
	resourceSource:          `C:\NoxPost\src\client\Gui\GuiInput.c`,
}

var shellInputBindings = inputBindingPanel{
	windowSlot:              &shellInputWindow_748140,
	promptBufferOffset:      shellInputPromptOffset_748160,
	promptBufferUnits:       (shellInputPromptEnd_748260 - shellInputPromptOffset_748160) / 2,
	keyboardBlankTextOffset: shellKeyboardBlankOffset_5B4DB0,
	mouseBlankTextOffset:    shellMouseBlankOffset_5B4DB8,
	resourceSource:          `C:\NoxPost\src\Client\shell\InputCfg\inputcfg.c`,
	restoreShellFocus:       true,
}

var shellInputAnimation_748144 *gui.Anim // Created and stored at GAME.EXE 004CB8D2.

func inputBindingEventName(title *uint16) string {
	event := Nox_xxx_bindevent_bindNameByTitle_42EA40(alloc.GoString16(title))
	if event == nil {
		return "(null)"
	}
	return event.Name
}

func inputBindingList(win *gui.Window) *gui.ScrollListBoxData {
	if win == nil {
		return nil
	}
	return (*gui.ScrollListBoxData)(win.WidgetData)
}

func dispatchBindingMessage(window *gui.Window, eventCode int, valueWord, detailWord uintptr) uintptr {
	if response := window.DispatchWindowMessage(gui.AsWindowEvent(eventCode, valueWord, detailWord)); response != nil {
		return response.EventRespC()
	}
	return 0
}

func dispatchBindingPointerMessage(window *gui.Window, eventCode int, payload unsafe.Pointer, detailWord uintptr) {
	window.DispatchWindowMessage(gui.AsWindowPointerEvent(eventCode, payload, detailWord))
}

func inputBindingRowText(window *gui.Window, rowIndex uintptr) *uint16 {
	word := dispatchBindingMessage(window, gui.EventListGetItemText, rowIndex, 0)
	return (*uint16)(alloc.PointerFromNativeWord(word))
}

func applyGameInputBindings_4C3620() int32 { return gameInputBindings.applyBindings() }

func applyMenuInputBindings_4CBD30() int32 { return shellInputBindings.applyBindings() }

// applyBindings rereads the signed item count at WidgetData+0x2C for every row.
func (p *inputBindingPanel) applyBindings() int32 {
	labelList := inputBindingList(p.actionLabels)
	GetClient().GetCtrlEvent().Reset()
	if labelList != nil {
		for rowIndex := uintptr(0); int(rowIndex) < int(int16(labelList.ItemCount)); rowIndex++ {
			actionName := inputBindingEventName(inputBindingRowText(p.actionLabels, rowIndex))
			primaryTitle := alloc.GoString16(inputBindingRowText(p.keyColumns[inputPrimaryKeyColumn], rowIndex))
			primaryKey := Nox_xxx_keybind_nameByTitle_42E960(primaryTitle)
			secondaryTitle := alloc.GoString16(inputBindingRowText(p.keyColumns[inputSecondaryKeyColumn], rowIndex))
			secondaryKey := Nox_xxx_keybind_nameByTitle_42E960(secondaryTitle)
			if secondaryKey != 0 {
				Nox_client_parseConfigHotkeysLine_42CF50(secondaryKey.String() + " = " + actionName)
			}
			if primaryKey != 0 {
				Nox_client_parseConfigHotkeysLine_42CF50(primaryKey.String() + " = " + actionName)
			}
		}
	}
	quitMenuAction := inputBindingEventName(loadLocalizedString("bindevent:ToggleQuitMenu", p.resourceSource))
	escapeKey := Nox_xxx_keybind_nameByTitle_42E960(alloc.GoString16(loadLocalizedString("keybind:Esc", p.resourceSource)))
	if escapeKey == 0 {
		return 0
	}
	return int32(Nox_client_parseConfigHotkeysLine_42CF50(escapeKey.String() + " = " + quitMenuAction))
}

func (p *inputBindingPanel) listColumns() [3]*gui.Window {
	return [3]*gui.Window{p.actionLabels, p.keyColumns[inputPrimaryKeyColumn], p.keyColumns[inputSecondaryKeyColumn]}
}

func (p *inputBindingPanel) attachBindingLists(scrollOwnerProc, keyColumnProc unsafe.Pointer) bool {
	root := *p.windowSlot
	p.scrollOwner = root.ChildByID(inputBindingScrollOwnerID)
	p.actionLabels = root.ChildByID(inputBindingActionLabelsID)
	p.keyColumns[inputPrimaryKeyColumn] = root.ChildByID(inputBindingPrimaryKeyID)
	p.keyColumns[inputSecondaryKeyColumn] = root.ChildByID(inputBindingSecondaryKeyID)
	if p.scrollOwner == nil || p.actionLabels == nil || p.keyColumns[inputPrimaryKeyColumn] == nil || p.keyColumns[inputSecondaryKeyColumn] == nil {
		return false
	}
	ownerList := inputBindingList(p.scrollOwner)
	if ownerList == nil || ownerList.ScrollUpButton == nil || ownerList.ScrollDownButton == nil || ownerList.ScrollSlider == nil {
		return false
	}
	(*gui.Window)(ownerList.ScrollUpButton).SetID(inputBindingScrollUpID)
	(*gui.Window)(ownerList.ScrollDownButton).SetID(inputBindingScrollDownID)
	(*gui.Window)(ownerList.ScrollSlider).SetID(inputBindingScrollbarID)
	p.scrollOwner.SetInputProc(inputBindingTableInput)
	p.scrollOwner.SetMessageProcC(scrollOwnerProc)
	for _, column := range p.listColumns() {
		column.SetParent(p.scrollOwner)
	}
	p.keyColumns[inputPrimaryKeyColumn].SetInputProcC(keyColumnProc)
	p.keyColumns[inputSecondaryKeyColumn].SetInputProcC(keyColumnProc)
	upButton, downButton := root.ChildByID(inputBindingScrollUpID), root.ChildByID(inputBindingScrollDownID)
	for _, column := range p.listColumns() {
		dispatchBindingPointerMessage(column, gui.EventListSetScrollUpButton, upButton.C(), 0)
		dispatchBindingPointerMessage(column, gui.EventListSetScrollDownButton, downButton.C(), 0)
	}
	return true
}

func inputBindingTableInput(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	var scrollButtonID uint
	switch event.EventCode() {
	case int(input.NOX_MOUSE_WHEEL_UP):
		scrollButtonID = inputBindingScrollUpID
	case int(input.NOX_MOUSE_WHEEL_DOWN):
		scrollButtonID = inputBindingScrollDownID
	default:
		return gui.ScrollListBoxProc(win, event)
	}
	// Use the same scroll action as the arrows to keep all three columns aligned.
	win.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventControlActivated, win.ChildByID(scrollButtonID).C(), 0))
	return gui.RawEventResp(1)
}

const InputMouseButtonCountOffset_6F7A3C = 0x6F7A3C - 0x5D4594 // GAME.EXE 0047DBC0 reads this byte.

func InputMouseButtonCount47DBC0() uint8 {
	return memmap.Uint8(0x5D4594, InputMouseButtonCountOffset_6F7A3C)
}

func (p *inputBindingPanel) configurePickupButtons() {
	root := *p.windowSlot
	for id, end := InputConfigPickupLeftID, InputConfigPickupLeftID+int(InputMouseButtonCount47DBC0()); id < end; id++ {
		root.ChildByID(uint(id)).SetEnabled(true)
	}
	selectedButton := root.ChildByID(uint(InputConfigPickupLeftID + PickupMouseButton_430AF0()))
	dispatchBindingMessage(selectedButton, gui.EventRadioButtonSelect, 1, 0)
}

func syncGameInputBindingList_4C3CD0(window *gui.Window, eventCode int32, valueWord, detailWord uintptr) int32 {
	return gameInputBindings.handleBindingListEvent(window, eventCode, valueWord, detailWord)
}

func syncMenuInputBindingList_4CBF60(window *gui.Window, eventCode int32, valueWord, detailWord uintptr) int32 {
	return shellInputBindings.handleBindingListEvent(window, eventCode, valueWord, detailWord)
}

// handleBindingListEvent services GAME.EXE 004C3CD0 and 004CBF60 at PE32
// offsets 0x0C3CD0 and 0x0CBF60.
func (p *inputBindingPanel) handleBindingListEvent(scrollOwner *gui.Window, eventCode int32, valueWord, detailWord uintptr) int32 {
	switch eventCode {
	case gui.EventWindowFocus:
		return 1
	case gui.EventControlActivated, gui.EventControlHeld:
		root := *p.windowSlot
		if valueWord == uintptr(root.ChildByID(inputBindingScrollUpID).C()) ||
			valueWord == uintptr(root.ChildByID(inputBindingScrollDownID).C()) {
			for _, column := range p.listColumns() {
				dispatchBindingMessage(column, int(eventCode), valueWord, 0)
			}
		}
	case gui.EventSliderChanged:
		list := inputBindingList(scrollOwner)
		gui.ScrollListBoxProcPre(scrollOwner, gui.AsWindowEvent(int(eventCode), valueWord, detailWord))
		firstVisibleRow := uintptr(gui.FirstVisibleListRow_4A4800(list))
		for _, column := range p.listColumns() {
			dispatchBindingMessage(column, gui.EventListScrollToRow, firstVisibleRow, 0)
		}
	case gui.EventListSelection:
		selectedColumn := (*gui.Window)(alloc.PointerFromNativeWord(valueWord))
		selectedRow := int32(gui.ScrollListBoxSelection(selectedColumn))
		if selectedRow >= 0 {
			p.captureColumn = selectedColumn
			p.openBindingCapture(uintptr(selectedRow))
		}
	}
	response := gui.ScrollListBoxProcPre(scrollOwner, gui.AsWindowEvent(int(uint32(eventCode)), valueWord, detailWord))
	return int32(gui.EventRespInt(response))
}

func inputPromptPart(text *uint16) *uint16 {
	if text == nil {
		return alloc.InternCString16("(null)")
	}
	return text
}

func (p *inputBindingPanel) openBindingCapture(rowIndex uintptr) {
	actionLabel := inputBindingRowText(p.actionLabels, rowIndex)
	pressKeyText := loadLocalizedString("InputCfg.wnd:PressKey", p.resourceSource)
	promptBuffer := unsafe.Slice((*uint16)(memmap.PtrOff(0x5D4594, p.promptBufferOffset)), p.promptBufferUnits)
	body := promptBuffer[:len(promptBuffer)-1]
	// GAME.EXE formats %s followed by a newline and a quoted action name.
	// The format strings are at 005B4454 and 005B4DA0.
	usedUnits := alloc.StrCopy16P(body, inputPromptPart(pressKeyText))
	usedUnits += copy(body[usedUnits:], []uint16{'\n', '\''})
	usedUnits += alloc.StrCopy16P(body[usedUnits:], inputPromptPart(actionLabel))
	usedUnits += copy(body[usedUnits:], []uint16{'\''})
	promptBuffer[usedUnits] = 0
	if label := p.captureDialog.ChildByID(inputBindingCaptureTextID); label != nil {
		dispatchBindingPointerMessage(label, gui.EventStaticTextSetText, unsafe.Pointer(&promptBuffer[0]), 0)
	}
	p.captureDialog.ShowModal()
	GetClient().Cli().GUI.Focus(p.captureDialog)
	p.captureDialog.PushInputStack_46C690()
}

func (p *inputBindingPanel) closeBindingCapture() {
	GetClient().Cli().GUI.Focus(nil)
	p.captureDialog.StackPop()
	p.captureDialog.Hide()
	if p.restoreShellFocus {
		gui.FocusMainBg()
	}
}

func handleGameBindingCapture_4C3EB0(eventCode int32, keyWord, keyTransition uintptr) int32 {
	return gameInputBindings.handleBindingCaptureEvent(eventCode, keyWord, keyTransition, assignGameKeyboardBinding_4C3FC0, assignGameMouseBinding_4C4100)
}

func handleMenuBindingCapture_4CC170(eventCode int32, keyWord, keyTransition uintptr) int32 {
	return shellInputBindings.handleBindingCaptureEvent(eventCode, keyWord, keyTransition, assignMenuKeyboardBinding_4CC280, assignMenuMouseBinding_4CC3C0)
}

// handleBindingCaptureEvent follows GAME.EXE 004C3EB0 and 004CC170 at PE32
// offsets 0x0C3EB0 and 0x0CC170. Escape cancels on press and other keys bind on release.
func (p *inputBindingPanel) handleBindingCaptureEvent(eventCode int32, keyWord, keyTransition uintptr,
	assignKey, assignButton func(uint32) int32,
) int32 {
	var buttonKey keybind.Key
	switch eventCode {
	case int32(input.NOX_MOUSE_LEFT_DRAG_END), int32(input.NOX_MOUSE_LEFT_UP):
		buttonKey = keybind.KeyLeftMouse
	case int32(input.NOX_MOUSE_RIGHT_DRAG_END), int32(input.NOX_MOUSE_RIGHT_UP):
		buttonKey = keybind.KeyRightMouse
	case int32(input.NOX_MOUSE_MIDDLE_DRAG_END), int32(input.NOX_MOUSE_MIDDLE_UP):
		buttonKey = keybind.KeyMiddleMouse
	case int32(input.NOX_MOUSE_WHEEL_UP):
		buttonKey = keybind.KeyMouseWheelUp
	case int32(input.NOX_MOUSE_WHEEL_DOWN):
		buttonKey = keybind.KeyMouseWheelDown
	case gui.EventKeyPress:
		if keyWord == uintptr(keybind.KeyEsc) {
			if keyTransition == gui.KeyPressWord {
				p.closeBindingCapture()
				if p.captureColumn != nil {
					dispatchBindingMessage(p.captureColumn, gui.EventListSetSelection, ^uintptr(0), 0)
				}
			}
			return 1
		}
		if keyTransition == gui.KeyReleaseWord && assignKey(uint32(keyWord)) != 0 {
			// Both original callbacks continue through the left-mouse path.
			// The keyboard assignment has already cleared the selected column.
			buttonKey = keybind.KeyLeftMouse
		} else {
			return 0
		}
	default:
		return 0
	}
	assignButton(uint32(buttonKey))
	p.closeBindingCapture()
	return 1
}

// clearDuplicateBinding rereads the signed row count after every message.
// GAME.EXE uses this loop at 004C4057, 004C41C0, 004CC317 and 004CC480.
func (p *inputBindingPanel) clearDuplicateBinding(columnIndex int, keyTitle []uint16, blankText unsafe.Pointer) {
	data := inputBindingList(p.keyColumns[columnIndex])
	if data == nil {
		return
	}
	for rowIndex := 0; rowIndex < int(int16(data.ItemCount)); rowIndex++ {
		currentTitle := inputBindingRowText(p.keyColumns[columnIndex], uintptr(rowIndex))
		if currentTitle != nil && slices.Equal(unsafe.Slice(currentTitle, alloc.StrLen(currentTitle)), keyTitle) {
			dispatchBindingPointerMessage(p.keyColumns[columnIndex], gui.EventListSetItemText, blankText, uintptr(rowIndex))
		}
	}
}

func (p *inputBindingPanel) replaceBinding(keyTitle *uint16, blankTextOffset uintptr) {
	title := unsafe.Slice(keyTitle, alloc.StrLen(keyTitle))
	for columnIndex := range p.keyColumns {
		blankText := memmap.PtrOff(0x587000, blankTextOffset+inputBlankTextStride*uintptr(columnIndex))
		p.clearDuplicateBinding(columnIndex, title, blankText)
	}
	selectedRow := int32(gui.ScrollListBoxSelection(p.captureColumn))
	dispatchBindingPointerMessage(p.captureColumn, gui.EventListSetItemText, unsafe.Pointer(keyTitle), uintptr(selectedRow))
	dispatchBindingMessage(p.captureColumn, gui.EventListSetSelection, ^uintptr(0), 0)
	p.captureColumn = nil
}

var KeyTitleByCode_42EA00 = func(key keybind.Key) string {
	if key.IsValid() {
		return key.Title(GetClient().Strings())
	}
	return ""
}

func assignGameKeyboardBinding_4C3FC0(key uint32) int32 {
	return gameInputBindings.assignKeyboardKey(key)
}

func assignMenuKeyboardBinding_4CC280(key uint32) int32 {
	return shellInputBindings.assignKeyboardKey(key)
}

func assignGameMouseBinding_4C4100(button uint32) int32 {
	return gameInputBindings.assignMouseButton(button)
}

func assignMenuMouseBinding_4CC3C0(button uint32) int32 {
	return shellInputBindings.assignMouseButton(button)
}

// assignKeyboardKey follows GAME.EXE 004C3FC0 and 004CC280. The primary
// and secondary columns clear duplicates using two distinct PE32 text slots.
func (p *inputBindingPanel) assignKeyboardKey(keyWord uint32) int32 {
	key := keybind.Key(keyWord)
	if !key.IsValid() {
		return 0
	}
	keyTitle := alloc.InternCString16(KeyTitleByCode_42EA00(key))
	if p.captureColumn != nil {
		p.replaceBinding(keyTitle, p.keyboardBlankTextOffset)
	}
	return 1
}

// assignMouseButton uses the mouse blank slots read by GAME.EXE 004C4100 and 004CC3C0.
func (p *inputBindingPanel) assignMouseButton(buttonWord uint32) int32 {
	buttonTitle := alloc.InternCString16(KeyTitleByCode_42EA00(keybind.Key(buttonWord)))
	if p.captureColumn != nil {
		p.replaceBinding(buttonTitle, p.mouseBlankTextOffset)
	}
	return 1
}

func (p *inputBindingPanel) destroyWindows() {
	g := GetClient().Cli().GUI
	if root := *p.windowSlot; g.OwnsWindow(root) {
		root.Destroy()
	}
	if g.OwnsWindow(p.captureDialog) {
		p.captureDialog.Destroy()
	}
	*p.windowSlot, p.captureDialog, p.captureColumn = nil, nil, nil
	p.scrollOwner, p.actionLabels = nil, nil
	clear(p.keyColumns[:])
}

func closeGameInputBindings_4C35B0(cancel bool) int32 {
	if !gameInputBindingsVisible_4C4280() {
		return 0
	}
	SetCoopPaused_413A00(0)
	if cancel {
		gameInputWindow_716EA0.Hide()
	} else {
		applyGameInputBindings_4C3620()
		WriteConfigLegacy("nox.cfg")
		gameInputWindow_716EA0.Hide()
		refreshPotionShortcutLabels_472280()
		showInGameOptions_4ADA40()
	}
	return 1
}

func CloseGameInputBindings_4C35B0(cancel int) { closeGameInputBindings_4C35B0(int32(cancel) != 0) }

func DestroyGameInputBindings_4C4220() { gameInputBindings.destroyWindows() }

// CreateHiddenYesNoDialog_4C3500 loads the dialog kept at 00716E9C in GAME.EXE.
func CreateHiddenYesNoDialog_4C3500() int {
	root := Nox_new_window_from_file("yesno.wnd", nil)
	root.SetPos(image.Pt(int((clientDisplayStorageNative.width-320)/2), int((clientDisplayStorageNative.height-240)/2)))
	root.AnchorToCanvas(gui.CanvasCenter, gui.CanvasCenter)
	root.Hide()
	return bool2int(root != nil)
}

func newInputBindingRoot(panel *inputBindingPanel, proc unsafe.Pointer) *gui.Window {
	root := Nox_new_window_from_file("InputCfg.wnd", gui.WrapFuncC(proc))
	storeGUIWindowReference(panel.windowSlot, root)
	if root != nil {
		root.SetMessageProcC(proc)
	}
	return root
}

// InitGameInputBindings_4C3760 loads InputCfg.wnd at GAME.EXE PE32 offset 0x0C3760.
func InitGameInputBindings_4C3760() int {
	p := &gameInputBindings
	root := newInputBindingRoot(p, inputBindingABI.gameWindowProc_4C3A90)
	if root == nil || !p.attachBindingLists(inputBindingABI.gameListProc_4C3CD0, inputBindingABI.gameKeyColumnProc_4C3A60) {
		return 0
	}
	p.configurePickupButtons()
	canvasWidth := clientDisplayStorageNative.width
	root.SetPos(image.Pt(int((canvasWidth-int32(root.Size().X))/2), 0))
	root.AnchorToCanvas(gui.CanvasCenter, gui.CanvasStart)
	captureDialog := root.ChildByID(inputBindingCaptureDialogID)
	p.captureDialog = captureDialog
	if captureDialog == nil {
		return 0
	}
	captureDialog.SetParent(nil)
	captureDialog.SetMessageProcC(inputBindingABI.gameWindowProc_4C3A90)
	captureDialog.SetInputProcC(inputBindingABI.gameCaptureProc_4C3EB0)
	captureDialog.Hide()
	captureDialog.SetPos(image.Pt(int((canvasWidth-int32(captureDialog.Size().X))/2), int(int32(captureDialog.Offs().Y))))
	captureDialog.AnchorToCanvas(gui.CanvasCenter, gui.CanvasStart)
	backButton := root.ChildByID(InputConfigBackID)
	// GAME.EXE 4C3A30 sets the in-game button caption from WindowDir:Back.
	text := GetServer().S().Strings()
	backButton.SetLocalizedText(func() string { return text.GetStringInFile("WindowDir:Back", p.resourceSource) })
	backButton.SetEnabled(true)
	root.Hide()
	return 1
}

// openShellInputBindings_4CB880 loads and animates the shell InputCfg.wnd.
// GAME.EXE PE32 file offset 0x0CB880.
func openShellInputBindings_4CB880() int32 {
	GetClient().GameAddStateCode(inputConfigShellState)
	p := &shellInputBindings
	root := newInputBindingRoot(p, inputBindingABI.shellWindowProc_4CBE70)
	if root == nil {
		return 0
	}
	root.SetInputProcC(MenuEscapeCallback_4A18E0())
	animation := CreateMenuSlideAnimation_43C5B0(root, 0, 0, 0, -480, 0, 20, 0, -40)
	shellInputAnimation_748144 = animation
	if animation == nil {
		return 0
	}
	animation.StateID = inputConfigShellState
	animation.SlideOutStartCallback = inputBindingABI.shellStartOut_4CBB70
	animation.SlideOutDoneCallback = inputBindingABI.shellDoneOut_4CBBB0
	if !p.attachBindingLists(inputBindingABI.shellListProc_4CBF60, inputBindingABI.shellKeyColumnProc_4CC140) {
		return 0
	}
	RefreshMenuInputBindingLists_4CBBF0()
	p.configurePickupButtons()
	captureDialog := root.ChildByID(inputBindingCaptureDialogID)
	p.captureDialog = captureDialog
	if captureDialog == nil {
		return 0
	}
	captureDialog.SetParent(nil)
	captureDialog.SetMessageProcC(inputBindingABI.shellWindowProc_4CBE70)
	captureDialog.SetInputProcC(inputBindingABI.shellCaptureProc_4CC170)
	captureDialog.Hide()
	return 1
}

func startShellInputSlideOut_4CBB70() int32 {
	applyMenuInputBindings_4CBD30()
	WriteConfigLegacy("nox.cfg")
	shellInputAnimation_748144.SetState(gui.AnimOut)
	SetMenuAnimationState_43BE40(2)
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellSlideOut, 100)
	return 1
}

func finishShellInputSlideOut_4CBBB0() int32 {
	afterSlideOut := shellInputAnimation_748144.AfterSlideOutCallback
	shellInputAnimation_748144.Free()
	shellInputAnimation_748144 = nil
	shellInputBindings.destroyWindows()
	gui.CallAnimationProc(afterSlideOut)
	return 1
}

const (
	healthPotionKeyLabelOffset_6DE890 = 0x6DE890 - 0x5D4594 // GAME.EXE 004722BD copies the primary binding title.
	manaPotionKeyLabelOffset_6DEAA8   = 0x6DEAA8 - 0x5D4594 // GAME.EXE 004722F1 copies the primary binding title.
	curePotionKeyLabelOffset_6DECC0   = 0x6DECC0 - 0x5D4594 // GAME.EXE 00472298 copies the primary binding title.
	quickHealthItemTypeOffset_6DE898  = 0x6DE898 - 0x5D4594 // GAME.EXE 00472229 reads the selected health item type.
	quickManaItemTypeOffset_6DEAB0    = 0x6DEAB0 - 0x5D4594 // GAME.EXE 00472249 reads the mana potion type.
	quickCureItemTypeOffset_6DECC8    = 0x6DECC8 - 0x5D4594 // GAME.EXE 00472269 reads the cure potion type.
	quickPotionRecordStride_471BBF    = 0x218               // The bottle procedure indexes the original records by 536 bytes.
	quickPotionCountAfterType         = 4                   // PE32 record type DWORD followed by the count WORD.
	quickPotionLabelBeforeType        = 8                   // Four UTF-16 code units precede the type DWORD.
)

func copyPotionShortcutLabel(action keybind.Event, labelOffset uintptr) *uint16 {
	const labelUnits = 4 // Three title code units followed by a UTF-16 terminator.
	title := GetClient().GetCtrlEvent().BindingTitle_42E8E0(action, 1)
	label := memmap.PtrT[[labelUnits]uint16](0x5D4594, labelOffset)
	*label = [labelUnits]uint16{}
	titleUnits := utf16.Encode([]rune(title))
	titleUnits = titleUnits[:min(labelUnits-1, alloc.StrLenS(titleUnits))]
	copy(label[:], titleUnits)
	return &label[0]
}

// refreshPotionShortcutLabels_472280 follows GAME.EXE PE32 offset 0x072280.
func refreshPotionShortcutLabels_472280() unsafe.Pointer {
	localPlayer := (*server.Player)(alloc.PointerFromNativeWord(worldOwnerStorage.localClientPlayerWord_853BB0))
	if localPlayer == nil {
		return nil
	}
	copyPotionShortcutLabel(keybind.EventQuickCurePoison, curePotionKeyLabelOffset_6DECC0)
	copyPotionShortcutLabel(keybind.EventQuickHealth, healthPotionKeyLabelOffset_6DE890)
	if localPlayer.PlayerClass() != player.Warrior {
		return unsafe.Pointer(copyPotionShortcutLabel(keybind.EventQuickMana, manaPotionKeyLabelOffset_6DEAA8))
	}
	return unsafe.Pointer(localPlayer)
}

// handleBindingKeyColumn follows GAME.EXE 004C3A60 and 004CC140. Wheel input
// falls through to the parent so action and key rows scroll together.
func handleBindingKeyColumn_4C3A60(column *gui.Window, eventCode int32, valueWord, detailWord uintptr) int32 {
	if eventCode == int32(input.NOX_MOUSE_WHEEL_UP) || eventCode == int32(input.NOX_MOUSE_WHEEL_DOWN) {
		return 0
	}
	event := gui.AsWindowEvent(int(eventCode), valueWord, detailWord)
	return int32(gui.EventRespInt(gui.ScrollListBoxInput_4A28E0(column, event, false)))
}

func handleMenuBindingKeyColumn_4CC140(column *gui.Window, eventCode int32, valueWord, detailWord uintptr) int32 {
	return handleBindingKeyColumn_4C3A60(column, eventCode, valueWord, detailWord)
}

func dispatchInputBindingRootEvent(handleEvent func(int, int, unsafe.Pointer, int) int, window *gui.Window, eventCode int32, senderWord, eventData uintptr) int32 {
	var sender unsafe.Pointer
	if eventCode == gui.EventControlActivated {
		sender = alloc.PointerFromNativeWord(senderWord)
	}
	return int32(handleEvent(int(uintptr(window.C())), int(eventCode), sender, int(eventData)))
}

func GameInputActionList_716EA8() *gui.Window {
	return gameInputBindings.scrollOwner
}

func GameInputLabelList_716EAC() *gui.Window {
	return gameInputBindings.actionLabels
}

func GameInputPrimaryKeyList_716EB0() *gui.Window {
	return gameInputBindings.keyColumns[inputPrimaryKeyColumn]
}

func GameInputSecondaryKeyList_716EB4() *gui.Window {
	return gameInputBindings.keyColumns[inputSecondaryKeyColumn]
}

func MenuInputActionList_74814C() *gui.Window {
	return shellInputBindings.scrollOwner
}

func MenuInputLabelList_748150() *gui.Window {
	return shellInputBindings.actionLabels
}

func MenuInputPrimaryKeyList_748154() *gui.Window {
	return shellInputBindings.keyColumns[inputPrimaryKeyColumn]
}

func MenuInputSecondaryKeyList_748158() *gui.Window {
	return shellInputBindings.keyColumns[inputSecondaryKeyColumn]
}

func ApplyMenuInputBindings_4CBD30() {
	applyMenuInputBindings_4CBD30()
}
