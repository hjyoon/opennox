package legacy

import (
	"image"
	"runtime"
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	itemAmountImageBase = iota
	itemAmountImageUp
	itemAmountImageDown
	itemAmountImageYes
	itemAmountImageNo
	itemAmountImageBaseWithoutTag
	itemAmountImageYesWithoutTag
	itemAmountImageNoWithoutTag
)

type itemAmountAction struct {
	identity unsafe.Pointer
	run      func(*ntype.Point32, uint32, uint32, uint32, uint32)
}

type itemAmountAttributes struct {
	modifiers     [4]unsafe.Pointer // PE32 +0x00. Four modifier pointers.
	packedCharges uint32            // PE32 +0x10. Current charges in the low 16 bits and capacity in the high 16.
}

var itemAmountDialog struct {
	root, amountInput, priceLabel *gui.Window
	drawable                      *client.Drawable
	images                        [8]noxrender.ImageHandle
	accept, cancel                itemAmountAction
	maxAmount, unitPrice          uint32
	priceMode                     uint32
	active                        bool
}

func Get_nox_gui_itemAmount_dialog_1319228() *gui.Window { return itemAmountDialog.root }

func ClientItemAmountDrawable() *client.Drawable { return itemAmountDialog.drawable }

func itemAmountWord(offset uintptr) *uint32 { return memmap.PtrUint32(0x5D4594, offset) }

func mirrorItemAmountPointer(offset uintptr, value unsafe.Pointer) {
	if unsafe.Sizeof(value) == 4 {
		*itemAmountWord(offset) = uint32(uintptr(value))
	}
}

func readItemAmount() uint32 {
	bits := 8 * unsafe.Sizeof(uintptr(0))
	if runtime.GOOS == "windows" {
		bits = 32
	}
	value, _, _ := scanLegacyLongWidth(windowText46AF00(itemAmountDialog.amountInput), 10, legacyLongPrefixes{}, bits)
	return uint32(value)
}

func Nox_gui_itemAmountState() (active bool, amount, maxAmount uint32) {
	if !itemAmountDialog.active || itemAmountDialog.amountInput == nil {
		return false, 0, 0
	}
	return true, readItemAmount(), itemAmountDialog.maxAmount
}

func Nox_gui_itemAmountPrice() (enabled bool, unitPrice uint32) {
	if !itemAmountDialog.active || itemAmountDialog.priceMode == 0 {
		return false, 0
	}
	return true, itemAmountDialog.unitPrice
}

func setItemAmountText(win *gui.Window, text *uint16) {
	if win != nil {
		win.DispatchWindowMessage(gui.AsWindowPointerEvent(16385, unsafe.Pointer(text), 0))
	}
}

func setItemAmountNumber(win *gui.Window, offset uintptr, value uint32) {
	text := memmap.PtrT[[16]uint16](0x5D4594, offset)
	alloc.StrCopyZero16(text[:], strconv.FormatInt(int64(int32(value)), 10))
	setItemAmountText(win, &text[0])
}

func writeItemAmount(amount uint32) {
	setItemAmountNumber(itemAmountDialog.amountInput, 1319164, amount)
	if itemAmountDialog.priceMode != 0 {
		setItemAmountNumber(itemAmountDialog.priceLabel, 1319068, itemAmountDialog.unitPrice*amount)
	}
}

// GAME.EXE 004C0489 copies the five PE32 words to Drawable +0x1B0.
func copyItemAmountAttributes(item *client.Drawable, attrs *itemAmountAttributes) {
	if item == nil || attrs == nil {
		return
	}
	fields := (*client.DrawableUnionItem)(unsafe.Pointer(&item.Union))
	fields.EffectivenessModifier, fields.MaterialModifier = attrs.modifiers[0], attrs.modifiers[1]
	fields.FirstEnchantment, fields.SecondEnchantment = attrs.modifiers[2], attrs.modifiers[3]
	fields.CurrentCharges = int16(attrs.packedCharges)
	fields.MaxCharges = int16(attrs.packedCharges >> 16)
}

func callItemAmountAction(callback itemAmountAction, pos *ntype.Point32, amount uint32) {
	if callback.run != nil {
		callback.run(pos, *itemAmountWord(1319244), *itemAmountWord(1319240), amount, *itemAmountWord(1319252))
	}
}

