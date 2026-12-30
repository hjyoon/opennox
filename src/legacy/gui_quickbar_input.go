package legacy

import (
	"unsafe"

	spelllib "github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func quickbarDropSpell(spell int32, flags byte, x, y int32, source unsafe.Pointer) int32 {
	oldSpell := uint16(137)
	oldFlags := byte(0)
	trap := trapQuickbarData_6D4318()
	root := quickbarRoot(trap)
	shown := root != nil && root.GetFlags().IsHidden()
	if (shown || putQuickbarSpellInBox_45DEB0(trap, spell, x, y) == 0) && source != trap {
		first := 4
		if memmap.Uint32(0x5D4594, QuickbarExpandedOffset_6D4918) != 0 {
			first = 0
		}
		for i := first; i < 5; i++ {
			data := expandedQuickbarRowData_6D4418(i)
			slot := quickbarSlotAtPoint(data, x, y)
			row := quickbarSelectedRow(data)
			if slot >= 0 && row != nil {
				oldSpell = *(*uint16)(unsafe.Add(row, uintptr(8*slot)))
				oldFlags = *quickbarByteAt(row, uintptr(8*slot+4))
			}
			if putQuickbarSpellInBox_45DEB0(data, spell, x, y) == 0 {
				continue
			}
			if slot >= 0 && row != nil {
				v := flags
				if GetClient().Cli().DraggedSpellSource_477670() == 1 {
					v = byte(quickbarSpellHasFlags(uint32(spell), 0x600))
				}
				*quickbarByteAt(row, uintptr(8*slot+4)) = v
			}
			updateQuickbarIcons(data)
			break
		}
	}
	return int32(uint32(oldFlags) | (uint32(oldSpell) << 16))
}

func quickbarSlotAtPoint(data unsafe.Pointer, x, y int32) int32 {
	for i := int32(0); i < 5; i++ {
		w := quickbarButton(data, i)
		if w != nil && g2qPointIn(w, x, y) {
			return i
		}
	}
	return -1
}

func setQuickbarSpellCursor_45DF60(spell int32, flags byte) int32 {
	if spell != 0 {
		playQuickbarSound(int32(sound.SoundButtonPress), 100)
		if flags&1 == 0 || quickbarSpellHasFlags(uint32(spell), 0x2000) != 0 {
			*memmap.PtrUint32(0x5D4594, quickbarTargetSpellOffset_6D4198) = uint32(spell)
			*memmap.PtrUint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) = 1
			return 0
		}
		queueQuickbarCast(spell, true)
		return 1
	}
	*memmap.PtrUint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) = 0
	return 0
}

func setQuickbarAbilityCursor_45DFC0(ability int32) int32 {
	if ability == 0 {
		quickbarControlStorage.targetingAbility = 0
		quickbarControlStorage.ability = 0
		return 0
	}
	abilityOffset := clientAbilityTableOffset_6D4268 + uintptr(clientAbilityRecordSize*ability)
	castImmediately := memmap.Uint32(0x5D4594, abilityOffset+clientAbilityCastImmediatelyFieldOffset)
	if castImmediately != 0 {
		quickbarControlStorage.targetingAbility = 0
		quickbarControlStorage.ability = 0
		sendQuickbarAbility_45DAF0(ability)
		playQuickbarSound(int32(sound.SoundButtonPress), 100)
		return int32(castImmediately)
	}
	quickbarControlStorage.targetingAbility = 1
	quickbarControlStorage.ability = memmap.Uint32(0x5D4594, abilityOffset)
	playQuickbarSound(int32(sound.SoundButtonPress), 100)
	return 0
}

