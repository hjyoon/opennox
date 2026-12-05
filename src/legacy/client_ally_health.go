package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	allyHealthTableOffset_6F98A8  = 0x6F98A8 - 0x5D4594 // GAME.EXE 00495027 starts the lookup here.
	allyHealthRecordStride_495037 = 0x10
	clientAllyHealthCount         = (0x6F9AA8 - 0x6F98A8) / allyHealthRecordStride_495037
	allyHealthSlotFree            = 0 // GAME.EXE 00494FFA finds a vacant row.
	allyHealthSlotRegistered      = 1 // GAME.EXE 0049506A recognizes an existing registration.
)

type clientAllyHealthRecord struct {
	netCode           uint32 // PE32 +0x00. Matched as a full DWORD by 00495033.
	poisonMarker      byte   // PE32 +0x04. Updated by 00495105 and read by 004951AB.
	_                 byte   // PE32 +0x05.
	currentHP         uint16 // PE32 +0x06. Updated by 00495166 and read by 00495195.
	maximumHP         uint16 // PE32 +0x08. Updated by 0049513F and read by 004951A0.
	_                 uint16 // PE32 +0x0A.
	registrationState uint32 // PE32 +0x0C. Lookup accepts any nonzero value at 0049502F.
}

var (
	_ = [1]struct{}{}[unsafe.Sizeof(clientAllyHealthRecord{})-allyHealthRecordStride_495037]
	_ = [1]struct{}{}[unsafe.Offsetof(clientAllyHealthRecord{}.poisonMarker)-0x04]
	_ = [1]struct{}{}[unsafe.Offsetof(clientAllyHealthRecord{}.currentHP)-0x06]
	_ = [1]struct{}{}[unsafe.Offsetof(clientAllyHealthRecord{}.maximumHP)-0x08]
	_ = [1]struct{}{}[unsafe.Offsetof(clientAllyHealthRecord{}.registrationState)-0x0C]
)

func clientAllyHealthRecords() *[clientAllyHealthCount]clientAllyHealthRecord {
	return (*[clientAllyHealthCount]clientAllyHealthRecord)(memmap.PtrOff(0x5D4594, allyHealthTableOffset_6F98A8))
}

// lookupAllyHealth_495020 follows the first occupied match in GAME.EXE
// at PE32 file offset 0x095020.
func lookupAllyHealth_495020(netCode uint32) *clientAllyHealthRecord {
	records := clientAllyHealthRecords()
	for slotIndex := range records {
		if record := &records[slotIndex]; record.registrationState != allyHealthSlotFree && record.netCode == netCode {
			return record
		}
	}
	return nil
}

// findFreeAllyHealthSlot_494FF0 follows the original forward scan from
// GAME.EXE PE32 file offset 0x094FF0.
func findFreeAllyHealthSlot_494FF0() *clientAllyHealthRecord {
	records := clientAllyHealthRecords()
	for slotIndex := range records {
		if record := &records[slotIndex]; record.registrationState == allyHealthSlotFree {
			return record
		}
	}
	return nil
}

func resetAllyHealthTable_4951C0() unsafe.Pointer {
	records := clientAllyHealthRecords()
	for slotIndex := range records {
		record := &records[slotIndex]
		record.netCode, record.poisonMarker, record.currentHP, record.maximumHP, record.registrationState = 0, 0, 0, 0, allyHealthSlotFree
	}
	// GAME.EXE 004951E1 returns the final current-HP cursor at 006F9AAE.
	return memmap.PtrOff(0x5D4594, allyHealthTableOffset_6F98A8+unsafe.Sizeof(*records)+unsafe.Offsetof(records[0].currentHP))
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

// registerAllyHealth_495060 reuses registrations marked 1 as in GAME.EXE at
// PE32 file offset 0x095060. Any nonzero state occupies a slot.
func registerAllyHealth_495060(netCode uint32, currentHP, maximumHP uint16) int32 {
	for _, record := range clientAllyHealthRecords() {
		if record.registrationState == allyHealthSlotRegistered && record.netCode == netCode {
			return 1
		}
	}
	record := findFreeAllyHealthSlot_494FF0()
	if record == nil {
		return 0
	}
	record.netCode, record.poisonMarker, record.registrationState = netCode, 0, allyHealthSlotRegistered
	record.currentHP, record.maximumHP = currentHP, maximumHP
	return 1
}

func unregisterAllyHealth_4950C0(netCode uint32) int32 {
	record := lookupAllyHealth_495020(netCode)
	if record == nil {
		return 0
	}
	record.registrationState = allyHealthSlotFree
	return 1
}

func setAllyPoisonFlag_4950F0(netCode uint32, poisonMarker byte) int32 {
	record := lookupAllyHealth_495020(netCode)
	if record == nil {
		return 0
	}
	record.poisonMarker = poisonMarker
	return 1
}

func setAllyHealth_495120(netCode uint32, currentHP, maximumHP uint16) int32 {
	record := lookupAllyHealth_495020(netCode)
	if record == nil {
		return 0
	}
	record.currentHP, record.maximumHP = currentHP, maximumHP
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

func RegisterAllyHealth_495060(netCode, currentHP, maximumHP int) int {
	return int(registerAllyHealth_495060(uint32(netCode), uint16(currentHP), uint16(maximumHP)))
}

func UnregisterAllyHealth_4950C0(netCode int) int {
	return int(unregisterAllyHealth_4950C0(uint32(netCode)))
}

func ReadAllyHealth_495180(netCode int) (currentHP, maximumHP int, poisoned, tracked bool) {
	record := lookupAllyHealth_495020(uint32(netCode))
	if record == nil {
		return 0, 0, false, false
	}
	return int(record.currentHP), int(record.maximumHP), record.poisonMarker != 0, true
}