func invokeItemAmount(callback itemAmountAction, amount uint32) {
	pos := itemAmountDialog.root.Offs()
	origin := ntype.Point32{
		X: int32(pos.X) + int32(legacyWords.itemAmountAnchorOffsetX_5B3CA0),
		Y: int32(pos.Y) + int32(legacyWords.itemAmountAnchorOffsetY_5B3CA4),
	}
	callItemAmountAction(callback, &origin, amount)
}

func toggleItemAmount_4BFD40() {
	root := itemAmountDialog.root
	if itemAmountDialog.active {
		root.Hide()
		root.SetEnabled(false)
		root.StackPop()
		deleteItemAmountDrawable()
		itemAmountDialog.active = false
		return
	}
	root.SetEnabled(true)
	root.StackPush()
	root.ShowModal()
	itemAmountDialog.active = true
}

func itemAmountPointerEvent_4BFDD0(win *gui.Window, event int32, packed uintptr) int32 {
	switch event {
	case 5, 9, 13:
		x, y := int32(uint16(packed)), int32(uint16(packed>>16))
		pos, size := win.GlobalPos(), win.Size()
		left, top := int32(pos.X), int32(pos.Y)
		if x < left || x > left+int32(size.X) || y < top || y > top+int32(size.Y) {
			ItemAmountCancel4BFE40()
		}
		return 1
	case 6, 7, 10, 11, 14, 15:
		return 1
	default:
		return 0
	}
}

func ItemAmountCancel4BFE40() int {
	if !itemAmountDialog.active {
		return 0
	}
	invokeItemAmount(itemAmountDialog.cancel, min(readItemAmount(), itemAmountDialog.maxAmount))
	toggleItemAmount_4BFD40()
	return 1
}

func Nox_gui_itemAmount_init_4BFEF0() int {
	itemAmountDialog.priceMode = 0
	root := Nox_new_window_from_file("MultMove.wnd", gui.WrapFuncC(itemAmountProc.controls))
	itemAmountDialog.root = root
	if root == nil {
		return 0
	}
	root.SetMessageProcC(itemAmountProc.controls)
	root.SetInputProcC(itemAmountProc.pointer)
	root.SetDrawC(itemAmountProc.draw)
	itemAmountDialog.amountInput = root.ChildByID(3601)
	itemAmountDialog.priceLabel = root.ChildByID(3607)
	root.Hide()
	root.SetEnabled(false)

	width, height := uint32(clientDisplayStorageNative.width), uint32(clientDisplayStorageNative.height)
	*itemAmountWord(1319108), *itemAmountWord(1319112) = 0, 0
	*itemAmountWord(1319116), *itemAmountWord(1319120) = width, height
	*itemAmountWord(1319140), *itemAmountWord(1319144) = width, height
	*itemAmountWord(1319124), *itemAmountWord(1319128) = 0, 0

	names := [...]string{
		"MultiMoveBase", "MultiMoveUpLit", "MultiMoveDownLit", "MultiMoveYesPressed",
		"MultiMoveNoPressed", "MultiMoveBaseNoTag", "MultiMoveYesPressedNoTag", "MultiMoveNoPressedNoTag",
	}
	for i, name := range names {
		img := Nox_xxx_gLoadImg(name).C()
		itemAmountDialog.images[i] = img
		mirrorItemAmountPointer(1319196+4*uintptr(i), unsafe.Pointer(img))
	}
	return 1
}

func drawItemAmountDialog_4C0030(win *gui.Window) int32 {
	render := GetClient().R2()
	render.DrawRectFilledAlpha(0, 0, int(clientDisplayStorageNative.width), int(clientDisplayStorageNative.height))
	off := win.Offs()
	pos := image.Pt(int(int32(off.X)), int(int32(off.Y)))
	drawImage := func(index int) {
		render.DrawImageAt(render.GetBag().AsImage(itemAmountDialog.images[index]), pos)
	}
	base, yes, no := itemAmountImageBaseWithoutTag, itemAmountImageYesWithoutTag, itemAmountImageNoWithoutTag
	if itemAmountDialog.priceMode != 0 {
		base, yes, no = itemAmountImageBase, itemAmountImageYes, itemAmountImageNo
	}
	drawImage(base)
	item := itemAmountDialog.drawable
	item.SetPos(image.Pt(int(int32(pos.X)+int32(legacyWords.itemAmountAnchorOffsetX_5B3CA0)), int(int32(pos.Y)+int32(legacyWords.itemAmountAnchorOffsetY_5B3CA4))))
	viewport := packedGUIViewport(1319108)
	item.CallDraw(&viewport)

	root := itemAmountDialog.root
	overlays := [...]struct {
		id    uint
		image int
	}{{3603, itemAmountImageDown}, {3602, itemAmountImageUp}, {3604, yes}, {3605, no}}
	for _, part := range overlays {
		if root.ChildByID(part.id).DrawData().StateFlags&4 != 0 {
			drawImage(part.image)
		}
	}
	return 1
}

