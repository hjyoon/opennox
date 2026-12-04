package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type serverWindowState struct {
	objectFilter *gui.Window
	objectList   *gui.Window
	spellFilter  *gui.Window
	spellNames   *gui.Window
	spellClasses *gui.Window
	players      *gui.Window
	removeTeam   *gui.Window
	renameTeam   *gui.Window
	options      *gui.Window
	ctfHUD       *gui.Window
	flagballHUD  *gui.Window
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
func game2AudioMask453080(bit int8) int32 {
	mask := uint32(1) << (uint8(bit) & 31)
	if legacyWords.dword_5d4594_1045460 != 0 {
		return int32(bool2int(serverArmorMaskHas453690(mask)))
	}
	return int32(bool2int(serverEquipmentMaskHas453660(int32(mask))))
}

func serverArmorMaskHas453690(mask uint32) bool {
	return mask&memmap.Uint32(0x5D4594, 1045456) != 0
}

func serverEquipmentMaskHas453660(v int32) bool {
	index := uintptr(0)
	word := v
	if word > 0 {
		for {
			next := word >> 8
			if next > 0 {
				word = next
			}
			index++
			if next <= 0 {
				break
			}
		}
	}
	return byte(word)&memmap.Uint8(0x5D4594, 1045451+index) != 0
}

func refreshServerObjectFilter453750() int32 {
	w, root := serverWindows.objectList, serverWindows.objectFilter
	if w == nil || root == nil {
		return 0
	}
	index := g2ServerFirstVisible((*gui.ScrollListBoxData)(w.WidgetData))
	count := int32(memmap.Uint32(0x5D4594, 1045472+4*uintptr(legacyWords.dword_5d4594_1045460)))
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
			if game2AudioMask453080(int8(index)) != 0 {
				box.DrawData().Field0 |= 4
			} else {
				box.DrawData().Field0 &^= 4
			}
			result = int32(box.DrawData().Field0)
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
	var result int32
	for id := 1120; id <= 1133; id++ {
		box := root.ChildByID(uint(id))
		if box == nil {
			index++
			continue
		}
		var spell int32
		if d != nil && d.Items != nil && index >= 0 && index < int(d.ItemCount) && g2ServerItems(d)[index].Text[0] != 0 {
			spell = int32(GetServer().S().Spells.ByTitle(alloc.GoString16(&g2ServerItems(d)[index].Text[0])))
			box.SetHidden(false)
		} else {
			box.SetHidden(true)
		}
		if spell != 0 && serverSpellFilterHas(memmap.PtrOff(0x5D4594, 1045488), spell) {
			box.DrawData().Field0 |= 4
		} else {
			box.DrawData().Field0 &^= 4
		}
		result = int32(box.DrawData().Field0)
		index++
	}
	return result
}

func serverSpellFilterHas(p unsafe.Pointer, index int32) bool {
	word := uint32(int32(index)/32) & 255
	mask := uint32(1) << uint(uint32(index)&31)
	return *(*uint32)(unsafe.Add(p, uintptr(word)*4))&mask != 0
}
