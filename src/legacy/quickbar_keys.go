package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	quickbarLastButtonOffset_5A796C       = 0x5A796C - 0x587000 // 0045DADA stores the selected button.
	quickbarLastPressFrameOffset_6D4958   = 0x6D4958 - 0x5D4594 // 0045DADF stores the press frame.
	quickbarRepeatedRowOffset_6D4A04      = 0x6D4A04 - 0x5D4594 // 004605C9 advances the selected row on a repeated key.
	PendingQuickbarSpellOffset_6D4300     = 0x6D4300 - 0x5D4594 // 0045DBB0 reads the queued spell.
	pendingQuickbarSpellByteOffset_6D4304 = 0x6D4304 - 0x5D4594 // 0045D9E7 clears the byte on queueing.
	pendingQuickbarCastFlagsOffset_6D4308 = 0x6D4308 - 0x5D4594 // 0045DBB9 loads the flags for the cast.
	quickbarTrapWordOffset_6D491C         = 0x6D491C - 0x5D4594 // 0045E0FE clears the word after sending the trap.
	quickbarTrapByteOffset_6D4924         = 0x6D4924 - 0x5D4594 // 0045E0B0 clears the byte before assembling the trap.
	spellTargetInversionTickOffset_6D4928 = 0x6D4928 - 0x5D4594 // 0046063E records the input tick for the targeting icons.

	quickbarTrapSpellSlots          = 3
	quickbarSpellRequestSlots       = 5
	quickbarSpellRequestFlagsOffset = 1 + 4*quickbarSpellRequestSlots
)

func storeLastQuickbarButton_45DAD0(index int32) {
	frame := gameFrame()
	*memmap.PtrUint32(0x587000, quickbarLastButtonOffset_5A796C) = uint32(index)
	*memmap.PtrUint32(0x5D4594, quickbarLastPressFrameOffset_6D4958) = frame
}

var game2BookCursor = func() int32 { return memmap.Int32(0x5D4594, InGameHUDHiddenOffset_6E0174) }

var game2BookSend = func(packet []byte) int32 {
	return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(ntype.PlayerInd(31), netlist.Kind(0), packet)))
}

func sendQuickbarAbility_45DAF0(id int32) int32 {
	if blocked := game2BookCursor(); blocked != 0 {
		return blocked
	}
	if id == 0 {
		return 0
	}
	return game2BookSend([]byte{byte(netmsg.MSG_TRY_ABILITY), byte(id)})
}

func sendQuickbarSpells_45DB20(ids []uint32, castFlags byte) int32 {
	if blocked := game2BookCursor(); blocked != 0 {
		return blocked
	}
	if len(ids) == 0 || ids[0] == 0 {
		return 0
	}
	return enqueueQuickbarSpellRequest(ids, castFlags)
}

// enqueueQuickbarSpellRequest encodes the fixed 22-byte packet sent at
// GAME.EXE 0045DB79 (PE32 0x05DB79).
func enqueueQuickbarSpellRequest(ids []uint32, castFlags byte) int32 {
	packet := make([]byte, quickbarSpellRequestFlagsOffset+1)
	packet[0] = byte(netmsg.MSG_TRY_SPELL)
	for slot, id := range ids[:min(len(ids), quickbarSpellRequestSlots)] {
		binary.LittleEndian.PutUint32(packet[1+4*slot:], id)
	}
	packet[quickbarSpellRequestFlagsOffset] = castFlags
	return game2BookSend(packet)
}

func Nox_xxx_guiSpellTargetClickCheckSend_45DBB0() {
	pending := memmap.PtrT[[1]uint32](0x5D4594, PendingQuickbarSpellOffset_6D4300)
	if pending[0] != 0 {
		sendQuickbarSpells_45DB20(pending[:], memmap.Uint8(0x5D4594, pendingQuickbarCastFlagsOffset_6D4308))
		pending[0] = 0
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
	storeLastQuickbarButton_45DAD0(-1)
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
	repeatedRow := memmap.PtrUint32(0x5D4594, quickbarRepeatedRowOffset_6D4A04)
	if LegacyInputSlotElapsed_4160F0(7, gameFPS()>>1) {
		*repeatedRow = 0
	} else {
		*repeatedRow += 1
		row = *repeatedRow
		if int32(row) >= 5 {
			row = 4
		}
	}
	*quickbarByteAt(data, quickbarSelectedRowFieldOffset) = byte(row)
	syncQuickbarSelectedRowPointer(data)
	MarkLegacyInputSlotFrame_4160D0(7)
	playQuickbarSound(int32(sound.SoundChangeSpellbar), 100)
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
	slots := row[:quickbarTrapSpellSlots]
	if slots[0].actionID == 0 && slots[1].actionID == 0 && slots[2].actionID == 0 {
		player := (*server.Player)(alloc.PointerFromNativeWord(worldOwnerStorage.localClientPlayerWord_853BB0))
		if player != nil && player.SpellLvl[spell.SPELL_GLYPH] != 0 {
			quickbarTrapError("TrapError")
		}
		return
	}
	*memmap.PtrUint8(0x5D4594, quickbarTrapByteOffset_6D4924) = 0
	var spells [quickbarTrapSpellSlots + 1]uint32
	ids := spells[:0]
	for _, slot := range slots {
		if slot.actionID != 0 {
			ids = append(ids, slot.actionID)
		}
	}
	ids = append(ids, uint32(spell.SPELL_GLYPH))
	sendQuickbarSpells_45DB20(ids, memmap.Uint8(0x5D4594, pendingQuickbarCastFlagsOffset_6D4308))
	*memmap.PtrUint32(0x5D4594, PendingQuickbarSpellOffset_6D4300) = 0
	*memmap.PtrUint32(0x5D4594, quickbarTrapWordOffset_6D491C) = 0
}

const quickbarStringsFile = "C:\\NoxPost\\src\\Client\\Gui\\guispell.c"
