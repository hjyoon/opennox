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
	spell := *g2qW(row, uintptr(8*index))
	flags := *g2qB(row, uintptr(8*index+4))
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
	if index >= 0 && index < 5 && memmap.Uint32(0x5D4594, 1049476) == 0 && quickbarControlStorage.expanded == 0 {
		data := g2qMain()
		if data == nil {
			return index
		}
		*g2qB(data, 200) = byte(index)
		if worldOwnerStorage.localClientPlayerWord_853BB0 != 0 {
			g2qSound(798, 100)
		}
		g2qMirror(data)
		return updateQuickbarIcons(data)
	}
	return index
}

func quickbarRow() byte {
	if p := g2qMain(); p != nil {
		return *g2qB(p, 200)
	}
	return 0
}

func setQuickbarTrapRow(index int32) int32 {
	if index >= 0 && index < 3 {
		*memmap.PtrUint8(0x5D4594, 1048140) = byte(index)
		g2qTrapMirror()
		return int32(5 * byte(index))
	}
	return index
}

func quickbarSelectedRow(base unsafe.Pointer) unsafe.Pointer {
	if base == nil {
		return nil
	}
	row := *(*byte)(unsafe.Add(base, 200))
	if row >= 5 {
		return nil
	}
	return unsafe.Add(base, 40*uintptr(row))
}

func quickbarTrapSelectedRow() unsafe.Pointer {
	row := *memmap.PtrUint8(0x5D4594, 1048140)
	if row >= 3 {
		return nil
	}
	return memmap.PtrOff(0x5D4594, 1047940+40*uintptr(row))
}

type quickbarSpellSlot struct {
	id   uint32
	mode uint8
	_    [3]byte
}

