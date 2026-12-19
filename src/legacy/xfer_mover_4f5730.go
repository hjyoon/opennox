package legacy

const moverXferCurrentVersion4F5730 = uint16(60)

// moverXferDeps4F5730 exposes every observable object/update-data access,
// transfer, mode read, waypoint lookup, and external call in GAME.EXE
// 004F5730. Object and update-data identities remain generic so this contract
// cannot inherit PE32 pointer width.
type moverXferDeps4F5730[O comparable, D any] struct {
	mapObjectTransferDeps[O]
	loadUpdateData func(O) D

	rwSpeedUnitsBits     func(D)
	rwStartWaypointIndex func(D)
	rwTargetExtent       func(D)
	rwMovementState      func(D)

	rwDestinationWaypointIndex func(D)
	rwPreviousWaypointIndex    func(D)
	waypointIndex              func(O, D, int) uint32
	rwWaypointIndex            func(uint32)

	rwSpeedBase func(O)
	rwSpeedCur  func(O)
}

// moverXfer4F5730 reads the saved waypoint indices and writes indices from the
// live links.
func moverXfer4F5730[O comparable, D any](
	object O,
	deps moverXferDeps4F5730[O, D],
) int32 {
	data := deps.loadUpdateData(object)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord, ok := deps.transferObject(object, moverXferCurrentVersion4F5730)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	deps.rwSpeedUnitsBits(data)
	deps.rwStartWaypointIndex(data)
	deps.rwTargetExtent(data)
	if version >= 41 {
		deps.rwMovementState(data)
		if deps.readMode() != 0 {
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

	return deps.finish(object, versionWord, savedStateFrame)
}
