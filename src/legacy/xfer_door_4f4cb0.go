package legacy

import "math"

const (
	doorXferCurrentVersion4F4CB0  = uint16(60)
	doorXferTargetVersion4F4CB0   = int16(41)
	doorXferGridInverseBits4F4CB0 = uint32(0x3d321643)
)

// doorXferDeps4F4CB0 exposes every observable object/update-data access,
// transfer, global-mode read, direction-table read, and external call in
// GAME.EXE 004F4CB0. Object and update-data identities remain generic so the
// contract cannot inherit PE32 pointer width.
type doorXferDeps4F4CB0[O comparable, U any] struct {
	mapObjectTransferDeps[O]
	loadUpdateData        func(O) U
	loadCurrentDirection  func(U) int32
	loadLockCode          func(U) uint8
	loadTargetDirection   func(U) int32
	rwDirection           func(int32) int32
	rwLockCode            func(int32) int32
	rwTargetDirection     func(int32) int32
	storeCurrentDirection func(U, int32)
	storeFractionalDir    func(U, int16)
	storeTargetDirection  func(U, int32)
	storeSyncedDirection  func(U, int32)
	loadDirectionX        func(int32) int32
	loadPositionX         func(O) float32
	loadDirectionY        func(int32) int32
	loadPositionY         func(O) float32
	truncQwordLow         func(float64) int32
	attachWall            func(O, int32, int32)
	storeTileX            func(U, int32)
	storeTileY            func(U, int32)
	storeLockCode         func(U, uint8)
}

func doorXferTileCoordinate4F4CB0(
	offset int32,
	position float32,
	truncQwordLow func(float64) int32,
) int32 {
	// GAME.EXE uses 53-bit precision toward zero for FADD and FMUL
	// before the signed qword conversion.
	sum := addFloat64TowardZero(float64(offset), float64(position))
	scaled := mulFloat64TowardZero(
		sum,
		float64(math.Float32frombits(doorXferGridInverseBits4F4CB0)),
	)
	return truncQwordLow(scaled)
}

func doorXferFractionalDirection4F4CB0(direction int32) int16 {
	shifted := int32(uint32(direction) << 8)
	return int16(shifted / 32)
}

// doorXfer4F4CB0 applies the serialized door direction and lock, and attaches
// the door to its wall on read.
func doorXfer4F4CB0[O comparable, U any](
	object O,
	deps doorXferDeps4F4CB0[O, U],
) int32 {
	savedStateFrame := deps.loadStateFrame(object)
	update := deps.loadUpdateData(object)

	versionWord, ok := deps.transferObject(object, doorXferCurrentVersion4F4CB0)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	var direction int32
	var lockCode int32
	var targetDirection int32
	if deps.readMode() == 0 {
		direction = deps.loadCurrentDirection(update)
		lockCode = int32(deps.loadLockCode(update))
		targetDirection = deps.loadTargetDirection(update)
	}
	direction = deps.rwDirection(direction)
	lockCode = deps.rwLockCode(lockCode)
	if version < doorXferTargetVersion4F4CB0 {
		targetDirection = direction
	} else {
		targetDirection = deps.rwTargetDirection(targetDirection)
	}

	if deps.readMode() == 1 {
		deps.storeCurrentDirection(update, direction)
		deps.storeFractionalDir(update, doorXferFractionalDirection4F4CB0(direction))
		deps.storeTargetDirection(update, targetDirection)
		deps.storeSyncedDirection(update, direction)

		offsetX := deps.loadDirectionX(targetDirection) / 2
		positionX := deps.loadPositionX(object)
		tileX := doorXferTileCoordinate4F4CB0(offsetX, positionX, deps.truncQwordLow)
		offsetY := deps.loadDirectionY(targetDirection) / 2
		positionY := deps.loadPositionY(object)
		tileY := doorXferTileCoordinate4F4CB0(offsetY, positionY, deps.truncQwordLow)

		deps.attachWall(object, tileX, tileY)
		deps.storeTileX(update, tileX)
		deps.storeTileY(update, tileY)
		deps.storeLockCode(update, uint8(lockCode))
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
