package legacy

import (
	objectlib "github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const (
	objectMapCurrentVersion4F4530  = uint16(64)
	objectMapModernVersion4F4530   = int32(61)
	objectMapScriptVersion4F4530   = int32(63)
	objectMapFrameVersion4F4530    = int32(64)
	objectMapVersionedMap4F4530    = int32(40)
	objectMapDecayFlag4F4530       = uint32(objectlib.FlagTransient) // 004F4965.
	objectMapEditorMask_4F4530     = uint32(noxflags.GameMapEditor)
	objectMapGenerationMask_4F4530 = uint32(noxflags.GameMapGeneration)
	objectMapFlagsMask4F4530       = uint32(0x11408162)
	objectMapFlagsKeepMask4F4530   = uint32(0xeebf7e9d)
	objectMapEnabledFlag4F4530     = uint32(objectlib.FlagEnabled)
	objectMapPreserveFlag4F4530    = uint32(objectlib.FlagNoCollide)
	objectMapOwnedSkipFlag4F4530   = uint32(objectlib.FlagDestroyed)
	objectMapStatusMask4F4530      = uint32(0x0000005e)
)

type mapObjectIDTransferDeps[O comparable, P comparable] struct {
	readMode        func() int32
	loadIDPointer   func(O) P
	stringLength    func(P) uintptr
	transferByte    func(uint8) uint8
	allocateID      func(uint16) P
	storeIDPointer  func(O, P)
	transferIDBytes func(P, uint8)
	terminateID     func(P, uint8)
}

// GAME.EXE shares this ID format between the legacy block at 004F4281 and the
// modern block at 004F4713. Both reload the destination after the data transfer.
func transferMapObjectID_4F4713[O comparable, P comparable](object O, deps mapObjectIDTransferDeps[O, P]) bool {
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
			return false
		}
	}
	objectID = deps.loadIDPointer(object)
	deps.transferIDBytes(objectID, idLength)
	objectID = deps.loadIDPointer(object)
	if objectID != zeroPointer {
		deps.terminateID(objectID, idLength)
	}
	return true
}

// mapObjectRecordDeps_4F4530 represents GAME.EXE's object-map accesses at
// native pointer widths. readMode models the global at 00974E38.
type mapObjectRecordDeps_4F4530[O comparable, P comparable] struct {
	mapObjectIDTransferDeps[O, P]
	loadStateFrame       func(O) uint32
	transferUint16       func(uint16) uint16
	transferLegacyRecord func(O, int32, int32) int32

	storeStateFrame  func(O, uint32)
	transferExtent   func(O)
	transferScriptID func(O)
	loadScriptID     func(O) int32
	hasGameFlags     func(uint32) int32
	nextScriptID     func() int32
	storeScriptID    func(O, int32)

	transferPositionX func(O)
	transferPositionY func(O)
	loadPositionX     func(O) float32
	loadPositionY     func(O) float32
	storeNewPositionX func(O, float32)
	storeNewPositionY func(O, float32)

	needsExtendedRecord func(O) int8
	loadFlags           func(O) uint32
	transferUint32      func(uint32) uint32
	storeFlags          func(O, uint32)
	setOn               func(O)
	setOff              func(O)

	transferTeamID    func(O)
	loadInventoryHead func(O) O
	loadInventoryNext func(O) O

	loadFirstOwnedObject        func(O) O
	loadTypeIndex               func(O) uint16
	ownedTypeHasIcon            func(uint16) int32
	loadNextOwnedObject         func(O) O
	transferInt32               func(int32) int32
	readOwnedObjectScriptID     func() int32
	queueOwnershipByScriptID    func(int32, int32)
	transferOwnedObjectScriptID func(O)

	loadXStatusFlags func(O) uint32
	unsetStatus      func(O, uint32)
	setStatus        func(O, uint32)

	loadPickupScriptName      func(O) P
	transferPickupScript      func(O, P) int32
	gameFrame                 func() uint32
	stageRemainingDecayFrames func(O, uint32)
}

// GAME.EXE 004F4803..004F4819 checks the destroy flag and type icon.
func shouldTransferOwnedMapObject_4F4803[O comparable, P comparable](
	ownedObject O,
	deps mapObjectRecordDeps_4F4530[O, P],
) bool {
	if deps.loadFlags(ownedObject)&objectMapOwnedSkipFlag4F4530 != 0 {
		return false
	}
	return deps.ownedTypeHasIcon(deps.loadTypeIndex(ownedObject)) != 0
}

