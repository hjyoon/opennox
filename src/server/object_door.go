package server

import (
	"unsafe"
)

// DoorUpdateData is the fixed-width 52-byte record used by GAME.EXE 0053AC50.
type DoorUpdateData struct {
	Reserved00       uint8   // PE32 +0x00.
	LockCode         uint8   // PE32 +0x01. Read by 004E8910 and 00512D40, transferred by 004F4CB0.
	_                [2]byte // 0, 2
	TargetDirection  int32   // 1, 4
	SyncedDirection  int32   // 2, 8
	CurrentDirection int32   // 3, 12
	TileX            int32   // 4, 16
	TileY            int32   // 5, 20
	_                [4]byte // 6, 24
	Queued           uint32  // 7, 28
	AngularVelocity  float32 // 8, 32
	_                [4]byte // PE32 +0x24. Original next-door link read at 00548C55.
	FractionalDir    int16   // 10, 40
	_                [2]byte // 10, 42
	LastMoveFrame    uint32  // 11, 44
	QuestUnlockSync  uint8   // PE32 offset 48. Set at 004E83A0 and read for newly joined clients at 004DF258.
	_                [3]byte // 12, 49
}

var _ = [1]struct{}{}[52-unsafe.Sizeof(DoorUpdateData{})]
var _ = [1]struct{}{}[0-unsafe.Offsetof(DoorUpdateData{}.Reserved00)]
var _ = [1]struct{}{}[1-unsafe.Offsetof(DoorUpdateData{}.LockCode)]
var _ = [1]struct{}{}[4-unsafe.Offsetof(DoorUpdateData{}.TargetDirection)]
var _ = [1]struct{}{}[8-unsafe.Offsetof(DoorUpdateData{}.SyncedDirection)]
var _ = [1]struct{}{}[12-unsafe.Offsetof(DoorUpdateData{}.CurrentDirection)]
var _ = [1]struct{}{}[16-unsafe.Offsetof(DoorUpdateData{}.TileX)]
var _ = [1]struct{}{}[20-unsafe.Offsetof(DoorUpdateData{}.TileY)]
var _ = [1]struct{}{}[28-unsafe.Offsetof(DoorUpdateData{}.Queued)]
var _ = [1]struct{}{}[32-unsafe.Offsetof(DoorUpdateData{}.AngularVelocity)]
var _ = [1]struct{}{}[40-unsafe.Offsetof(DoorUpdateData{}.FractionalDir)]
var _ = [1]struct{}{}[44-unsafe.Offsetof(DoorUpdateData{}.LastMoveFrame)]
var _ = [1]struct{}{}[48-unsafe.Offsetof(DoorUpdateData{}.QuestUnlockSync)]

func (obj *Object) UpdateDataDoor() *DoorUpdateData {
	return (*DoorUpdateData)(obj.UpdateData)
}

type serverDoors struct {
	questSilverKeySharing_750440 uint32 // GAME.EXE 004D72B4 stores the full DWORD.

	keyHolder    *Object
	keyHolderSet bool
}

// QuestSilverKeySharing_4D72C0 reports whether party members can use each other's silver keys.
func (s *serverDoors) QuestSilverKeySharing_4D72C0() bool {
	return s.QuestSilverKeySharingWord_4D72C0() == 1
}

func (s *serverDoors) SetQuestSilverKeySharing_4D72B0(enabled bool) {
	word := uint32(0)
	if enabled {
		word = 1
	}
	s.SetQuestSilverKeySharingWord_4D72B0(word)
}

func (s *serverDoors) QuestSilverKeySharingWord_4D72C0() uint32 {
	return s.questSilverKeySharing_750440
}

func (s *serverDoors) SetQuestSilverKeySharingWord_4D72B0(word uint32) {
	s.questSilverKeySharing_750440 = word
}