func HandleItemAmountButton_4C01C0(_ *gui.Window, event int, control *gui.Window, _ uintptr) {
	if int32(event) != 16391 || !itemAmountDialog.active {
		return
	}
	// GAME.EXE 004C01F1 saves the selected control before playing the click sound.
	buttonID := int32(control.ID())
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch buttonID {
	case 3602:
		if amount := readItemAmount() + 1; amount <= itemAmountDialog.maxAmount {
			writeItemAmount(amount)
		}
	case 3603:
		if amount := readItemAmount(); amount > 1 {
			writeItemAmount(amount - 1)
		}
	case 3604, 3606:
		invokeItemAmount(itemAmountDialog.accept, min(readItemAmount(), itemAmountDialog.maxAmount))
		toggleItemAmount_4BFD40()
	case 3605:
		ItemAmountCancel4BFE40()
	}
}

func deleteItemAmountDrawable() {
	if dr := itemAmountDialog.drawable; dr != nil {
		GetClient().FreeDrawable_45A4B0(dr)
	}
	itemAmountDialog.drawable = nil
}

func Nox_gui_itemAmount_free_4C03E0() {
	deleteItemAmountDrawable()
	itemAmountDialog.root.Destroy()
	itemAmountDialog.root, itemAmountDialog.amountInput, itemAmountDialog.priceLabel = nil, nil, nil
	itemAmountDialog.priceMode = 0
	itemAmountDialog.active = false
}

func openItemAmount(title *uint16, x, y int32, id, thing uint32, attrs *itemAmountAttributes, maximum, extra uint32, accept, cancel itemAmountAction) {
	setItemAmountText(itemAmountDialog.root.ChildByID(3606), title)
	item := GetClient().NewDrawableForThing_45A240(int(int32(thing)))
	itemAmountDialog.drawable = item
	item.ObjFlags |= 0x40000000
	copyItemAmountAttributes(item, attrs)
	itemAmountDialog.accept = accept
	itemAmountDialog.cancel = cancel
	mirrorItemAmountPointer(1319160, accept.identity)
	mirrorItemAmountPointer(1319100, cancel.identity)
	*itemAmountWord(1319240), *itemAmountWord(1319244) = thing, id
	itemAmountDialog.maxAmount = maximum
	*itemAmountWord(1319252) = extra
	toggleItemAmount_4BFD40()
	positionItemAmount_4C0560(x, y)
	writeItemAmount(1)
	if itemAmountDialog.priceMode == 0 {
		text := memmap.PtrUint16(0x5D4594, 1319068)
		formatWithArgs(text, 0x3fffffff, memmap.PtrUint16(0x5D4594, 1319272), formatArguments{})
		setItemAmountText(itemAmountDialog.priceLabel, text)
	}
}

func positionItemAmount_4C0560(x, y int32) int32 {
	root := itemAmountDialog.root
	size := root.Size()
	width, height := int32(size.X), int32(size.Y)
	display := clientDisplayStorageNative
	x = max(0, x-int32(legacyWords.itemAmountAnchorOffsetX_5B3CA0))
	y = max(0, y-int32(legacyWords.itemAmountAnchorOffsetY_5B3CA4))
	if x+width >= display.width {
		x = display.width - width
	}
	if y+height >= display.height {
		y = display.height - height
	}
	if root == nil {
		return -2
	}
	root.SetPos(image.Pt(int(x), int(y)))
	return 0
}

func itemAmountSetPrice_4C05F0(mode, price int32) int32 {
	itemAmountDialog.priceMode = uint32(mode)
	itemAmountDialog.unitPrice = uint32(price)
	return mode
}