func handleQuickbarSlot_45EF50(win *gui.Window, event int, pos uint32, player *server.Player) int32 {
	data := quickbarDataForWindow(win)
	if data == nil {
		return 0
	}
	if localQuickbarPlayerHasFlag(2) {
		return 1
	}
	slot := int32(-1)
	for i := int32(0); i < 5; i++ {
		if quickbarButton(data, i) == win {
			slot = i
			break
		}
	}
	if slot < 0 {
		return 0
	}
	row := quickbarSelectedRow(data)
	if row == nil {
		return 0
	}
	spell := quickbarWordAt(row, uintptr(8*slot))
	x, y := int32(uint16(pos)), int32(pos>>16)
	switch event {
	case 5:
		if *spell == 0 || memmap.Uint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) != 0 || quickbarControlStorage.targetingAbility != 0 || g2qBlocked() != 0 || (player != nil && player.PlayerClass() != 0 && !g2qEnabled(*spell)) {
			return 1
		}
		g2qCaptureSet(win)
		g2qDragSave(*spell, 2)
		quickbarControlStorage.dragSourceData = data
		quickbarControlStorage.dragSourceRow = row
		playQuickbarSound(793, 100)
		return 1
	case 6, 7:
		if g2qCapture() == nil {
			return 1
		}
		target := quickbarSlotAtPoint(data, x, y)
		if g2qBlocked() == 0 && memmap.Uint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) == 0 && quickbarControlStorage.targetingAbility == 0 {
			if target == slot {
				quickbarControlStorage.draggedSlot = win
				if data != trapQuickbarData_6D4318() {
					if player != nil && player.PlayerClass() != 0 {
						if g2qEnabled(*spell) {
							g2qCursor(*spell, *quickbarByteAt(row, uintptr(8*slot+4)))
							g2qStore(slot)
						}
					} else {
						g2qAbility(*spell)
						g2qStore(slot)
					}
				}
			} else if target >= 0 {
				g2qEventSwap(data, slot, target)
				playQuickbarSound(794, 100)
				g2qEventUpdate(data)
			} else {
				dropped := g2qEventDrop(*spell, *quickbarByteAt(row, uintptr(8*slot+4)), x, y, data)
				replacement := dropped >> 16
				if replacement == 137 {
					if !g2qPointRect(x, y) && (quickbarControlStorage.dragSourceRow == nil || quickbarControlStorage.dragSourceRow == row) {
						replacement = 0
						dropped = 0
					}
				}
				if replacement != 137 {
					*spell = replacement
					*quickbarByteAt(row, uintptr(8*slot+4)) = byte(dropped)
					if data != trapQuickbarData_6D4318() {
						g2qEventUpdate(data)
					}
				}
			}
		} else if quickbarControlStorage.targetingAbility != 0 && target < 0 {
			g2qCancelAbility()
			quickbarControlStorage.targetingAbility = 0
		} else if memmap.Uint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) != 0 {
			if target < 0 {
				g2qTarget(memmap.Uint32(0x5D4594, quickbarTargetSpellOffset_6D4198))
			}
			*memmap.PtrUint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) = 0
		}
		if memmap.Uint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) == 0 && quickbarControlStorage.targetingAbility == 0 {
			g2qCaptureClear(win)
			quickbarControlStorage.draggedSlot = nil
		}
		g2qDragClear()
		return 1
	case 8, 12, 16:
		return 0
	default:
		return 1
	}
}

func swapQuickbarSlots(data unsafe.Pointer, a, b int32) {
	row := quickbarSelectedRow(data)
	if row == nil || a < 0 || a >= 5 || b < 0 || b >= 5 {
		return
	}
	p, q := unsafe.Add(row, uintptr(8*a)), unsafe.Add(row, uintptr(8*b))
	tmp := *(*[8]byte)(p)
	*(*[8]byte)(p) = *(*[8]byte)(q)
	*(*[8]byte)(q) = tmp
	if w := quickbarButton(data, a); w != nil {
		setQuickbarSpellTooltip(w, *quickbarWordAt(p, 0))
	}
	if w := quickbarButton(data, b); w != nil {
		setQuickbarSpellTooltip(w, *quickbarWordAt(q, 0))
	}
}

