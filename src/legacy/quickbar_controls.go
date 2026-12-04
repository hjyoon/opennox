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
	quickbarSetSpell45DC40(g2qMain(), int32(spell), int32(slot))
}

func Nox_xxx_quickBarSpell(slot int) int {
	index := int32(slot)
	if index < 0 || index >= 5 {
		return 0
	}
	row := quickbarSelectedRow(g2qMain())
	if row == nil {
		return 0
	}
	return int(*g2qW(row, uintptr(8*index)))
}

func Nox_client_trapSetSelect_4604B0(index int) {
	setQuickbarTrapRow(int32(index))
}

func ResetSpellFlashCounters_45DB90() {
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, spellFlashCounterOffset_6D495C)), 136))
	*memmap.PtrUint8(0x5D4594, spellFlashCounterOffset_6D495C+136) = 0
}

func resetQuickbarCooldowns() unsafe.Pointer {
	for offset := 1047764 + 24 + 16; offset < 1047924; offset += 24 {
		*memmap.PtrUint32(0x5D4594, uintptr(offset)) = 0
	}
	return clearQuickbarForSaveLoad()
}

func Sub_460380() { resetQuickbarCooldowns() }

func Nox_xxx_guiSpell_460650() int {
	return int(memmap.Int32(0x5D4594, 1047928))
}

func quickbarButton(base unsafe.Pointer, slot int32) *gui.Window {
	if set := quickbarWindowsFor(base, false); set != nil && slot >= 0 && slot < 5 {
		return set.buttons[slot]
	}
	return nil
}

func closeTrapQuickbar() {
	if quickbarControlStorage.trapVisible == 0 {
		return
	}
	setQuickbarHidden(quickbarRoot(g2qTrap()), 1)
	setQuickbarHidden(quickbarControlStorage.title, 0)
	quickbarIconStyle(quickbarControlStorage.trapConstruct, 0)
	g2qSound(797, 100)
	quickbarControlStorage.trapVisible = 0
}

func toggleTrapQuickbar() {
	if quickbarControlStorage.trapVisible == 1 {
		closeTrapQuickbar()
		return
	}
	if memmap.Uint32(0x5D4594, 1049476) == 1 {
		closeQuickbar()
	}
	setQuickbarHidden(quickbarRoot(g2qTrap()), 0)
	setQuickbarHidden(quickbarControlStorage.title, 1)
	quickbarIconStyle(quickbarControlStorage.trapConstruct, 1)
	g2qSound(796, 100)
	quickbarControlStorage.trapVisible = 1
}

func Nox_xxx_quickBarToggle_460920() {
	if memmap.Uint32(0x5D4594, 1049476) != 0 {
		closeQuickbar()
		return
	}
	if quickbarControlStorage.expanded != 0 || PauseFXActive_57AF20() != 0 {
		return
	}
	if quickbarControlStorage.trapVisible == 1 {
		closeTrapQuickbar()
	}
	main := g2qMain()
	if main == nil {
		return
	}
	for row := range 5 {
		expanded := g2qExpanded(row)
		for slot := range 5 {
			src := unsafe.Add(main, uintptr(row*40+slot*8))
			dst := unsafe.Add(expanded, uintptr(slot*8))
			*g2qW(dst, 0) = *g2qW(src, 0)
			*g2qB(dst, 4) = *g2qB(src, 4)
			setQuickbarHidden(quickbarNugget(expanded, int32(slot)), 0)
		}
		setQuickbarHidden(quickbarRoot(expanded), 0)
		updateQuickbarIcons(expanded)
	}
	*memmap.PtrUint32(0x5D4594, 1047912) = uint32(*g2qB(main, 200))
	*g2qB(main, 200) = 4
	g2qMirror(main)
	updateQuickbarIcons(main)
	setQuickbarHidden(quickbarControlStorage.title, 1)
	g2qSound(799, 100)
	*memmap.PtrUint32(0x5D4594, 1049476) = 1
}

func setQuickbarVisible(show bool) {
	if !show && memmap.Uint32(0x5D4594, 1049476) != 0 {
		Nox_xxx_quickBarToggle_460920()
	}
	hidden := int32(bool2int(!show))
	controls := quickbarControlStorage
	setQuickbarHidden(controls.trapConstruct, hidden)
	setQuickbarHidden(controls.right, hidden)
	setQuickbarHidden(controls.trapActivate, hidden)
	setQuickbarHidden(controls.left, hidden)
	setQuickbarHidden(controls.title, hidden)
	main := g2qMain()
	setQuickbarHidden(quickbarRoot(main), hidden)
	for slot := range int32(5) {
		setQuickbarHidden(quickbarButton(main, slot), hidden)
		setQuickbarHidden(quickbarNugget(main, slot), hidden)
	}
	trap := g2qTrap()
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

func Sub_460EA0(show int) { setQuickbarVisible(int32(show) != 0) }

func clearQuickbarDragState() {
	quickbarControlStorage.draggedSlot = nil
	*memmap.PtrUint32(0x5D4594, 1047928) = 0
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
		clear(memmap.PtrT[[11]uint32](0x5D4594, 1048196+256*uintptr(row)+208)[:])
	}
	clear(memmap.PtrT[[4]uint32](0x5D4594, 1048148)[:])
	clearQuickbarDragState()
}

func cancelQuickbarInputDrag() bool {
	controls := quickbarControlStorage
	if controls.draggedSlot == nil && memmap.Uint32(0x5D4594, 1047928) == 0 && controls.targetingAbility == 0 {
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
