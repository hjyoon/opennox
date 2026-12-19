package legacy

const elevatorShaftXferCurrentVersion4F54A0 = uint16(60)

// elevatorShaftXferDeps4F54A0 exposes every observable object/update-data
// access, transfer, global-mode read, and external call in GAME.EXE 004F54A0.
// Object and update-data identities remain generic so this contract cannot
// inherit PE32 pointer width.
type elevatorShaftXferDeps4F54A0[O comparable, D any] struct {
	mapObjectTransferDeps[O]
	loadUpdateData   func(O) D
	rwElevatorExtent func(D)
}

// elevatorShaftXfer4F54A0 transfers the elevator extent from the update data
// cached at entry.
func elevatorShaftXfer4F54A0[O comparable, D any](
	object O,
	deps elevatorShaftXferDeps4F54A0[O, D],
) int32 {
	data := deps.loadUpdateData(object)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord, ok := deps.transferObject(object, elevatorShaftXferCurrentVersion4F54A0)
	if !ok {
		return 0
	}

	deps.rwElevatorExtent(data)
	return deps.finish(object, versionWord, savedStateFrame)
}
