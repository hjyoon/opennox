package legacy

import (
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	quickbarTargetSpellOffset_6D4198            = 0x6D4198 - 0x5D4594 // 0045DFAC stores the spell selected for target casting.
	quickbarBackupSlotsOffset_6D41A0            = 0x6D41A0 - 0x5D4594 // 00461411 reads the saved slot IDs and cast flags.
	quickbarSavedSelectedRowOffset_6D42FC       = 0x6D42FC - 0x5D4594 // 004608B9 saves the row when expanding the bar.
	quickbarSpellTargetingOffset_6D430C         = 0x6D430C - 0x5D4594 // 0045DFB2 starts spell targeting.
	trapQuickbarDataOffset_6D4318               = 0x6D4318 - 0x5D4594 // 0046033A begins the trap slot rows.
	trapQuickbarSelectedRowOffset_6D43E0        = 0x6D43E0 - 0x5D4594 // 004603A0 reads the selected trap row.
	trapQuickbarSelectedRowPointerOffset_6D43E4 = 0x6D43E4 - 0x5D4594 // 004603D3 writes the PE32 row pointer.
	expandedQuickbarDataOffset_6D4418           = 0x6D4418 - 0x5D4594 // 004602FD begins the five expanded rows.
	QuickbarExpandedOffset_6D4918               = 0x6D4918 - 0x5D4594 // 00460907 marks the bar expanded.
	quickbarRestorePendingOffset_6D49EC         = 0x6D49EC - 0x5D4594 // 00461444 stores the pending restore word.

	quickbarSelectedRowFieldOffset        = 0xC8 // PE32 +0xC8, read by 00461369.
	quickbarSelectedRowPointerFieldOffset = 0xCC // PE32 +0xCC, the selected row pointer.
)

type quickbarControlState struct {
	trapConstruct, right, left, title, dragWindow    *gui.Window
	trapActivate, bookButton, draggedSlot            *gui.Window
	dragSourceData, dragSourceRow, font              unsafe.Pointer
	expanded, trapVisible, targetingAbility, ability uint32
}

type quickbarWindowSet struct {
	data                             unsafe.Pointer
	root                             *gui.Window
	buttons, nuggets, nuggetChildren [5]*gui.Window
}

var quickbarControlStorage, _ = alloc.New(quickbarControlState{})
var quickbarWindowStorage, _ = alloc.New([8]quickbarWindowSet{})

func quickbarWindowsFor(data unsafe.Pointer, create bool) *quickbarWindowSet {
	var empty *quickbarWindowSet
	for i := range quickbarWindowStorage {
		set := &quickbarWindowStorage[i]
		if set.data == data {
			return set
		}
		if set.data == nil && empty == nil {
			empty = set
		}
	}
	if create && empty != nil {
		empty.data = data
		return empty
	}
	return nil
}

func quickbarNugget(data unsafe.Pointer, index int32) *gui.Window {
	if set := quickbarWindowsFor(data, false); set != nil && index >= 0 && index < 5 {
		return set.nuggets[index]
	}
	return nil
}

func quickbarIconStyle(win *gui.Window, on int32) int32 {
	if h := game2QuickbarTestHooks; h != nil && h.Style != nil {
		return h.Style(unsafe.Pointer(win), on)
	}
	return int32(bool2int(guiGeometryStyle46AE10(win, on) != nil))
}

func updateQuickbarIcon(index int32, data unsafe.Pointer) int32 {
	row := quickbarSelectedRow(data)
	if row == nil || index < 0 || index >= 5 {
		return 0
	}
	spell := *quickbarWordAt(row, uintptr(8*index))
	flags := *quickbarByteAt(row, uintptr(8*index+4))
	return quickbarIconStyle(quickbarNugget(data, index), int32(bool2int(flags&1 != 0 && spell != 0)))
}

func updateQuickbarIcons(data unsafe.Pointer) int32 {
	var result int32
	for i := range int32(5) {
		result = updateQuickbarIcon(i, data)
	}
	return result
}

