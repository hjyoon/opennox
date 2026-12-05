package legacy

import (
	"image"
	"slices"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type inputBindingWindowIdentities struct {
	gameRoot, shellRoot, gameList, shellList unsafe.Pointer
	gameListKey, shellListKey                unsafe.Pointer
	gameCapture, shellCapture                unsafe.Pointer
	shellStartOut, shellDoneOut, shellEntry  unsafe.Pointer
}

type inputBindingPanel struct {
	rootSlot     **gui.Window
	actions      *gui.Window
	labels       *gui.Window
	prompt       *gui.Window
	selected     *gui.Window
	columns      [2]*gui.Window
	promptOffset uintptr
	promptUnits  int
	keyEmpty     uintptr
	source       string
	restoreFocus bool
}

var gameInputBindings = inputBindingPanel{
	rootSlot:     &gameInputBindingRoot,
	promptOffset: 1321256,
	promptUnits:  (1321520 - 1321256) / 2,
	keyEmpty:     185444,
	source:       `C:\NoxPost\src\client\Gui\GuiInput.c`,
}

var shellInputBindings = inputBindingPanel{
	rootSlot:     &shellInputBindingRoot,
	promptOffset: 1522636,
	promptUnits:  (1522892 - 1522636) / 2,
	keyEmpty:     187824,
	source:       `C:\NoxPost\src\Client\shell\InputCfg\inputcfg.c`,
	restoreFocus: true,
}

var shellInputAnimation *gui.Anim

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

func inputBindingResponse(win *gui.Window, kind int, first, second uintptr) uintptr {
	if r := win.DispatchWindowMessage(gui.AsWindowEvent(kind, first, second)); r != nil {
		return r.EventRespC()
	}
	return 0
}

func inputBindingText(win *gui.Window, kind int, text unsafe.Pointer, index uintptr) {
	win.DispatchWindowMessage(gui.AsWindowPointerEvent(kind, text, index))
}

func inputBindingRowText(win *gui.Window, index uintptr) *uint16 {
	return (*uint16)(alloc.PointerFromNativeWord(inputBindingResponse(win, 16406, index, 0)))
}

func (p *inputBindingPanel) apply() int32 {
	list := inputBindingList(p.labels)
	GetClient().GetCtrlEvent().Reset()
	if list != nil {
		for i := 0; i < int(int16(list.ItemCount)); i++ {
			event := inputBindingEventName(inputBindingRowText(p.labels, uintptr(i)))
			primary := Nox_xxx_keybind_nameByTitle_42E960(alloc.GoString16(inputBindingRowText(p.columns[0], uintptr(i))))
			secondary := Nox_xxx_keybind_nameByTitle_42E960(alloc.GoString16(inputBindingRowText(p.columns[1], uintptr(i))))
			if secondary != 0 {
				Nox_client_parseConfigHotkeysLine_42CF50(secondary.String() + " = " + event)
			}
			if primary != 0 {
				Nox_client_parseConfigHotkeysLine_42CF50(primary.String() + " = " + event)
			}
		}
	}
	event := inputBindingEventName(loadLocalizedString("bindevent:ToggleQuitMenu", p.source))
	escape := Nox_xxx_keybind_nameByTitle_42E960(alloc.GoString16(loadLocalizedString("keybind:Esc", p.source)))
	if escape == 0 {
		return 0
	}
	return int32(Nox_client_parseConfigHotkeysLine_42CF50(escape.String() + " = " + event))
}

func (p *inputBindingPanel) listColumns() [3]*gui.Window {
	return [3]*gui.Window{p.labels, p.columns[0], p.columns[1]}
}

func (p *inputBindingPanel) attachLists(actionsProc, listKey unsafe.Pointer) bool {
	root := *p.rootSlot
	p.actions = root.ChildByID(910)
	p.labels = root.ChildByID(911)
	p.columns[0] = root.ChildByID(912)
	p.columns[1] = root.ChildByID(913)
	if p.actions == nil || p.labels == nil || p.columns[0] == nil || p.columns[1] == nil {
		return false
	}
	list := inputBindingList(p.actions)
	if list == nil || list.ScrollUpButton == nil || list.ScrollDownButton == nil || list.ScrollSlider == nil {
		return false
	}
	(*gui.Window)(list.ScrollUpButton).SetID(921)
	(*gui.Window)(list.ScrollDownButton).SetID(922)
	(*gui.Window)(list.ScrollSlider).SetID(920)
	p.actions.SetInputProc(inputBindingTableInput)
	p.actions.SetMessageProcC(actionsProc)
	for _, column := range p.listColumns() {
		column.SetParent(p.actions)
	}
	p.columns[0].SetInputProcC(listKey)
	p.columns[1].SetInputProcC(listKey)
	up, down := root.ChildByID(921), root.ChildByID(922)
	for _, column := range p.listColumns() {
		inputBindingText(column, 16408, up.C(), 0)
		inputBindingText(column, 16409, down.C(), 0)
	}
	return true
}

func inputBindingTableInput(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	var id uint
	switch event.EventCode() {
	case 19:
		id = 921
	case 20:
		id = 922
	default:
		return gui.ScrollListBoxProc(win, event)
	}
	// Use the same scroll action as the arrows to keep all three columns aligned.
	win.DispatchWindowMessage(gui.AsWindowPointerEvent(0x4007, win.ChildByID(id).C(), 0))
	return gui.RawEventResp(1)
}

func InputMouseButtonCount47DBC0() uint8 { return memmap.Uint8(0x5D4594, 1193128) }

func (p *inputBindingPanel) setMouseButtons() {
	root := *p.rootSlot
	for id, end := 971, 971+int(InputMouseButtonCount47DBC0()); id < end; id++ {
		root.ChildByID(uint(id)).SetEnabled(true)
	}
	inputBindingResponse(root.ChildByID(uint(971+PickupMouseButton_430AF0())), 16392, 1, 0)
}

func (p *inputBindingPanel) handleList(win *gui.Window, event int32, a, b uintptr) int32 {
	switch event {
	case 23:
		return 1
	case 16391, 16384:
		root := *p.rootSlot
		up := uintptr(root.ChildByID(921).C())
		down := uintptr(root.ChildByID(922).C())
		if a == up || a == down {
			for _, column := range p.listColumns() {
				inputBindingResponse(column, int(event), a, 0)
			}
		}
	case 16393:
		gui.ScrollListBoxProcPre(win, gui.AsWindowEvent(int(event), a, b))
		first := uintptr(game3ListFirst(inputBindingList(win)))
		for _, column := range p.listColumns() {
			inputBindingResponse(column, 16412, first, 0)
		}
	case 16400:
		sender := (*gui.Window)(alloc.PointerFromNativeWord(a))
		index := int32(inputBindingResponse(sender, 16404, 0, 0))
		if index >= 0 {
			p.selected = sender
			p.showCapture(uintptr(index))
		}
	}
	return int32(gui.EventRespInt(gui.ScrollListBoxProcPre(win, gui.AsWindowEvent(int(uint32(event)), a, b))))
}

func inputPromptPart(text *uint16) *uint16 {
	if text == nil {
		return alloc.InternCString16("(null)")
	}
	return text
}

func (p *inputBindingPanel) showCapture(index uintptr) {
	item := inputBindingRowText(p.labels, index)
	prompt := loadLocalizedString("InputCfg.wnd:PressKey", p.source)
	text := unsafe.Slice((*uint16)(memmap.PtrOff(0x5D4594, p.promptOffset)), p.promptUnits)
	body := text[:len(text)-1]
	n := alloc.StrCopy16P(body, inputPromptPart(prompt))
	n += copy(body[n:], []uint16{'\n', '\''})
	n += alloc.StrCopy16P(body[n:], inputPromptPart(item))
	n += copy(body[n:], []uint16{'\''})
	text[n] = 0
	if label := p.prompt.ChildByID(981); label != nil {
		inputBindingText(label, 16385, unsafe.Pointer(&text[0]), 0)
	}
	p.prompt.ShowModal()
	GetClient().Cli().GUI.Focus(p.prompt)
	p.prompt.StackPush()
}

func (p *inputBindingPanel) hideCapture() {
	GetClient().Cli().GUI.Focus(nil)
	p.prompt.StackPop()
	p.prompt.Hide()
	if p.restoreFocus {
		gui.FocusMainBg()
	}
}

func (p *inputBindingPanel) handleCapture(event int32, a, b uintptr) int32 {
	var button uint32
	switch event {
	case 6, 7:
		button = 0x10000
	case 10, 11:
		button = 0x10002
	case 14, 15:
		button = 0x10001
	case 19:
		button = 0x10003
	case 20:
		button = 0x10004
	case 21:
		if a == 1 {
			if b == 2 {
				p.hideCapture()
				if p.selected != nil {
					inputBindingResponse(p.selected, 16403, ^uintptr(0), 0)
				}
			}
			return 1
		}
		if b == 1 && p.setKey(uint32(a)) != 0 {
			button = 0x10000
		} else {
			return 0
		}
	default:
		return 0
	}
	p.setButton(button)
	p.hideCapture()
	return 1
}

func clearInputBinding(list *gui.Window, name *uint16, empty unsafe.Pointer) {
	data := inputBindingList(list)
	if data == nil {
		return
	}
	count := int(data.ItemCount)
	for i := range count {
		current := inputBindingRowText(list, uintptr(i))
		if current != nil && slices.Equal(unsafe.Slice(current, alloc.StrLen(current)), unsafe.Slice(name, alloc.StrLen(name))) {
			inputBindingText(list, 16407, empty, uintptr(i))
		}
	}
}

func (p *inputBindingPanel) set(name *uint16, offset uintptr) {
	for i, column := range p.columns {
		clearInputBinding(column, name, memmap.PtrOff(0x587000, offset+4*uintptr(i)))
	}
	index := int32(inputBindingResponse(p.selected, 16404, 0, 0))
	inputBindingText(p.selected, 16407, unsafe.Pointer(name), uintptr(index))
	inputBindingResponse(p.selected, 16403, ^uintptr(0), 0)
	p.selected = nil
}

func inputKeyTitle(key keybind.Key) string {
	if key.IsValid() {
		return key.Title(GetClient().Strings())
	}
	return ""
}

func (p *inputBindingPanel) setKey(key uint32) int32 {
	k := keybind.Key(key)
	if !k.IsValid() {
		return 0
	}
	name := alloc.InternCString16(inputKeyTitle(k))
	if p.selected != nil {
		p.set(name, p.keyEmpty)
	}
	return 1
}

func (p *inputBindingPanel) setButton(key uint32) int32 {
	name := alloc.InternCString16(inputKeyTitle(keybind.Key(key)))
	if p.selected != nil {
		p.set(name, p.keyEmpty+8)
	}
	return 1
}

func (p *inputBindingPanel) destroy() {
	g := GetClient().Cli().GUI
	if root := *p.rootSlot; g.OwnsWindow(root) {
		root.Destroy()
	}
	if g.OwnsWindow(p.prompt) {
		p.prompt.Destroy()
	}
	*p.rootSlot, p.prompt, p.selected = nil, nil, nil
	p.actions, p.labels = nil, nil
	clear(p.columns[:])
}

func closeGameInputBindings_4C35B0(cancel bool) int32 {
	if !inGameInputBindingsVisible() {
		return 0
	}
	SetCoopPaused_413A00(0)
	if cancel {
		gameInputBindingRoot.Hide()
	} else {
		gameInputBindings.apply()
		WriteConfigLegacy("nox.cfg")
		gameInputBindingRoot.Hide()
		refreshPotionShortcutLabels()
		showInGameOptions()
	}
	return 1
}

func CloseGameInputBindings_4C35B0(cancel int) { closeGameInputBindings_4C35B0(int32(cancel) != 0) }

func DestroyGameInputBindings_4C4220() { gameInputBindings.destroy() }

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
	storeGUIWindowReference(panel.rootSlot, root)
	if root != nil {
		root.SetMessageProcC(proc)
	}
	return root
}

