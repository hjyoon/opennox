package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

func Nox_xxx_clientUpdateButtonRow_45E110(index int) {
	setQuickbarRow(int32(index))
}

func Nox_xxx_buttonsGetSelectedRow_45E180() int { return int(quickbarRow()) }

func Nox_xxx_quickBarSetSpell(spell, slot int) {
	quickbarSetSpell45DC40(mainQuickbarData_5A7968(), int32(spell), int32(slot))
}

func Nox_xxx_quickBarSpell(slot int) int {
	index := int32(slot)
	if index < 0 || index >= 5 {
		return 0
	}
	row := quickbarSelectedRow(mainQuickbarData_5A7968())
	if row == nil {
		return 0
	}
	return int(*quickbarWordAt(row, uintptr(8*index)))
}

func Nox_client_trapSetSelect_4604B0(index int) {
	setQuickbarTrapRow(int32(index))
}

func ResetSpellFlashCounters_45DB90() {
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, spellFlashCounterOffset_6D495C)), 136))
	*memmap.PtrUint8(0x5D4594, spellFlashCounterOffset_6D495C+136) = 0
}

func ClearQuickbarAndAbilityLevels_460380() unsafe.Pointer {
	abilities := clientAbilityStates()
	for index := range abilities {
		abilities[index].learnedLevel = 0
	}
	return ClearQuickbarSlots_4602F0()
}

func QuickbarSpellTargeting_460650() int {
	return int(memmap.Int32(0x5D4594, quickbarSpellTargetingOffset_6D430C))
}

func quickbarButton(base unsafe.Pointer, slot int32) *gui.Window {
	if set := quickbarWindowsFor(base, false); set != nil && slot >= 0 && slot < 5 {
		return set.buttons[slot]
	}
	return nil
}

func closeTrapQuickbar_461010() {
	if quickbarControlStorage.trapVisible == 0 {
		return
	}
	setQuickbarHidden(quickbarRoot(trapQuickbarData_6D4318()), 1)
	setQuickbarHidden(quickbarControlStorage.title, 0)
	quickbarIconStyle(quickbarControlStorage.trapConstruct, 0)
	playQuickbarSound(797, 100)
	quickbarControlStorage.trapVisible = 0
}

func toggleTrapQuickbar_461060() {
	if quickbarControlStorage.trapVisible == 1 {
		closeTrapQuickbar_461010()
		return
	}
	if memmap.Uint32(0x5D4594, QuickbarExpandedOffset_6D4918) == 1 {
		closeQuickbar()
	}
	setQuickbarHidden(quickbarRoot(trapQuickbarData_6D4318()), 0)
	setQuickbarHidden(quickbarControlStorage.title, 1)
	quickbarIconStyle(quickbarControlStorage.trapConstruct, 1)
	playQuickbarSound(796, 100)
	quickbarControlStorage.trapVisible = 1
}

func Nox_xxx_quickBarToggle_460920() {
	if memmap.Uint32(0x5D4594, QuickbarExpandedOffset_6D4918) != 0 {
		closeQuickbar()
		return
	}
	if quickbarControlStorage.expanded != 0 || PauseFXActive_57AF20() != 0 {
		return
	}
	if quickbarControlStorage.trapVisible == 1 {
		closeTrapQuickbar_461010()
	}
	main := mainQuickbarData_5A7968()
	if main == nil {
		return
	}
	for row := range 5 {
		expanded := expandedQuickbarRowData_6D4418(row)
		for slot := range 5 {
			src := unsafe.Add(main, uintptr(row*40+slot*8))
			dst := unsafe.Add(expanded, uintptr(slot*8))
			*quickbarWordAt(dst, 0) = *quickbarWordAt(src, 0)
			*quickbarByteAt(dst, 4) = *quickbarByteAt(src, 4)
			setQuickbarHidden(quickbarNugget(expanded, int32(slot)), 0)
		}
		setQuickbarHidden(quickbarRoot(expanded), 0)
		updateQuickbarIcons(expanded)
	}
	*memmap.PtrUint32(0x5D4594, quickbarSavedSelectedRowOffset_6D42FC) = uint32(*quickbarByteAt(main, quickbarSelectedRowFieldOffset))
	*quickbarByteAt(main, quickbarSelectedRowFieldOffset) = 4
	syncQuickbarSelectedRowPointer(main)
	updateQuickbarIcons(main)
	setQuickbarHidden(quickbarControlStorage.title, 1)
	playQuickbarSound(799, 100)
	*memmap.PtrUint32(0x5D4594, QuickbarExpandedOffset_6D4918) = 1
}