func setQuickbarRow(index int32) int32 {
	if index >= 0 && index < 5 && memmap.Uint32(0x5D4594, QuickbarExpandedOffset_6D4918) == 0 && quickbarControlStorage.expanded == 0 {
		data := mainQuickbarData_5A7968()
		if data == nil {
			return index
		}
		*quickbarByteAt(data, quickbarSelectedRowFieldOffset) = byte(index)
		if worldOwnerStorage.localClientPlayerWord_853BB0 != 0 {
			playQuickbarSound(798, 100)
		}
		syncQuickbarSelectedRowPointer(data)
		return updateQuickbarIcons(data)
	}
	return index
}

func quickbarRow() byte {
	if p := mainQuickbarData_5A7968(); p != nil {
		return *quickbarByteAt(p, quickbarSelectedRowFieldOffset)
	}
	return 0
}

func setQuickbarTrapRow(index int32) int32 {
	if index >= 0 && index < 3 {
		*memmap.PtrUint8(0x5D4594, trapQuickbarSelectedRowOffset_6D43E0) = byte(index)
		syncTrapQuickbarSelectedRowPointer()
		return int32(5 * byte(index))
	}
	return index
}

func quickbarSelectedRow(base unsafe.Pointer) unsafe.Pointer {
	if base == nil {
		return nil
	}
	row := *(*byte)(unsafe.Add(base, quickbarSelectedRowFieldOffset))
	if row >= 5 {
		return nil
	}
	return unsafe.Add(base, 40*uintptr(row))
}

func selectedTrapQuickbarRow_4604E0() uint8 {
	return memmap.Uint8(0x5D4594, trapQuickbarSelectedRowOffset_6D43E0)
}

func quickbarTrapSelectedRow() *[5]quickbarSpellSlot {
	row := selectedTrapQuickbarRow_4604E0()
	if row >= 3 {
		return nil
	}
	return memmap.PtrT[[5]quickbarSpellSlot](0x5D4594, trapQuickbarDataOffset_6D4318+40*uintptr(row))
}

type quickbarSpellSlot struct {
	actionID  uint32 // PE32 +0x00. Spell or warrior ability ID.
	castFlags uint8  // PE32 +0x04. 00461420 copies the cast flags from the backup.
	_         [3]byte
}

func RestoreQuickbarBackup_461400() int32 {
	rows := (*[5][5]quickbarSpellSlot)(mainQuickbarData_5A7968())
	if rows == nil {
		return 0
	}
	for slot := range rows[0] {
		for row := range rows {
			backupSlotOffset := uintptr(quickbarBackupSlotsOffset_6D41A0 + 40*row + 8*slot)
			rows[row][slot].actionID = memmap.Uint32(0x5D4594, backupSlotOffset)
			rows[row][slot].castFlags = memmap.Uint8(0x5D4594, backupSlotOffset+4)
		}
	}
	return 232 // EAX finishes at the last column offset plus five row strides.
}

func QuickbarRestorePending_461450() int {
	return int(memmap.Int32(0x5D4594, quickbarRestorePendingOffset_6D49EC))
}

func SetQuickbarRestorePending_461440(pending int) {
	*memmap.PtrInt32(0x5D4594, quickbarRestorePendingOffset_6D49EC) = int32(pending)
}

// Serial test seams control external UI/audio services.
type game2QuickbarHooks struct {
	Sound         func(int32, int32)
	Destroy       func(unsafe.Pointer) int32
	Hidden        func(unsafe.Pointer, int32) int32
	Style         func(unsafe.Pointer, int32) int32
	SpellFlags    func(uint32, uint32) int32
	Tooltip       func(unsafe.Pointer, uint32)
	Capture       func() unsafe.Pointer
	SetCapture    func(unsafe.Pointer)
	ClearCapture  func(unsafe.Pointer)
	DragSave      func(uint32, int32)
	DragClear     func()
	Blocked       func() int32
	Enabled       func(uint32) bool
	PointIn       func(unsafe.Pointer, int32, int32) bool
	PointRect     func(int32, int32) bool
	Drop          func(uint32, byte, int32, int32, unsafe.Pointer) uint32
	TargetClick   func(uint32)
	StoreButton   func(int32)
	AbilityCursor func(uint32) int32
	SpellCursor   func(uint32, byte) int32
	EventSwap     func(unsafe.Pointer, int32, int32)
	EventUpdate   func(unsafe.Pointer)
	CancelAbility func()
}

