package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	CoopLoadPendingOffset_751F54   = 1563072 // GAME.EXE 0x4DCC74 stores the load flag.
	LastCoopLoadFrameOffset_751F50 = 1563068 // GAME.EXE 0x4DCD00 checks the frame delta.
	CampaignSaveStageOffset_69F4A8 = 831252  // GAME.EXE 0x450750 reads the campaign stage byte.
)

var (
	Nox_savegame_rm                      func(name string, rmDir bool) error
	CountQuestCharacterFiles_4DC7D0      = countQuestCharacterFiles_4DC7D0
	CoopSaveRequested_4DB1B0             func() bool
	CoopSaveBusy_4DCC90                  func() int
	CoopSaveExit_4DB1C0                  func() unsafe.Pointer
	SetCoopExitMigrationPending_4DCBF0   func(pending int)
	ShutdownRequested_446180             func() int
	CanSaveOrUseCoopExit_4DCC10          func(unit *server.Object) int
	SaveAndDisconnectQuestPlayer_4DCFB0  func(playerUnit *server.Object)
	FinishQuestPlayerSaveTransfer_4DD0B0 func(playerUnit *server.Object)
	SetCoopSaveSlotName_4DB130           func(name string)
)

func SetCoopLoadPending_4DCC70(value int) {
	*memmap.PtrUint32(0x5D4594, CoopLoadPendingOffset_751F54) = uint32(value)
}

func CoopLoadPending_4DCC80() int {
	return int(int32(*memmap.PtrUint32(0x5D4594, CoopLoadPendingOffset_751F54)))
}

func setCampaignStageForSave_450760(stage byte) byte {
	*memmap.PtrUint8(0x5D4594, CampaignSaveStageOffset_69F4A8) = stage
	return stage
}
