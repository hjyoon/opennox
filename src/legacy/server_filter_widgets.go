package legacy

import (
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverWeaponFilterMaskOffset_6D3960          = 1045452 // GAME.EXE 0x4535E6 writes the enabled weapon bits.
	serverArmorFilterMaskOffset_6D3964           = 1045456 // GAME.EXE 0x4535F4 writes the enabled armor bits.
	serverWeaponFilterByteIndexBaseOffset_6D395F = 1045451 // GAME.EXE 0x45367A uses this base for its one-based byte index.
	serverEquipmentFilterRowCountsOffset_6D3974  = 1045472 // GAME.EXE 0x453281 stores the populated row count by equipment kind.
	serverSpellFilterMaskOffset_6D3984           = 1045488 // GAME.EXE 0x453F7B addresses the five-word spell allowance mask.
)

type serverWindowState struct {
	objectFilter *gui.Window
	objectList   *gui.Window
	spellFilter  *gui.Window
	spellNames   *gui.Window
	spellClasses *gui.Window
	players      *gui.Window // GAME.EXE 006D3A48.
	joinTeam     *gui.Window // GAME.EXE 006D3A4C.
	renameTeam   *gui.Window // GAME.EXE 006D3A50.
	options      *gui.Window // GAME.EXE 006D3D70, assigned at 00457596.
	ctfHUD       *gui.Window // GAME.EXE 006D39F8, read at 00455A11.
	flagballHUD  *gui.Window // GAME.EXE 006D3A18, read at 00455F21.
}

var serverWindows, _ = alloc.New(serverWindowState{})

var serverFilterCallbacks = map[unsafe.Pointer]func() int32{
	serverObjectFilterID: refreshServerObjectFilter_453750,
	serverSpellFilterID:  refreshServerSpellFilter_454120,
}

func serverEquipmentFilterBitEnabled_453080(bit int8) int32 {
	mask := uint32(1) << (uint8(bit) & 31)
	if legacyWords.serverEquipmentFilterArmorSelected_6D3968 != 0 {
		return int32(bool2int(serverArmorMaskHas_453690(mask)))
	}
	return int32(bool2int(serverWeaponMaskHas_453660(int32(mask))))
}

func serverArmorMaskHas_453690(mask uint32) bool {
	return mask&serverArmorAllowanceMask_453610() != 0
}

func serverWeaponMaskHas_453660(v int32) bool {
	if v <= 0 {
		// Preserve the original adjacent-byte read for the legacy ABI.
		return byte(v)&memmap.Uint8(0x5D4594, serverWeaponFilterByteIndexBaseOffset_6D395F) != 0
	}
	return serverWeaponAllowanceMask_453600().Allows(uint32(v))
}

func serverWeaponAllowanceMask_453600() *server.WeaponAllowanceMask {
	return memmap.PtrT[server.WeaponAllowanceMask](0x5D4594, serverWeaponFilterMaskOffset_6D3960)
}

func storeServerWeaponAllowanceMask_4535E0(value uint32) {
	*serverWeaponAllowanceMask_453600() = server.WeaponAllowanceMaskFromWord(value)
}

func serverArmorFilterMask_6D3964() *uint32 {
	return memmap.PtrUint32(0x5D4594, serverArmorFilterMaskOffset_6D3964)
}

func storeServerArmorAllowanceMask_4535F0(value uint32) {
	*serverArmorFilterMask_6D3964() = value
}

func serverArmorAllowanceMask_453610() uint32 {
	return *serverArmorFilterMask_6D3964()
}

func updateArmorAllowanceBits_453640(value, operand uint32, enabled bool) uint32 {
	if enabled {
		return value | operand
	}
	return value &^ operand
}

func refreshServerObjectFilter_453750() int32 {
	list := serverWindows.objectList
	if list == nil || serverWindows.objectFilter == nil {
		return 0
	}
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	bitIndex := int(gui.FirstVisibleListRow_4A4800(data))
	var result int32
	for id := uint(1520); id <= 1533; id, bitIndex = id+1, bitIndex+1 {
		box := serverWindows.objectFilter.ChildByID(id)
		for bitIndex < 32 && (uint32(1)<<uint(bitIndex))&0x33 != 0 {
			bitIndex++
		}
		if box == nil {
			continue
		}
		// GAME.EXE 00453799 reads the current equipment kind and row count for each control.
		count := int32(memmap.Uint32(0x5D4594, serverEquipmentFilterRowCountsOffset_6D3974+4*uintptr(legacyWords.serverEquipmentFilterArmorSelected_6D3968)))
		if bitIndex >= int(count) || bitIndex >= 32 {
			box.SetHidden(true)
			result = 0
			continue
		}
		box.SetHidden(false)
		state := box.DrawData()
		state.SetStateFlags(4, serverEquipmentFilterBitEnabled_453080(int8(bitIndex)) != 0)
		result = int32(state.StateFlags)
	}
	return result
}

func refreshServerSpellFilter_454120() int32 {
	list := serverWindows.spellNames
	if list == nil || serverWindows.spellFilter == nil {
		return 0
	}
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	firstRow := int(gui.FirstVisibleListRow_4A4800(data))
	mask := serverSpellAllowanceMask_453F90()
	var result int32
	for row := range 14 {
		box := serverWindows.spellFilter.ChildByID(1120 + uint(row))
		if box == nil {
			continue
		}
		index := firstRow + row
		items := data.AllocatedRows()
		hasTitle := index < len(items) && items[index].Text[0] != 0
		var spellID spell.ID
		if hasTitle {
			// GAME.EXE 00454175 supplies this row's title before the lookup.
			title := alloc.GoString16S(items[index].Text[:])
			spellID = GetServer().S().Spells.ByTitle(title)
		}
		box.SetHidden(!hasTitle)
		state := box.DrawData()
		state.SetStateFlags(4, spellID != 0 && mask.Allows(spellID))
		result = int32(state.StateFlags)
	}
	return result
}