var game2QuickbarTestHooks *game2QuickbarHooks

func playQuickbarSound(id, vol int32) {
	if h := game2QuickbarTestHooks; h != nil && h.Sound != nil {
		h.Sound(id, vol)
		return
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.ID(id), int(vol))
}
func quickbarByteAt(data unsafe.Pointer, offset uintptr) *byte {
	return (*byte)(unsafe.Add(data, offset))
}
func quickbarWordAt(data unsafe.Pointer, offset uintptr) *uint32 {
	return (*uint32)(unsafe.Add(data, offset))
}
func mainQuickbarData_5A7968() unsafe.Pointer { return worldOwnerStorage.quickbarData_5A7968 }
func trapQuickbarData_6D4318() unsafe.Pointer {
	return memmap.PtrOff(0x5D4594, trapQuickbarDataOffset_6D4318)
}

func syncQuickbarSelectedRowPointer(p unsafe.Pointer) {
	if unsafe.Sizeof(uintptr(0)) == 4 && p != nil {
		*quickbarWordAt(p, quickbarSelectedRowPointerFieldOffset) = uint32(uintptr(quickbarSelectedRow(p)))
	}
}
func syncTrapQuickbarSelectedRowPointer() {
	if unsafe.Sizeof(uintptr(0)) == 4 {
		*memmap.PtrUint32(0x5D4594, trapQuickbarSelectedRowPointerOffset_6D43E4) = uint32(uintptr(unsafe.Pointer(quickbarTrapSelectedRow())))
	}
}

var ClientPlaySoundSpecial func(sound.ID, int)

func Nox_xxx_clientPlaySoundSpecial_452D80(id sound.ID, volume int) {
	if ClientPlaySoundSpecial != nil {
		ClientPlaySoundSpecial(sound.ID(int32(id)), int(int32(volume)))
	}
}

func quickbarSpellHasFlags(id, mask uint32) int32 {
	if h := game2QuickbarTestHooks; h != nil && h.SpellFlags != nil {
		return h.SpellFlags(id, mask)
	}
	return int32(bool2int(GetServer().S().Spells.HasFlags(spell.ID(int32(id)), things.SpellFlags(int32(mask)))))
}

func setQuickbarSpellTooltip(win *gui.Window, id uint32) {
	if h := game2QuickbarTestHooks; h != nil && h.Tooltip != nil {
		h.Tooltip(win.C(), id)
		return
	}
	title, _ := Nox_xxx_spellTitle_424930(int(int32(id)))
	win.DrawData().SetTooltip(GetClient().Cli().Strings(), title)
}

func quickbarInsertBook45DBE0(kind uintptr, spell, slot int32) uintptr {
	quickbarSetSpell45DC40(mainQuickbarData_5A7968(), spell, slot)
	if kind != 2 || slot < 0 || slot >= 5 || quickbarSelectedRow(mainQuickbarData_5A7968()) == nil {
		return kind
	}
	var flags uintptr
	if spell != 0 {
		flags = uintptr(quickbarSpellHasFlags(uint32(spell), 0x600))
	}
	base := mainQuickbarData_5A7968()
	row := quickbarSelectedRow(base)
	if row == nil {
		return kind
	}
	flag := quickbarByteAt(row, uintptr(8*slot+4))
	if flags != 0 {
		*flag = 1
		return flags
	}
	*flag = 0
	return uintptr(base)
}