func InitGameInputBindings_4C3760() int {
	p := &gameInputBindings
	root := newInputBindingRoot(p, inputBindingIDs.gameRoot)
	if root == nil || !p.attachLists(inputBindingIDs.gameList, inputBindingIDs.gameListKey) {
		return 0
	}
	p.setMouseButtons()
	width := clientDisplayStorageNative.width
	root.SetPos(image.Pt(int((width-int32(root.Size().X))/2), 0))
	root.AnchorToCanvas(gui.CanvasCenter, gui.CanvasStart)
	prompt := root.ChildByID(980)
	p.prompt = prompt
	if prompt == nil {
		return 0
	}
	prompt.SetParent(nil)
	prompt.SetMessageProcC(inputBindingIDs.gameRoot)
	prompt.SetInputProcC(inputBindingIDs.gameCapture)
	prompt.Hide()
	prompt.SetPos(image.Pt(int((width-int32(prompt.Size().X))/2), int(int32(prompt.Offs().Y))))
	prompt.AnchorToCanvas(gui.CanvasCenter, gui.CanvasStart)
	backButton := root.ChildByID(932)
	// GAME.EXE 4C3A30 sets the in-game button caption from WindowDir:Back.
	strings := GetServer().S().Strings()
	backButton.SetLocalizedText(func() string { return strings.GetStringInFile("WindowDir:Back", p.source) })
	backButton.SetEnabled(true)
	root.Hide()
	return 1
}