// transferMapObjectRecord_4F4530 reads or writes the shared base record of an
// object. GAME.EXE PE32 file offset 0xF4530. The mode checks preserve the
// original exact-one and any-nonzero comparisons.
func transferMapObjectRecord_4F4530[O comparable, P comparable](
	object O,
	objectRecordVersion int32,
	deps mapObjectRecordDeps_4F4530[O, P],
) int32 {
	savedStateFrame := deps.loadStateFrame(object)

	var baseRecordVersion int32
	if objectRecordVersion >= objectMapVersionedMap4F4530 || deps.readMode() == 0 {
		version := int16(deps.transferUint16(objectMapCurrentVersion4F4530))
		if version > int16(objectMapCurrentVersion4F4530) {
			return 0
		}
		baseRecordVersion = int32(version)
	}
	if objectRecordVersion < objectMapVersionedMap4F4530 || baseRecordVersion < objectMapModernVersion4F4530 {
		return deps.transferLegacyRecord(object, baseRecordVersion, objectRecordVersion)
	}

	if deps.readMode() == 1 {
		deps.storeStateFrame(object, 0)
	}
	deps.transferExtent(object)
	deps.transferScriptID(object)
	if deps.loadScriptID(object) == 0 &&
		deps.readMode() == 1 &&
		deps.hasGameFlags(objectMapEditorMask_4F4530) == 0 &&
		deps.hasGameFlags(objectMapGenerationMask_4F4530) == 0 {
		deps.storeScriptID(object, deps.nextScriptID())
	}

	if deps.readMode() == 0 {
		deps.transferPositionX(object)
		deps.transferPositionY(object)
	} else {
		deps.transferPositionX(object)
		deps.transferPositionY(object)
		positionX := deps.loadPositionX(object)
		positionY := deps.loadPositionY(object)
		deps.storeNewPositionX(object, positionX)
		deps.storeNewPositionY(object, positionY)
	}

	hasExtendedRecord := deps.transferByte(uint8(deps.needsExtendedRecord(object)))
	if hasExtendedRecord == 0 {
		return 1
	}

	originalFlags := deps.loadFlags(object)
	serializedFlags := deps.transferUint32(originalFlags & objectMapFlagsMask4F4530)
	flags := deps.loadFlags(object) & objectMapFlagsKeepMask4F4530
	deps.storeFlags(object, flags)
	if originalFlags&objectMapPreserveFlag4F4530 != 0 {
		flags |= objectMapPreserveFlag4F4530
		deps.storeFlags(object, flags)
	}
	flags = deps.loadFlags(object)
	deps.storeFlags(object, flags|serializedFlags)
	if deps.readMode() == 1 {
		if serializedFlags&objectMapEnabledFlag4F4530 != 0 {
			deps.setOn(object)
		} else {
			deps.setOff(object)
		}
	}

	if !transferMapObjectID_4F4713(object, deps.mapObjectIDTransferDeps) {
		return 0
	}

	deps.transferTeamID(object)

	var zeroObject O
	var inventoryCount uint8
	for item := deps.loadInventoryHead(object); item != zeroObject; item = deps.loadInventoryNext(item) {
		inventoryCount++
	}
	inventoryCount = deps.transferByte(inventoryCount)
	if deps.readMode() == 1 {
		deps.storeStateFrame(object, uint32(inventoryCount))
	}

	var ownedCount uint32
	// 004F47EF loads Object +0x204. 004F481F follows each link at +0x200.
	for owned := deps.loadFirstOwnedObject(object); owned != zeroObject; owned = deps.loadNextOwnedObject(owned) {
		if shouldTransferOwnedMapObject_4F4803(owned, deps) {
			ownedCount++
		}
	}
	transferredOwnedCount := deps.transferUint16(uint16(ownedCount))
	if deps.readMode() != 0 {
		for index := uint32(0); index < uint32(transferredOwnedCount); index++ {
			ownedScriptID := deps.readOwnedObjectScriptID()
			if deps.hasGameFlags(objectMapEditorMask_4F4530) == 0 &&
				deps.hasGameFlags(objectMapGenerationMask_4F4530) == 0 {
				deps.queueOwnershipByScriptID(deps.loadScriptID(object), ownedScriptID)
			}
		}
	} else {
		for owned := deps.loadFirstOwnedObject(object); owned != zeroObject; owned = deps.loadNextOwnedObject(owned) {
			if shouldTransferOwnedMapObject_4F4803(owned, deps) {
				deps.transferOwnedObjectScriptID(owned)
			}
		}
	}

	status := deps.transferUint32(deps.loadXStatusFlags(object) & objectMapStatusMask4F4530)
	deps.unsetStatus(object, objectMapStatusMask4F4530)
	deps.setStatus(object, status)

	if baseRecordVersion >= objectMapScriptVersion4F4530 {
		pickupScriptContext := deps.loadPickupScriptName(object)
		if deps.transferPickupScript(object, pickupScriptContext) == 0 {
			return 0
		}
	}
	if baseRecordVersion >= objectMapFrameVersion4F4530 {
		serializedFrameDelta := deps.transferInt32(int32(savedStateFrame - deps.gameFrame()))
		if serializedFrameDelta > 0 &&
			deps.readMode() == 1 &&
			deps.loadFlags(object)&objectMapDecayFlag4F4530 != 0 {
			deps.stageRemainingDecayFrames(object, uint32(serializedFrameDelta))
		}
	}
	return 1
}
