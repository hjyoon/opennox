package legacy

import (
	objectlib "github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const (
	objectReadOldFlagsMask4F4170          = uint32(0x11408162)
	objectReadOldFlagsKeepMask4F4170      = uint32(0xeebf7e9d)
	objectReadOldEnabledFlag4F4170        = uint32(objectlib.FlagEnabled)
	objectReadOldPreserveFlag4F4170       = uint32(objectlib.FlagNoCollide)
	objectReadOldOwnedSkipFlag4F4170      = uint32(objectlib.FlagDestroyed)
	objectReadOldStatusMask4F4170         = uint32(0x0000005e)
	objectReadOldMapEditorMask_4F4170     = uint32(noxflags.GameMapEditor)
	objectReadOldMapGenerationMask_4F4170 = uint32(noxflags.GameMapGeneration)
)

// legacyMapObjectRecordDeps_4F4170 represents the original operations on
// objects and IDs at native pointer widths.
type legacyMapObjectRecordDeps_4F4170[O comparable, P comparable] struct {
	readMode func() int32

	storeStateFrame func(O, uint32)
	transferExtent  func(O)
	loadFlags       func(O) uint32
	transferUint32  func(uint32) uint32
	storeFlags      func(O, uint32)
	setOn           func(O)
	setOff          func(O)

	transferPositionX       func(O)
	transferPositionY       func(O)
	transferIntegerPosition func(int32, int32) (int32, int32)
	storePositionX          func(O, float32)
	storePositionY          func(O, float32)
	loadPositionX           func(O) float32
	loadPositionY           func(O) float32
	storeNewPositionX       func(O, float32)
	storeNewPositionY       func(O, float32)

	loadIDPointer   func(O) P
	stringLength    func(P) uintptr
	transferByte    func(uint8) uint8
	allocateID      func(uint16) P
	storeIDPointer  func(O, P)
	transferIDBytes func(P, uint8)
	terminateID     func(P, uint8)

	transferTeamID    func(O)
	loadInventoryHead func(O) O
	loadInventoryNext func(O) O

	transferScriptID func(O)
	loadScriptID     func(O) int32
	storeScriptID    func(O, int32)
	hasGameFlags     func(uint32) int32
	nextScriptID     func() int32

	loadFirstOwnedObject        func(O) O
	loadTypeIndex               func(O) uint16
	ownedTypeHasIcon            func(uint16) int32
	loadNextOwnedObject         func(O) O
	transferUint16              func(uint16) uint16
	transferInt32               func(int32) int32
	queueOwnershipByScriptID    func(int32, int32)
	transferOwnedObjectScriptID func(O)

	loadXStatusFlags func(O) uint32
	unsetStatus      func(O, uint32)
	setStatus        func(O, uint32)
}

// GAME.EXE 004F43EA..004F4401 checks the destroy flag and type icon.
func shouldTransferLegacyOwnedObject_4F43EA[O comparable, P comparable](
	ownedObject O,
	deps legacyMapObjectRecordDeps_4F4170[O, P],
) bool {
	if deps.loadFlags(ownedObject)&objectReadOldOwnedSkipFlag4F4170 != 0 {
		return false
	}
	return deps.ownedTypeHasIcon(deps.loadTypeIndex(ownedObject)) != 0
}

