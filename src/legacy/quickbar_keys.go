package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 0046063E records the input tick used by the targeting icons at 0045F91B.
const spellTargetInversionTickOffset_6D4928 = 1049492

// GAME.EXE tests the queued spell at VA 0x6D4300 and PE32 file offset 0x05D9C0.
const PendingQuickbarSpellOffset_6D4300 = 0x6D4300 - 0x5D4594

func storeLastQuickbarButton(index int32) {
	*memmap.PtrUint32(0x587000, 133484) = uint32(index)
	*memmap.PtrUint32(0x5D4594, 1049540) = gameFrame()
}

var game2BookCursor = func() int32 { return memmap.Int32(0x5D4594, InGameHUDHiddenOffset_6E0174) }

var game2BookSend = func(packet []byte) int32 {
	return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(ntype.PlayerInd(31), netlist.Kind(0), packet)))
}

func sendQuickbarAbility(id int32) int32 {
	if blocked := game2BookCursor(); blocked != 0 {
		return blocked
	}
	if id == 0 {
		return 0
	}
	return game2BookSend([]byte{122, byte(id)})
}

func sendQuickbarSpells(ids unsafe.Pointer, count int32, flag byte) int32 {
	if blocked := game2BookCursor(); blocked != 0 {
		return blocked
	}
	if *(*uint32)(ids) == 0 {
		return 0
	}
	packet := make([]byte, 22)
	packet[0] = 121
	for i := range min(5, int(count)) {
		id := *(*uint32)(unsafe.Add(ids, 4*i))
		binary.LittleEndian.PutUint32(packet[1+4*i:], id)
	}
	packet[21] = flag
	return game2BookSend(packet)
}

func Nox_xxx_guiSpellTargetClickCheckSend_45DBB0() {
	pendingSpell := memmap.PtrUint32(0x5D4594, PendingQuickbarSpellOffset_6D4300)
	if *pendingSpell != 0 {
		sendQuickbarSpells(unsafe.Pointer(pendingSpell), 1, memmap.Uint8(0x5D4594, 1047924))
		*pendingSpell = 0
	}
}

func stepQuickbarRow(delta int32) int32 {
	if state := memmap.Int32(0x5D4594, QuickbarExpandedOffset_6D4918); state != 0 {
		return state
	}
	if state := int32(quickbarControlStorage.expanded); state != 0 {
		return state
	}
	if paused := int32(PauseFXActive_57AF20()); paused != 0 {
		return paused
	}
	storeLastQuickbarButton(-1)
	row := int32(quickbarRow()) + delta
	if delta > 0 && row > 4 {
		row = 0
	} else if row < 0 {
		row = 4
	}
	return setQuickbarRow(row)
}

func Nox_client_spellSetNext_4604F0() { stepQuickbarRow(1) }

func Nox_client_spellSetPrev_460540() { stepQuickbarRow(-1) }

func Nox_client_spellSetSelect_460590() {
	if memmap.Uint32(0x5D4594, QuickbarExpandedOffset_6D4918) != 0 || quickbarControlStorage.expanded != 0 {
		return
	}
	data := mainQuickbarData_5A7968()
	if data == nil {
		return
	}
	var row uint32
	if LegacyInputSlotElapsed_4160F0(7, gameFPS()>>1) {
		*memmap.PtrUint32(0x5D4594, 1049712) = 0
	} else {
		p := memmap.PtrUint32(0x5D4594, 1049712)
		*p++
		row = *p
		if int32(*p) >= 5 {
			row = 4
		}
	}
	*quickbarByteAt(data, quickbarSelectedRowFieldOffset) = byte(row)
	syncQuickbarSelectedRowPointer(data)
	MarkLegacyInputSlotFrame_4160D0(7)
	playQuickbarSound(798, 100)
	updateQuickbarIcons(data)
}

func MarkSpellTargetInversion_460630() {
	if memmap.Uint32(0x5D4594, QuickbarExpandedOffset_6D4918) == 0 {
		*memmap.PtrUint32(0x5D4594, spellTargetInversionTickOffset_6D4928) = uint32(GetClient().GetInputSeq())
	}
}

func Nox_client_buildTrap_45E040() {
	row := quickbarTrapSelectedRow()
	if row == nil {
		return
	}
	var spells [4]uint32
	count := 0
	for i := range 3 {
		if id := *quickbarWordAt(row, 8*uintptr(i)); id != 0 {
			spells[count] = id
			count++
		}
	}
	const trapSpell = 34
	if count == 0 {
		player := (*server.Player)(alloc.PointerFromNativeWord(worldOwnerStorage.localClientPlayerWord_853BB0))
		if player != nil && player.SpellLvl[trapSpell] != 0 {
			printLocalizedCenterMessage("TrapError", quickbarStringsFile)
			Nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
		}
		return
	}
	*memmap.PtrUint8(0x5D4594, 1049488) = 0
	spells[count] = trapSpell
	sendQuickbarSpells(unsafe.Pointer(&spells[0]), int32(count+1), memmap.Uint8(0x5D4594, 1047924))
	*memmap.PtrUint32(0x5D4594, PendingQuickbarSpellOffset_6D4300) = 0
	*memmap.PtrUint32(0x5D4594, 1049480) = 0
}

const quickbarStringsFile = "C:\\NoxPost\\src\\Client\\Gui\\guispell.c"