func showShellInputBindings() int32 {
	GetClient().GameAddStateCode(900)
	p := &shellInputBindings
	root := newInputBindingRoot(p, inputBindingIDs.shellRoot)
	if root == nil {
		return 0
	}
	root.SetInputProcC(MenuEscapeCallback_4A18E0())
	anim := CreateMenuSlideAnimation_43C5B0(root, 0, 0, 0, -480, 0, 20, 0, -40)
	shellInputAnimation = anim
	if anim == nil {
		return 0
	}
	anim.StateID = 900
	anim.SlideOutStartCallback = inputBindingIDs.shellStartOut
	anim.SlideOutDoneCallback = inputBindingIDs.shellDoneOut
	if !p.attachLists(inputBindingIDs.shellList, inputBindingIDs.shellListKey) {
		return 0
	}
	RefreshMenuInputBindingLists_4CBBF0()
	p.setMouseButtons()
	prompt := root.ChildByID(980)
	p.prompt = prompt
	if prompt == nil {
		return 0
	}
	prompt.SetParent(nil)
	prompt.SetMessageProcC(inputBindingIDs.shellRoot)
	prompt.SetInputProcC(inputBindingIDs.shellCapture)
	prompt.Hide()
	return 1
}

func shellInputStartOut() int32 {
	shellInputBindings.apply()
	WriteConfigLegacy("nox.cfg")
	shellInputAnimation.SetState(gui.AnimOut)
	SetMenuAnimationState_43BE40(2)
	Nox_xxx_clientPlaySoundSpecial_452D80(923, 100)
	return 1
}

