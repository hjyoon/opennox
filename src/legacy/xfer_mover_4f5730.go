package legacy

const moverXferCurrentVersion4F5730 = uint16(60)

// moverXferDeps4F5730 exposes every observable object/update-data access,
// transfer, mode read, waypoint lookup, and external call in GAME.EXE
// 004F5730. Object and update-data identities remain generic so this contract
// cannot inherit PE32 pointer width.
type moverXferDeps4F5730[O comparable, D any] struct {
	loadUpdateData func(O) D
	loadStateFrame func(O) uint32
	rwVersion      func(uint16) uint16
	mapReadWrite   func(O, int32) int32

	rwSpeedUnitsBits     func(D)
	rwStartWaypointIndex func(D)
	rwTargetExtent       func(D)
	rwMovementState      func(D)

	readOnly                   func() int32
	rwDestinationWaypointIndex func(D)
	rwPreviousWaypointIndex    func(D)
	waypointIndex              func(O, D, int) uint32
	rwWaypointIndex            func(uint32)

	rwSpeedBase func(O)
	rwSpeedCur  func(O)

	transferInventory func(uint16, O, int32) int32
	storeStateFrame   func(O, uint32)
}

// moverXfer4F5730 preserves the entry-time UpdateData and StateFrame caches,
// signed version thresholds, write-side waypoint dereferences, live
// inventory-count load, exact-one inventory gate, zero-extended inventory
// version, and original failure prefixes. There are deliberately no object or
// update-data guards.
func moverXfer4F5730[O comparable, D any](
	object O,
	deps moverXferDeps4F5730[O, D],
) int32 {
	data := deps.loadUpdateData(object)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord := deps.rwVersion(moverXferCurrentVersion4F5730)
	version := int16(versionWord)
	if version > int16(moverXferCurrentVersion4F5730) {
		return 0
	}
	if deps.mapReadWrite(object, int32(version)) == 0 {
		return 0
	}

	deps.rwSpeedUnitsBits(data)
	deps.rwStartWaypointIndex(data)
	deps.rwTargetExtent(data)
	if version >= 41 {
		deps.rwMovementState(data)
		if deps.readOnly() != 0 {
			deps.rwDestinationWaypointIndex(data)
			deps.rwPreviousWaypointIndex(data)
		} else {
			deps.rwWaypointIndex(deps.waypointIndex(object, data, 3))
			deps.rwWaypointIndex(deps.waypointIndex(object, data, 5))
		}
	}
	if version >= 42 {
		deps.rwSpeedBase(object)
		deps.rwSpeedCur(object)
	}

	inventoryCount := deps.loadStateFrame(object)
	if inventoryCount != 0 && deps.readOnly() == 1 {
		if deps.transferInventory(versionWord, object, int32(inventoryCount)) == 0 {
			return 0
		}
	}
	deps.storeStateFrame(object, savedStateFrame)
	return 1
}
