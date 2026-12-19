package legacy

const (
	elevatorXferCurrentVersion4F53D0       = uint16(61)
	elevatorXferHeightVersion4F53D0        = int16(41)
	elevatorXferMovementStateVersion4F53D0 = int16(61)
)

// elevatorXferDeps4F53D0 exposes every observable object/update-data access,
// transfer, global-mode read, and external call in GAME.EXE 004F53D0.
// Object and update-data identities remain generic so this contract cannot
// inherit PE32 pointer width.
type elevatorXferDeps4F53D0[O comparable, D any] struct {
	mapObjectTransferDeps[O]
	loadUpdateData   func(O) D
	rwShaftExtent    func(D)
	rwPlatformHeight func(D)
	rwMovementState  func(D)
}

// elevatorXfer4F53D0 transfers the shaft extent followed by the versioned
// height and movement state.
func elevatorXfer4F53D0[O comparable, D any](
	object O,
	deps elevatorXferDeps4F53D0[O, D],
) int32 {
	data := deps.loadUpdateData(object)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord, ok := deps.transferObject(object, elevatorXferCurrentVersion4F53D0)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	deps.rwShaftExtent(data)
	if version >= elevatorXferHeightVersion4F53D0 {
		deps.rwPlatformHeight(data)
	}
	if version >= elevatorXferMovementStateVersion4F53D0 {
		deps.rwMovementState(data)
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
