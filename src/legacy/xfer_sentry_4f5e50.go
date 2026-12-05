package legacy

import noxflags "github.com/opennox/opennox/v1/common/flags"

const (
	sentryXferCurrentVersion4F5E50 = uint16(61)
	sentryXferUpdateSize4F5E50     = 12
	sentryXferMapEditorMask_4F5E50 = uint32(noxflags.GameMapEditor)

	sentryCurrentAngleOffset = 0x00 // GAME.EXE 004F5EE4.
	sentryRestAngleOffset    = 0x04 // GAME.EXE 004F5EA0.
	sentryAngleStepOffset    = 0x08 // GAME.EXE 004F5EAB.
)

// sentryXferDeps4F5E50 exposes every observable object, update-data, stream,
// mode, game-flag, and inventory access in GAME.EXE 004F5E50. Object and
// update-data identities remain generic so the contract cannot inherit PE32
// pointer truncation.
type sentryXferDeps4F5E50[O, D any] struct {
	loadUpdateData func(object O) D
	loadStateFrame func(object O) uint32
	rwVersion      func(version uint16) uint16
	mapReadWrite   func(object O, version int32) int32

	rwUpdateData   func(data D, offset int)
	readMode       func() int32
	gameFlags      func(mask uint32) int32
	loadUpdateU32  func(data D, offset int) uint32
	storeUpdateU32 func(data D, offset int, value uint32)

	transferInventory func(version uint16, object O, count int32) int32
	storeStateFrame   func(object O, frame uint32)
}

// sentryXfer4F5E50 preserves the entry-time UpdateData and StateFrame caches,
// signed version gates, exact three-dword PE32 update record, two independent
// mode reads, exact-one game-flag gate, and the inventory-failure prefix.
// UpdateData deliberately has no nil guard: the original first faults at the
// offset-four stream transfer, after common object serialization succeeds.
func sentryXfer4F5E50[O, D any](
	object O,
	deps sentryXferDeps4F5E50[O, D],
) int32 {
	data := deps.loadUpdateData(object)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord := deps.rwVersion(sentryXferCurrentVersion4F5E50)
	version := int16(versionWord)
	if version > int16(sentryXferCurrentVersion4F5E50) {
		return 0
	}
	if deps.mapReadWrite(object, int32(version)) == 0 {
		return 0
	}

	deps.rwUpdateData(data, sentryRestAngleOffset)
	deps.rwUpdateData(data, sentryAngleStepOffset)
	mode := deps.readMode()
	if mode == 1 || deps.gameFlags(sentryXferMapEditorMask_4F5E50) == 1 {
		restAngle := deps.loadUpdateU32(data, sentryRestAngleOffset)
		deps.storeUpdateU32(data, sentryCurrentAngleOffset, restAngle)
	}
	if version >= int16(sentryXferCurrentVersion4F5E50) {
		deps.rwUpdateData(data, sentryCurrentAngleOffset)
	}

	inventoryCount := deps.loadStateFrame(object)
	if inventoryCount != 0 && deps.readMode() == 1 {
		if deps.transferInventory(versionWord, object, int32(inventoryCount)) == 0 {
			return 0
		}
	}
	deps.storeStateFrame(object, savedStateFrame)
	return 1
}
