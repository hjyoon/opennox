package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	sparkTypeTableOffset_6F9818    = 0x6F9818 - 0x5D4594 // GAME.EXE 00494F0E stores Spark at the first slot.
	fireballTypeTableOffset_6F9840 = 0x6F9840 - 0x5D4594 // GAME.EXE 00494FA4 stores the five fireball tiers.
	allyHealthTableOffset_6F98A8   = 0x6F98A8 - 0x5D4594 // GAME.EXE 00495027 starts the lookup here.
	allyHealthRecordStride_495037  = 0x10
	clientAllyHealthCount          = (0x6F9AA8 - 0x6F98A8) / allyHealthRecordStride_495037
	allyHealthSlotFree             = 0 // GAME.EXE 00494FFA finds a vacant row.
	allyHealthSlotRegistered       = 1 // GAME.EXE 0049506A recognizes an existing registration.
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

func clientAllyHealthRecords_6F98A8() *[clientAllyHealthCount]clientAllyHealthRecord {
	return (*[clientAllyHealthCount]clientAllyHealthRecord)(memmap.PtrOff(0x5D4594, allyHealthTableOffset_6F98A8))
}

// lookupAllyHealth_495020 follows the first occupied match in GAME.EXE
// at PE32 file offset 0x095020.
func lookupAllyHealth_495020(netCode uint32) *clientAllyHealthRecord {
	records := clientAllyHealthRecords_6F98A8()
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
	records := clientAllyHealthRecords_6F98A8()
	for slotIndex := range records {
		if record := &records[slotIndex]; record.registrationState == allyHealthSlotFree {
			return record
		}
	}
	return nil
}

func resetAllyHealthTable_4951C0() unsafe.Pointer {
	records := clientAllyHealthRecords_6F98A8()
	for slotIndex := range records {
		record := &records[slotIndex]
		record.registrationState = allyHealthSlotFree
		record.currentHP, record.maximumHP = 0, 0
		record.poisonMarker, record.netCode = 0, 0
	}
	// GAME.EXE 004951E1 returns the final current-HP cursor at 006F9AAE.
	return memmap.PtrOff(0x5D4594, allyHealthTableOffset_6F98A8+unsafe.Sizeof(*records)+unsafe.Offsetof(records[0].currentHP))
}

// ResetAllyHealthTracking_4951C0 clears the monitored ally health table.
func ResetAllyHealthTracking_4951C0() { resetAllyHealthTable_4951C0() }

func IsAllyHealthTracked_4951F0(netCode int) bool {
	return lookupAllyHealth_495020(uint32(netCode)) != nil
}

// LoadClientSparkTypes_494F00 populates the startup spark and fireball IDs.
func LoadClientSparkTypes_494F00() int {
	return loadClientSparkAndFireballTypes_494F00(GetClient().Cli().Things.IndByID)
}

type PointSparkColor uint8

const (
	PointSparkBlue PointSparkColor = iota
	PointSparkYellow
	PointSparkCyan
	PointSparkViolet
)

// ClientPointSparkType_6F981C reads the type published by 00494F00.
// GAME.EXE 0049265D through 004926FA select these slots for point sparks.
func ClientPointSparkType_6F981C(color PointSparkColor) int {
	switch color {
	case PointSparkBlue:
		return int(int32(legacyWords.blueSparkType_6F981C))
	case PointSparkYellow:
		return int(memmap.Int32(0x5D4594, sparkTypeTableOffset_6F9818+8))
	case PointSparkCyan:
		return int(memmap.Int32(0x5D4594, sparkTypeTableOffset_6F9818+12))
	case PointSparkViolet:
		return ClientVioletSparkType_6F9830()
	default:
		return 0
	}
}

// ClientVioletSparkType_6F9830 returns the type resolved at client startup.
func ClientVioletSparkType_6F9830() int {
	return int(int32(legacyWords.violetSparkType_6F9830))
}

func loadClientSparkAndFireballTypes_494F00(lookupTypeID func(string) int) int {
	sparkNames := [...]string{"Spark", "BlueSpark", "YellowSpark", "CyanSpark", "GreenSpark", "Puff"}
	for index, name := range sparkNames {
		id := uint32(lookupTypeID(name))
		if index == 1 {
			legacyWords.blueSparkType_6F981C = legacyUint32(id)
		} else {
			*memmap.PtrUint32(0x5D4594, sparkTypeTableOffset_6F9818+4*uintptr(index)) = id
		}
		if id == 0 {
			return 0
		}
	}
	// GAME.EXE 00494F95 reads the five name pointers at 005AE5C0.
	fireballNames := [...]string{"PitifulFireball", "WeakFireball", "Fireball", "StrongFireball", "TitanFireball"}
	for index, name := range fireballNames {
		id := uint32(lookupTypeID(name))
		*memmap.PtrUint32(0x5D4594, fireballTypeTableOffset_6F9840+4*uintptr(index)) = id
		if id == 0 {
			return 0
		}
	}
	violet := lookupTypeID("VioletSpark")
	legacyWords.violetSparkType_6F9830 = legacyUint32(violet)
	return bool2int(violet != 0)
}

// registerAllyHealth_495060 reuses registrations marked 1 as in GAME.EXE at
// PE32 file offset 0x095060. Any nonzero state occupies a slot.
func registerAllyHealth_495060(netCode uint32, currentHP, maximumHP uint16) int32 {
	for _, record := range clientAllyHealthRecords_6F98A8() {
		if record.registrationState == allyHealthSlotRegistered && record.netCode == netCode {
			return 1
		}
	}
	record := findFreeAllyHealthSlot_494FF0()
	if record == nil {
		return 0
	}
	record.currentHP, record.maximumHP = currentHP, maximumHP
	record.registrationState = allyHealthSlotRegistered
	record.poisonMarker, record.netCode = 0, netCode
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

// readAllyHealthFields_495180 writes each output before reading the next field.
// GAME.EXE 00495199, 004951A4 and 004951AE use this order for aliased pointers.
func readAllyHealthFields_495180(netCode uint32, currentHP, maximumHP *uint16, poisonMarker *byte) bool {
	record := lookupAllyHealth_495020(netCode)
	if record == nil {
		return false
	}
	*currentHP = record.currentHP
	*maximumHP = record.maximumHP
	*poisonMarker = record.poisonMarker
	return true
}

func ReadAllyHealth_495180(netCode int) (currentHP, maximumHP int, poisoned, tracked bool) {
	var current, maximum uint16
	var poisonMarker byte
	tracked = readAllyHealthFields_495180(uint32(netCode), &current, &maximum, &poisonMarker)
	return int(current), int(maximum), poisonMarker != 0, tracked
}