// transferLegacyMapObjectRecord_4F4170 handles the base record before version
// 61. GAME.EXE PE32 file offset 0xF4170. The mode checks preserve the original
// exact-one and any-nonzero comparisons.
func transferLegacyMapObjectRecord_4F4170[O comparable, P comparable](
	object O,
	baseRecordVersion, objectRecordVersion int32,
	deps legacyMapObjectRecordDeps_4F4170[O, P],
) int32 {
	if deps.readMode() == 1 {
		deps.storeStateFrame(object, 0)
	}
	deps.transferExtent(object)

	originalFlags := deps.loadFlags(object)
	serializedFlags := deps.transferUint32(originalFlags & objectReadOldFlagsMask4F4170)
	flags := deps.loadFlags(object) & objectReadOldFlagsKeepMask4F4170
	deps.storeFlags(object, flags)
	if originalFlags&objectReadOldPreserveFlag4F4170 != 0 {
		flags |= objectReadOldPreserveFlag4F4170
		deps.storeFlags(object, flags)
	}
	flags = deps.loadFlags(object)
	deps.storeFlags(object, serializedFlags|flags)
	if deps.readMode() == 1 {
		if serializedFlags&objectReadOldEnabledFlag4F4170 != 0 {
			deps.setOn(object)
		} else {
			deps.setOff(object)
		}
	}

	if deps.readMode() != 0 {
		if objectRecordVersion < 40 || baseRecordVersion < 4 {
			positionX, positionY := deps.transferIntegerPosition(0, 0)
			// GAME.EXE 004F426D and 004F4273 store the signed coordinates
			// with the game's x87 rounding mode toward zero.
			deps.storePositionX(object, storeFloat32TowardZero(float64(positionX)))
			deps.storePositionY(object, storeFloat32TowardZero(float64(positionY)))
		} else {
			deps.transferPositionX(object)
			deps.transferPositionY(object)
		}
		positionX := deps.loadPositionX(object)
		positionY := deps.loadPositionY(object)
		deps.storeNewPositionX(object, positionX)
		deps.storeNewPositionY(object, positionY)
	} else {
		deps.transferPositionX(object)
		deps.transferPositionY(object)
	}

	if objectRecordVersion >= 10 {
		var zeroPointer P
		objectID := deps.loadIDPointer(object)
		var idLength uint8
		if objectID != zeroPointer {
			idLength = uint8(deps.stringLength(objectID))
		}
		idLength = deps.transferByte(idLength)
		if deps.readMode() == 1 && idLength != 0 {
			objectID = deps.allocateID(uint16(idLength) + 1)
			deps.storeIDPointer(object, objectID)
			if objectID == zeroPointer {
				return 0
			}
		}
		objectID = deps.loadIDPointer(object)
		deps.transferIDBytes(objectID, idLength)
		objectID = deps.loadIDPointer(object)
		if objectID != zeroPointer {
			deps.terminateID(objectID, idLength)
		}
	}

	if objectRecordVersion >= 20 {
		deps.transferTeamID(object)
	}

	if objectRecordVersion >= 30 {
		var inventoryCount uint8
		var zeroObject O
		for item := deps.loadInventoryHead(object); item != zeroObject; item = deps.loadInventoryNext(item) {
			inventoryCount++
		}
		inventoryCount = deps.transferByte(inventoryCount)
		if deps.readMode() == 1 {
			deps.storeStateFrame(object, uint32(inventoryCount))
		}
	}

	if objectRecordVersion < 40 {
		return 1
	}

	deps.transferScriptID(object)
	if deps.loadScriptID(object) == 0 &&
		deps.readMode() == 1 &&
		deps.hasGameFlags(objectReadOldMapEditorMask_4F4170) == 0 &&
		deps.hasGameFlags(objectReadOldMapGenerationMask_4F4170) == 0 {
		deps.storeScriptID(object, deps.nextScriptID())
	}

	if baseRecordVersion >= 2 {
		var zeroObject O
		var ownedCount uint32
		for owned := deps.loadFirstOwnedObject(object); owned != zeroObject; owned = deps.loadNextOwnedObject(owned) {
			if shouldTransferLegacyOwnedObject_4F43EA(owned, deps) {
				ownedCount++
			}
		}

		var transferredOwnedCount uint16
		if baseRecordVersion < 5 {
			// 004F442B..004F4447 transfers a DWORD seeded with the low WORD.
			serializedCount := deps.transferUint32(uint32(uint16(ownedCount)))
			transferredOwnedCount = uint16(serializedCount)
		} else {
			transferredOwnedCount = deps.transferUint16(uint16(ownedCount))
		}

		if deps.readMode() != 0 {
			for index := uint32(0); index < uint32(transferredOwnedCount); index++ {
				ownedScriptID := deps.transferInt32(objectRecordVersion)
				if deps.hasGameFlags(objectReadOldMapEditorMask_4F4170) == 0 &&
					deps.hasGameFlags(objectReadOldMapGenerationMask_4F4170) == 0 {
					deps.queueOwnershipByScriptID(deps.loadScriptID(object), ownedScriptID)
				}
			}
		} else {
			for owned := deps.loadFirstOwnedObject(object); owned != zeroObject; owned = deps.loadNextOwnedObject(owned) {
				if shouldTransferLegacyOwnedObject_4F43EA(owned, deps) {
					deps.transferOwnedObjectScriptID(owned)
				}
			}
		}
	}

	if baseRecordVersion >= 3 {
		status := deps.transferUint32(deps.loadXStatusFlags(object) & objectReadOldStatusMask4F4170)
		deps.unsetStatus(object, objectReadOldStatusMask4F4170)
		deps.setStatus(object, status)
	}
	return 1
}