func restoreQuickbarBackup() int32 {
	rows := (*[5][5]quickbarSpellSlot)(g2qMain())
	if rows == nil {
		return 0
	}
	for slot := range rows[0] {
		for row := range rows {
			off := uintptr(1047564 + 40*row + 8*slot)
			rows[row][slot].id = memmap.Uint32(0x5D4594, off)
			rows[row][slot].mode = memmap.Uint8(0x5D4594, off+4)
		}
	}
	return 232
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

func g2qSound(id, vol int32) {
	if h := game2QuickbarTestHooks; h != nil && h.Sound != nil {
		h.Sound(id, vol)
		return
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.ID(id), int(vol))
}
func g2qB(p unsafe.Pointer, o uintptr) *byte   { return (*byte)(unsafe.Add(p, o)) }
func g2qW(p unsafe.Pointer, o uintptr) *uint32 { return (*uint32)(unsafe.Add(p, o)) }
func g2qMain() unsafe.Pointer                  { return worldOwnerStorage.quickbarData_5A7968 }
func g2qTrap() unsafe.Pointer                  { return memmap.PtrOff(0x5D4594, 1047940) }

func g2qMirror(p unsafe.Pointer) {
	if unsafe.Sizeof(uintptr(0)) == 4 && p != nil {
		*g2qW(p, 204) = uint32(uintptr(quickbarSelectedRow(p)))
	}
}
func g2qTrapMirror() {
	if unsafe.Sizeof(uintptr(0)) == 4 {
		*memmap.PtrUint32(0x5D4594, 1048144) = uint32(uintptr(quickbarTrapSelectedRow()))
	}
}

var ClientPlaySoundSpecial func(sound.ID, int)

func Nox_xxx_clientPlaySoundSpecial_452D80(id sound.ID, volume int) {
	if ClientPlaySoundSpecial != nil {
		ClientPlaySoundSpecial(sound.ID(int32(id)), int(int32(volume)))
	}
}

func g2qFlags(id, mask uint32) int32 {
	if h := game2QuickbarTestHooks; h != nil && h.SpellFlags != nil {
		return h.SpellFlags(id, mask)
	}
	return int32(bool2int(GetServer().S().Spells.HasFlags(spell.ID(int32(id)), things.SpellFlags(int32(mask)))))
}

func g2qTooltip(win *gui.Window, id uint32) {
	if h := game2QuickbarTestHooks; h != nil && h.Tooltip != nil {
		h.Tooltip(win.C(), id)
		return
	}
	title, _ := Nox_xxx_spellTitle_424930(int(int32(id)))
	win.DrawData().SetTooltip(GetClient().Cli().Strings(), title)
}

func quickbarInsertBook45DBE0(kind uintptr, spell, slot int32) uintptr {
	quickbarSetSpell45DC40(g2qMain(), spell, slot)
	if kind != 2 || slot < 0 || slot >= 5 || quickbarSelectedRow(g2qMain()) == nil {
		return kind
	}
	var flags uintptr
	if spell != 0 {
		flags = uintptr(g2qFlags(uint32(spell), 0x600))
	}
	base := g2qMain()
	row := quickbarSelectedRow(base)
	if row == nil {
		return kind
	}
	flag := g2qB(row, uintptr(8*slot+4))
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
	*g2qW(row, uintptr(8*slot)) = uint32(spell)
	if set := quickbarWindowsFor(data, false); set != nil {
		if win := set.buttons[slot]; win != nil {
			g2qTooltip(win, uint32(spell))
		}
	}
	if worldOwnerStorage.localClientPlayerWord_853BB0 != 0 {
		g2qSound(794, 100)
	}
}

func g2qExpanded(i int) unsafe.Pointer { return memmap.PtrOff(0x5D4594, 1048196+uintptr(256*i)) }

func quickbarRoot(data unsafe.Pointer) *gui.Window {
	if set := quickbarWindowsFor(data, false); set != nil {
		return set.root
	}
	return nil
}

func Nox_xxx_quickBarClose_4606B0() {
	closeQuickbar()
}

func Sub_4602F0() {
	clearQuickbarForSaveLoad()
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
	if memmap.Uint32(0x5D4594, 1049476) != 1 {
		return 0
	}
	main := g2qMain()
	if main == nil {
		return 0
	}
	for row := 0; row < 5; row++ {
		expanded := g2qExpanded(row)
		for slot := 0; slot < 5; slot++ {
			src := unsafe.Add(expanded, uintptr(slot*8))
			dst := unsafe.Add(main, uintptr(row*40+slot*8))
			*g2qW(dst, 0) = *g2qW(src, 0)
			*g2qB(dst, 4) = *g2qB(src, 4)
			setQuickbarHidden(quickbarNugget(expanded, int32(slot)), 1)
		}
		setQuickbarHidden(quickbarRoot(expanded), 1)
	}
	selected := memmap.Uint32(0x5D4594, 1047912)
	if selected >= 5 {
		selected = 0
	}
	*g2qB(main, 200) = byte(selected)
	g2qMirror(main)
	updateQuickbarIcons(main)
	setQuickbarHidden(quickbarControlStorage.title, 0)
	g2qSound(800, 100)
	*memmap.PtrUint32(0x5D4594, 1049476) = 0
	return 1
}
func clearQuickbarForSaveLoad() unsafe.Pointer {
	closeQuickbar()
	main := g2qMain()
	if main == nil {
		return nil
	}
	for row := 0; row < 5; row++ {
		expanded := g2qExpanded(row)
		for slot := 0; slot < 5; slot++ {
			dst := unsafe.Add(main, uintptr(40*row+8*slot))
			src := unsafe.Add(expanded, uintptr(8*slot))
			*g2qW(dst, 0) = 0
			*g2qB(dst, 4) = 0
			*g2qW(src, 0) = 0
			*g2qB(src, 4) = 0
		}
	}
	for row := 0; row < 3; row++ {
		for slot := 0; slot < 3; slot++ {
			p := unsafe.Add(g2qTrap(), uintptr(40*row+8*slot))
			*g2qW(p, 0) = 0
			*g2qB(p, 4) = 0
		}
	}
	updateQuickbarIcons(main)
	return main
}