func setQuickbarVisible_460B90(show bool) {
	if !show && memmap.Uint32(0x5D4594, QuickbarExpandedOffset_6D4918) != 0 {
		Nox_xxx_quickBarToggle_460920()
	}
	hidden := int32(bool2int(!show))
	controls := quickbarControlStorage
	setQuickbarHidden(controls.trapConstruct, hidden)
	setQuickbarHidden(controls.right, hidden)
	setQuickbarHidden(controls.trapActivate, hidden)
	setQuickbarHidden(controls.left, hidden)
	setQuickbarHidden(controls.title, hidden)
	main := mainQuickbarData_5A7968()
	setQuickbarHidden(quickbarRoot(main), hidden)
	for slot := range int32(5) {
		setQuickbarHidden(quickbarButton(main, slot), hidden)
		setQuickbarHidden(quickbarNugget(main, slot), hidden)
	}
	trap := trapQuickbarData_6D4318()
	trapHidden := int32(bool2int(!show || controls.trapVisible == 0))
	setQuickbarHidden(quickbarRoot(trap), trapHidden)
	if show && controls.trapVisible != 0 {
		for slot := range int32(3) {
			setQuickbarHidden(quickbarButton(trap, slot), 0)
			setQuickbarHidden(quickbarNugget(trap, slot), 0)
		}
		setQuickbarHidden(controls.title, 1)
	}
}

func SetQuickbarVisible_460EA0(show int) { setQuickbarVisible_460B90(int32(show) != 0) }

func clearQuickbarDragState() {
	quickbarControlStorage.draggedSlot = nil
	*memmap.PtrUint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) = 0
	quickbarControlStorage.targetingAbility = 0
}

func destroyOwnedQuickbarWindow(win *gui.Window) int32 {
	if !GetClient().Cli().GUI.OwnsWindow(win) {
		return -2
	}
	win.Destroy()
	return 0
}

func destroyQuickbarWindow(win *gui.Window) int32 {
	if h := game2QuickbarTestHooks; h != nil && h.Destroy != nil {
		return h.Destroy(win.C())
	}
	return destroyOwnedQuickbarWindow(win)
}

func destroyQuickbarWindows() {
	for i := range quickbarWindowStorage {
		set := &quickbarWindowStorage[i]
		destroyQuickbarWindow(set.root)
		for j := range set.buttons {
			destroyQuickbarWindow(set.buttons[j])
			destroyQuickbarWindow(set.nuggets[j])
			destroyQuickbarWindow(set.nuggetChildren[j])
		}
		*set = quickbarWindowSet{}
	}
}

func DestroyGameplayQuickbar_460D50() {
	controls := quickbarControlStorage
	slots := [...]**gui.Window{
		&controls.trapConstruct, &controls.right, &controls.trapActivate,
		&controls.left, &controls.title, &controls.dragWindow,
	}
	for _, slot := range slots {
		destroyOwnedQuickbarWindow(*slot)
		*slot = nil
	}
	controls.bookButton = nil
	destroyQuickbarWindows()
	for row := range 5 {
		clear(memmap.PtrT[[11]uint32](0x5D4594, expandedQuickbarDataOffset_6D4418+256*uintptr(row)+208)[:])
	}
	clear(memmap.PtrT[[4]uint32](0x5D4594, 1048148)[:])
	clearQuickbarDragState()
}

func cancelQuickbarInputDrag() bool {
	controls := quickbarControlStorage
	if controls.draggedSlot == nil && memmap.Uint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) == 0 && controls.targetingAbility == 0 {
		return false
	}
	capture := controls.draggedSlot
	if capture == nil {
		capture = GetClient().Cli().GUI.Captured()
	}
	capture.Capture(false)
	clearQuickbarDragState()
	return true
}
