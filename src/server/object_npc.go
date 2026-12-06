package server

import "unsafe"

// GAME.EXE 00980EF9 allocates 1024 PE32 NPC records of 0x524 bytes each.
const maxNPCs = 1024

type serverNPCs struct {
	records_6FD9A0 []NPC // GAME.EXE 00980F08 stores the bank pointer at 006FD9A0.
	freeNative     func()
	highAddresses  bool
}

func (s *serverNPCs) Init() {
	s.resetBank_49A2C0(false)
}

// InitHigh requests a separate foreign bank for native-pointer fixtures.
func (s *serverNPCs) InitHigh() {
	s.resetBank_49A2C0(true)
}

// resetBank_49A2C0 follows the Optimus replacement at 00980EEE.
// GAME.EXE entries 0049A2E0, 0049A2F0 and 0049A3A0 jump to the same reset.
func (s *serverNPCs) resetBank_49A2C0(high bool) {
	s.Free()
	s.highAddresses = high
	s.records_6FD9A0, s.freeNative = serverNativeMake(high, []NPC{}, maxNPCs)
}

// Free releases this server's NPC records.
func (s *serverNPCs) Free() {
	if s.freeNative != nil {
		s.freeNative()
		s.freeNative = nil
	}
	s.records_6FD9A0 = nil
}

// Allocate_49A300 initializes the first unused NPC record for a network code.
func (s *serverNPCs) Allocate_49A300(netCode int) *NPC {
	for index := range s.records_6FD9A0 {
		record := &s.records_6FD9A0[index]
		if record.InUse == 0 {
			s.ResetRecord_49A380(record, netCode)
			return record
		}
	}
	return nil
}

// ByNetCode_49A340 searches in bank order for a matching code with an active
// marker of one, as in the Optimus replacement at 00980E03.
func (s *serverNPCs) ByNetCode_49A340(netCode int) *NPC {
	wireCode := int32(netCode)
	for index := range s.records_6FD9A0 {
		record := &s.records_6FD9A0[index]
		if record.NetCode == wireCode && record.InUse == 1 {
			return record
		}
	}
	return nil
}

func (s *serverNPCs) ResetRecord_49A380(record *NPC, netCode int) {
	*record = NPC{}
	record.InUse = 1
	record.NetCode = int32(netCode)
}

func (s *serverNPCs) SetPoisonFlag_49A3B0(netCode, poisonFlag int) *NPC {
	record := s.ByNetCode_49A340(netCode)
	if record != nil {
		record.PoisonFlag = uint32(poisonFlag)
	}
	return record
}

var (
	_ ArmorAndWeaponHolder = (*NPC)(nil)
)

type NPC struct {
	InUse           byte            // PE32 +0x000. Set by 0049A394.
	_               [3]byte         // PE32 +0x001.
	NetCode         int32           // PE32 +0x004. Set by 0049A397.
	MaterialColors  [6]uint32       // PE32 +0x008. Six packed colors written by 00493480.
	WeaponSlots     EquipWeaponData // PE32 +0x020. First free slot selected at 0049A459.
	ArmorSlots      EquipArmorData  // PE32 +0x2A8. First free slot selected at 0049A3F8.
	WeaponEquipMask uint32          // PE32 +0x518. Updated by 0049A48A.
	ArmorEquipMask  uint32          // PE32 +0x51C. Updated by 0049A432.
	PoisonFlag      uint32          // PE32 +0x520. Written by 00493494 and 0049A3C5.
}

func (npc *NPC) C() unsafe.Pointer {
	return unsafe.Pointer(npc)
}

func (npc *NPC) ArmorData() (uint32, *EquipArmorData) {
	return npc.ArmorEquipMask, &npc.ArmorSlots
}

func (npc *NPC) WeaponData() (uint32, *EquipWeaponData) {
	return npc.WeaponEquipMask, &npc.WeaponSlots
}
