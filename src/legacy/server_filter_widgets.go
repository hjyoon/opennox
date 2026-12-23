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
	serverObjectFilterID: refreshServerObjectFilter453750,
	serverSpellFilterID:  refreshServerSpellFilter454120,
}

func g2ServerItems(d *gui.ScrollListBoxData) []gui.ScrollListBoxItem {
	if d == nil || d.Items == nil {
		return nil
	}
	return unsafe.Slice(d.Items, int(d.Capacity))
}
func g2ServerFirstVisible(d *gui.ScrollListBoxData) int {
	if d == nil || d.Items == nil || d.ItemCount == 0 {
		return 0
	}
	items := g2ServerItems(d)
	scroll := int(d.ScrollOffset)
	for i := 0; i < int(d.ItemCount); i++ {
		if int(int32(items[i].ContentBottom)) > scroll {
			return i
		}
	}
	return 0
}
func serverEquipmentFilterBitEnabled_453080(bit int8) int32 {
	mask := uint32(1) << (uint8(bit) & 31)
	if legacyWords.serverEquipmentFilterArmorSelected_6D3968 != 0 {
		return int32(bool2int(serverArmorMaskHas_453690(mask)))
	}
	return int32(bool2int(serverWeaponMaskHas_453660(int32(mask))))
}

func serverArmorMaskHas_453690(mask uint32) bool {
	return mask&*serverArmorFilterMask_6D3964() != 0
}

func serverWeaponMaskHas_453660(v int32) bool {
	if v <= 0 {
		// Preserve the original adjacent-byte read for the legacy ABI.
		return byte(v)&memmap.Uint8(0x5D4594, serverWeaponFilterByteIndexBaseOffset_6D395F) != 0
	}
	return serverWeaponFilterMask_6D3960().Allows(uint32(v))
}

func serverWeaponFilterMask_6D3960() *server.WeaponAllowanceMask {
	return memmap.PtrT[server.WeaponAllowanceMask](0x5D4594, serverWeaponFilterMaskOffset_6D3960)
}

func serverArmorFilterMask_6D3964() *uint32 {
	return memmap.PtrUint32(0x5D4594, serverArmorFilterMaskOffset_6D3964)
}

func refreshServerObjectFilter453750() int32 {
	w, root := serverWindows.objectList, serverWindows.objectFilter
	if w == nil || root == nil {
		return 0
	}
	index := g2ServerFirstVisible((*gui.ScrollListBoxData)(w.WidgetData))
	count := int32(memmap.Uint32(0x5D4594, serverEquipmentFilterRowCountsOffset_6D3974+4*uintptr(legacyWords.serverEquipmentFilterArmorSelected_6D3968)))
	var result int32
	for id := 1520; id <= 1533; id++ {
		box := root.ChildByID(uint(id))
		for index >= 0 && index < 32 && (uint32(1)<<uint(index))&0x33 != 0 {
			index++
		}
		if box == nil {
			index++
			continue
		}
		if index < 0 || index >= int(count) || index >= 32 {
			box.SetHidden(true)
			result = 0
		} else {
			box.SetHidden(false)
			if serverEquipmentFilterBitEnabled_453080(int8(index)) != 0 {
				box.DrawData().StateFlags |= 4
			} else {
				box.DrawData().StateFlags &^= 4
			}
			result = int32(box.DrawData().StateFlags)
		}
		index++
	}
	return result
}

func refreshServerSpellFilter454120() int32 {
	w, root := serverWindows.spellNames, serverWindows.spellFilter
	if w == nil || root == nil {
		return 0
	}
	d := (*gui.ScrollListBoxData)(w.WidgetData)
	index := g2ServerFirstVisible(d)
	mask := serverSpellFilterMask_6D3984()
	var result int32
	for id := 1120; id <= 1133; id++ {
		box := root.ChildByID(uint(id))
		if box == nil {
			index++
			continue
		}
		var spellID spell.ID
		if d != nil && d.Items != nil && index >= 0 && index < int(d.ItemCount) && g2ServerItems(d)[index].Text[0] != 0 {
			spellID = GetServer().S().Spells.ByTitle(alloc.GoString16(&g2ServerItems(d)[index].Text[0]))
			box.SetHidden(false)
		} else {
			box.SetHidden(true)
		}
		if spellID != 0 && mask.Allows(spellID) {
			box.DrawData().StateFlags |= 4
		} else {
			box.DrawData().StateFlags &^= 4
		}
		result = int32(box.DrawData().StateFlags)
		index++
	}
	return result
}
