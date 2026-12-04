package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	allyHealthTableOffset_6F98A8 = 1200916 // GAME.EXE 00495027 starts the lookup here.
	clientAllyHealthCount        = 32      // Sixteen-byte rows up to 006F9AA8.
)

type clientAllyHealth struct {
	netCode    uint32 // PE32 +0x00. Matched as a full DWORD by 00495033.
	poisonFlag byte   // PE32 +0x04. Written by MSG_REPORT_OBJECT_POISON at 00490C3E.
	_          byte   // PE32 +0x05.
	currentHP  uint16 // PE32 +0x06.
	maxHP      uint16 // PE32 +0x08.
	_          uint16 // PE32 +0x0A.
	inUse      uint32 // PE32 +0x0C. Registration writes 1 and removal clears it.
}

var _ = [1]struct{}{}[unsafe.Sizeof(clientAllyHealth{})-16]

func clientAllyHealthRecords() *[clientAllyHealthCount]clientAllyHealth {
	return (*[clientAllyHealthCount]clientAllyHealth)(memmap.PtrOff(0x5D4594, allyHealthTableOffset_6F98A8))
}

func lookupAllyHealth_495020(netCode uint32) *clientAllyHealth {
	tab := clientAllyHealthRecords()
	for i := range tab {
		if entry := &tab[i]; entry.inUse != 0 && entry.netCode == netCode {
			return entry
		}
	}
	return nil
}

func findFreeAllyHealthSlot_494FF0() *clientAllyHealth {
	tab := clientAllyHealthRecords()
	for i := range tab {
		if entry := &tab[i]; entry.inUse == 0 {
			return entry
		}
	}
	return nil
}

func resetAllyHealthTable_4951C0() unsafe.Pointer {
	tab := clientAllyHealthRecords()
	for i := range tab {
		record := &tab[i]
		record.netCode, record.poisonFlag, record.currentHP, record.maxHP, record.inUse = 0, 0, 0, 0, 0
	}
	// GAME.EXE 004951E1 returns the final current-HP cursor at 006F9AAE.
	return memmap.PtrOff(0x5D4594, allyHealthTableOffset_6F98A8+unsafe.Sizeof(*tab)+unsafe.Offsetof(tab[0].currentHP))
}

// ResetAllyHealthTracking_4951C0 clears the monitored ally health table.
func ResetAllyHealthTracking_4951C0() { resetAllyHealthTable_4951C0() }

func IsAllyHealthTracked_4951F0(netCode int) bool {
	return lookupAllyHealth_495020(uint32(netCode)) != nil
}

func LoadClientSparkTypes_494F00() int {
	names := [...]string{"Spark", "BlueSpark", "YellowSpark", "CyanSpark", "GreenSpark", "Puff"}
	things := GetClient().Cli().Things
	for index, name := range names {
		id := uint32(things.IndByID(name))
		if index == 1 {
			legacyWords.blueSparkType_6F981C = legacyUint32(id)
		} else {
			*memmap.PtrUint32(0x5D4594, 1200772+4*uintptr(index)) = id
		}
		if id == 0 {
			return 0
		}
	}
	for index, name := range names[:5] {
		id := uint32(things.IndByID(name))
		*memmap.PtrUint32(0x5D4594, 1200812+4*uintptr(index)) = id
		if id == 0 {
			return 0
		}
	}
	violet := things.IndByID("VioletSpark")
	legacyWords.violetSparkType_6F9830 = legacyUint32(violet)
	return bool2int(violet != 0)
}

func registerAllyHealth_495060(netCode uint32, currentHP, maxHP uint16) int32 {
	for _, record := range clientAllyHealthRecords() {
		if record.inUse == 1 && record.netCode == netCode {
			return 1
		}
	}
	record := findFreeAllyHealthSlot_494FF0()
	if record == nil {
		return 0
	}
	record.netCode, record.poisonFlag, record.inUse = netCode, 0, 1
	record.currentHP, record.maxHP = currentHP, maxHP
	return 1
}

func unregisterAllyHealth_4950C0(netCode uint32) int32 {
	record := lookupAllyHealth_495020(netCode)
	if record == nil {
		return 0
	}
	record.inUse = 0
	return 1
}

func setAllyPoisonFlag_4950F0(netCode uint32, poisonFlag byte) int32 {
	record := lookupAllyHealth_495020(netCode)
	if record == nil {
		return 0
	}
	record.poisonFlag = poisonFlag
	return 1
}

func setAllyHealth_495120(netCode uint32, currentHP, maxHP uint16) int32 {
	record := lookupAllyHealth_495020(netCode)
	if record == nil {
		return 0
	}
	record.currentHP, record.maxHP = currentHP, maxHP
	return 1
}

func setAllyCurrentHP_495150(netCode uint32, currentHP uint16) int32 {
	record := lookupAllyHealth_495020(netCode)
	if record == nil {
		return 0
	}
	record.currentHP = currentHP
	return 1
}

func RegisterAllyHealth_495060(netCode, currentHP, maxHP int) int {
	return int(registerAllyHealth_495060(uint32(netCode), uint16(currentHP), uint16(maxHP)))
}

func UnregisterAllyHealth_4950C0(netCode int) int {
	return int(unregisterAllyHealth_4950C0(uint32(netCode)))
}

func ReadAllyHealth_495180(netCode int) (currentHP, maxHP int, poisoned, tracked bool) {
	record := lookupAllyHealth_495020(uint32(netCode))
	if record == nil {
		return 0, 0, false, false
	}
	return int(record.currentHP), int(record.maxHP), record.poisonFlag != 0, true
}