func quickbarSetSpell45DC40(data unsafe.Pointer, spell, slot int32) {
	row := quickbarSelectedRow(data)
	if row == nil || slot < 0 || slot >= 5 {
		return
	}
	*quickbarWordAt(row, uintptr(8*slot)) = uint32(spell)
	if set := quickbarWindowsFor(data, false); set != nil {
		if win := set.buttons[slot]; win != nil {
			setQuickbarSpellTooltip(win, uint32(spell))
		}
	}
	if worldOwnerStorage.localClientPlayerWord_853BB0 != 0 {
		playQuickbarSound(794, 100)
	}
}

func expandedQuickbarRowData_6D4418(i int) unsafe.Pointer {
	return memmap.PtrOff(0x5D4594, expandedQuickbarDataOffset_6D4418+uintptr(256*i))
}

func quickbarRoot(data unsafe.Pointer) *gui.Window {
	if set := quickbarWindowsFor(data, false); set != nil {
		return set.root
	}
	return nil
}

func Nox_xxx_quickBarClose_4606B0() {
	closeQuickbar()
}

func setQuickbarHidden(w *gui.Window, hidden int32) int32 {
	if h := game2QuickbarTestHooks; h != nil && h.Hidden != nil {
		return h.Hidden(unsafe.Pointer(w), hidden)
	}
	if w == nil {
		return -2
	}
	w.SetHidden(hidden != 0)
	return 0
}
func closeQuickbar() int32 {
	if memmap.Uint32(0x5D4594, QuickbarExpandedOffset_6D4918) != 1 {
		return 0
	}
	main := mainQuickbarData_5A7968()
	if main == nil {
		return 0
	}
	for row := 0; row < 5; row++ {
		expanded := expandedQuickbarRowData_6D4418(row)
		for slot := 0; slot < 5; slot++ {
			src := unsafe.Add(expanded, uintptr(slot*8))
			dst := unsafe.Add(main, uintptr(row*40+slot*8))
			*quickbarWordAt(dst, 0) = *quickbarWordAt(src, 0)
			*quickbarByteAt(dst, 4) = *quickbarByteAt(src, 4)
			setQuickbarHidden(quickbarNugget(expanded, int32(slot)), 1)
		}
		setQuickbarHidden(quickbarRoot(expanded), 1)
	}
	selected := memmap.Uint32(0x5D4594, quickbarSavedSelectedRowOffset_6D42FC)
	if selected >= 5 {
		selected = 0
	}
	*quickbarByteAt(main, quickbarSelectedRowFieldOffset) = byte(selected)
	syncQuickbarSelectedRowPointer(main)
	updateQuickbarIcons(main)
	setQuickbarHidden(quickbarControlStorage.title, 0)
	playQuickbarSound(800, 100)
	*memmap.PtrUint32(0x5D4594, QuickbarExpandedOffset_6D4918) = 0
	return 1
}
func ClearQuickbarSlots_4602F0() unsafe.Pointer {
	closeQuickbar()
	main := mainQuickbarData_5A7968()
	if main == nil {
		return nil
	}
	for row := 0; row < 5; row++ {
		expanded := expandedQuickbarRowData_6D4418(row)
		for slot := 0; slot < 5; slot++ {
			dst := unsafe.Add(main, uintptr(40*row+8*slot))
			src := unsafe.Add(expanded, uintptr(8*slot))
			*quickbarWordAt(dst, 0) = 0
			*quickbarByteAt(dst, 4) = 0
			*quickbarWordAt(src, 0) = 0
			*quickbarByteAt(src, 4) = 0
		}
	}
	for row := 0; row < 3; row++ {
		for slot := 0; slot < 3; slot++ {
			p := unsafe.Add(trapQuickbarData_6D4318(), uintptr(40*row+8*slot))
			*quickbarWordAt(p, 0) = 0
			*quickbarByteAt(p, 4) = 0
		}
	}
	updateQuickbarIcons(main)
	return main
}