func shellInputDoneOut() int32 {
	next := shellInputAnimation.AfterSlideOutCallback
	shellInputAnimation.Free()
	shellInputAnimation = nil
	shellInputBindings.destroy()
	gui.CallAnimationProc(next)
	return 1
}

const (
	healthQuickItem = 1090308
	manaQuickItem   = 1090844
	cureQuickItem   = 1091380
)

func copyPotionShortcutLabel(key keybind.Event, offset uintptr) *uint16 {
	label := GetClient().GetCtrlEvent().BindingTitle_42E8E0(key, 1)
	dst := memmap.PtrT[[4]uint16](0x5D4594, offset)
	*dst = [4]uint16{}
	src := utf16.Encode([]rune(label))
	src = src[:min(3, alloc.StrLenS(src))]
	copy(dst[:], src)
	return &dst[0]
}

func refreshPotionShortcutLabels() unsafe.Pointer {
	player := (*server.Player)(alloc.PointerFromNativeWord(worldOwnerStorage.localClientPlayerWord_853BB0))
	if player == nil {
		return nil
	}
	copyPotionShortcutLabel(38, cureQuickItem-8)
	copyPotionShortcutLabel(36, healthQuickItem-8)
	if player.PlayerClass() != 0 {
		return unsafe.Pointer(copyPotionShortcutLabel(37, manaQuickItem-8))
	}
	return unsafe.Pointer(player)
}

func inputBindingKeyProc(win *gui.Window, event int32, a, b uintptr) int32 {
	if event == 19 || event == 20 {
		return 0
	}
	return int32(gui.EventRespInt(gui.ScrollListBoxProc(win, gui.AsWindowEvent(int(event), a, b))))
}

func inputBindingAction(handleEvent func(int, int, unsafe.Pointer, int) int, window *gui.Window, event int32, senderWord, eventData uintptr) int32 {
	var sender unsafe.Pointer
	if event == 16391 {
		sender = alloc.PointerFromNativeWord(senderWord)
	}
	return int32(handleEvent(int(uintptr(window.C())), int(event), sender, int(eventData)))
}

func game3ListItems(d *gui.ScrollListBoxData) []gui.ScrollListBoxItem {
	if d == nil || d.Items == nil {
		return nil
	}
	return unsafe.Slice(d.Items, int(d.Capacity))
}
func game3ListFirst(d *gui.ScrollListBoxData) int32 {
	if d == nil || d.Items == nil {
		return 0
	}
	items := game3ListItems(d)
	// Valid list state has populated<=capacity; malformed metadata is rejected
	// before a slice can escape the native item allocation.
	if int(d.ItemCount) > len(items) {
		return 0
	}
	for i := 0; i < int(d.ItemCount); i++ {
		if items[i].ContentBottom > uint32(d.ScrollOffset) {
			return int32(i)
		}
	}
	return 0
}

func GameInputActionList_716EA8() *gui.Window {
	return gameInputBindings.actions
}

func GameInputLabelList_716EAC() *gui.Window {
	return gameInputBindings.labels
}

func GameInputPrimaryKeyList_716EB0() *gui.Window {
	return gameInputBindings.columns[0]
}

func GameInputSecondaryKeyList_716EB4() *gui.Window {
	return gameInputBindings.columns[1]
}

func MenuInputActionList_74814C() *gui.Window {
	return shellInputBindings.actions
}

func MenuInputLabelList_748150() *gui.Window {
	return shellInputBindings.labels
}

func MenuInputPrimaryKeyList_748154() *gui.Window {
	return shellInputBindings.columns[0]
}

func MenuInputSecondaryKeyList_748158() *gui.Window {
	return shellInputBindings.columns[1]
}

func ApplyMenuInputBindings_4CBD30() {
	shellInputBindings.apply()
}