func swapQuickbarSlotsAcrossRows_45F390(sourceRow, destinationRow unsafe.Pointer, sourceSlot, destinationSlot int32) {
	source := unsafe.Add(sourceRow, uintptr(8*sourceSlot))
	destination := unsafe.Add(destinationRow, uintptr(8*destinationSlot))
	sourceSpell, sourceCastData := quickbarWordAt(source, 0), quickbarWordAt(source, 4)
	destinationSpell, destinationCastData := quickbarWordAt(destination, 0), quickbarWordAt(destination, 4)
	spell := *sourceSpell
	previousSpell, previousCastData := *destinationSpell, *destinationCastData
	*destinationSpell = spell
	// The original reads the second source word after the first destination write.
	*destinationCastData = *sourceCastData
	*sourceSpell, *sourceCastData = previousSpell, previousCastData
	if button := quickbarButton(mainQuickbarData_5A7968(), destinationSlot); button != nil {
		setQuickbarSpellTooltip(button, *destinationSpell)
	}
}

func g2qCapture() *gui.Window {
	if h := game2QuickbarTestHooks; h != nil && h.Capture != nil {
		return (*gui.Window)(h.Capture())
	}
	return GetClient().Cli().GUI.Captured()
}
func g2qCaptureSet(w *gui.Window) {
	if h := game2QuickbarTestHooks; h != nil && h.SetCapture != nil {
		h.SetCapture(unsafe.Pointer(w))
		return
	}
	w.Capture(true)
}
func g2qCaptureClear(w *gui.Window) {
	if h := game2QuickbarTestHooks; h != nil && h.ClearCapture != nil {
		h.ClearCapture(unsafe.Pointer(w))
		return
	}
	w.Capture(false)
}
func g2qDragSave(spell uint32, kind int32) {
	if h := game2QuickbarTestHooks; h != nil && h.DragSave != nil {
		h.DragSave(spell, kind)
		return
	}
	GetClient().Cli().StoreDraggedSpell_477640(spell, kind)
}
func g2qDragClear() {
	if h := game2QuickbarTestHooks; h != nil && h.DragClear != nil {
		h.DragClear()
		return
	}
	GetClient().Cli().ClearDraggedSpell_477660()
}
func g2qBlocked() int32 {
	if h := game2QuickbarTestHooks; h != nil && h.Blocked != nil {
		return int32(h.Blocked())
	}
	return int32(PauseFXActive_57AF20())
}
func g2qEnabled(spell uint32) bool {
	if h := game2QuickbarTestHooks; h != nil && h.Enabled != nil {
		return h.Enabled(spell)
	}
	return GetServer().S().Spells.DefByInd(spelllib.ID(int32(spell))).IsEnabled()
}
func g2qPointIn(w *gui.Window, x, y int32) bool {
	if h := game2QuickbarTestHooks; h != nil && h.PointIn != nil {
		return h.PointIn(unsafe.Pointer(w), int32(x), int32(y))
	}
	return quickbarWindowContains(w, x, y)
}
func g2qPointRect(x, y int32) bool {
	if h := game2QuickbarTestHooks; h != nil && h.PointRect != nil {
		return h.PointRect(int32(x), int32(y))
	}
	point := ntype.Point32{X: x, Y: y}
	return guiGeometryPointInRect4281F0(&point, quickbarDropBounds_5A7A18()) != 0
}
func g2qEventDrop(spell uint32, flag byte, x, y int32, data unsafe.Pointer) uint32 {
	if h := game2QuickbarTestHooks; h != nil && h.Drop != nil {
		return h.Drop(spell, flag, int32(x), int32(y), data)
	}
	return uint32(quickbarDropSpell(int32(spell), flag, x, y, data))
}
func g2qTarget(spell uint32) {
	if h := game2QuickbarTestHooks; h != nil && h.TargetClick != nil {
		h.TargetClick(spell)
		return
	}
	queueQuickbarCast(int32(spell), false)
}
func g2qStore(slot int32) {
	if h := game2QuickbarTestHooks; h != nil && h.StoreButton != nil {
		h.StoreButton(int32(slot))
		return
	}
	storeLastQuickbarButton_45DAD0(slot)
}
func g2qAbility(spell uint32) int32 {
	if h := game2QuickbarTestHooks; h != nil && h.AbilityCursor != nil {
		return int32(h.AbilityCursor(spell))
	}
	return setQuickbarAbilityCursor_45DFC0(int32(spell))
}
func g2qCursor(spell uint32, flag byte) int32 {
	if h := game2QuickbarTestHooks; h != nil && h.SpellCursor != nil {
		return int32(h.SpellCursor(spell, flag))
	}
	return setQuickbarSpellCursor_45DF60(int32(spell), flag)
}
func g2qEventSwap(data unsafe.Pointer, a, b int32) {
	if h := game2QuickbarTestHooks; h != nil && h.EventSwap != nil {
		h.EventSwap(data, int32(a), int32(b))
		return
	}
	swapQuickbarSlots(data, a, b)
}
func g2qEventUpdate(data unsafe.Pointer) {
	if h := game2QuickbarTestHooks; h != nil && h.EventUpdate != nil {
		h.EventUpdate(data)
		return
	}
	updateQuickbarIcons(data)
}

func g2qCancelAbility() {
	if h := game2QuickbarTestHooks; h != nil && h.CancelAbility != nil {
		h.CancelAbility()
		return
	}
	sendPendingQuickbarAbility_4611B0()
}

func putQuickbarSpellInBox_45DEB0(data unsafe.Pointer, spell, x, y int32) int32 {
	slot := quickbarSlotAtPoint(data, x, y)
	if slot < 0 {
		return 0
	}
	if data == trapQuickbarData_6D4318() {
		if !GetServer().S().Spells.CanUseInTraps(spelllib.ID(spell)) {
			quickbarTrapError("RestrictedTrapSpell")
			return 0
		}
		row := (*[5]quickbarSpellSlot)(quickbarSelectedRow(data))
		if row == nil {
			return 0
		}
		for _, candidate := range row[:quickbarTrapSpellSlots] {
			if candidate.actionID == uint32(spell) {
				quickbarTrapError("OneSpellPerTrap")
				return 0
			}
		}
	}
	quickbarSetSpell45DC40(data, spell, slot)
	return 1
}

func quickbarTrapError(key string) {
	printOriginalLocalizedCenterMessage_445490(key, quickbarStringsFile)
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundNoCanDo, 100)
}

func quickbarWindowContains(win *gui.Window, x, y int32) bool {
	pos, size := win.GlobalPos(), win.Size()
	left, top := int32(pos.X), int32(pos.Y)
	return x >= left && x <= left+int32(size.X) && y >= top && y <= top+int32(size.Y)
}

func localQuickbarPlayerHasFlag(flags uint32) bool {
	drawable := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	return drawable != nil && uint32(drawable.ObjFlags)&flags == flags
}

func queueQuickbarCast(id int32, immediate bool) int32 {
	pendingSpell := game2BookU(PendingQuickbarSpellOffset_6D4300)
	if *pendingSpell != 0 {
		return 0
	}
	*pendingSpell = uint32(id)
	*memmap.PtrUint8(0x5D4594, pendingQuickbarSpellByteOffset_6D4304) = 0
	MarkLegacyInputSlotFrame_4160D0(5)
	if !immediate {
		*game2BookU(quickbarSpellTargetingOffset_6D430C) = 0
	}
	*game2BookU(pendingQuickbarCastFlagsOffset_6D4308) = uint32(bool2int(immediate))
	return 1
}

func sendPendingQuickbarAbility_4611B0() int32 {
	state := quickbarControlStorage
	if state.ability == 0 {
		return 0
	}
	result := sendQuickbarAbility_45DAF0(int32(state.ability))
	state.ability, state.targetingAbility = 0, 0
	return result
}
