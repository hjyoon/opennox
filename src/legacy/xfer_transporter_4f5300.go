package legacy

const transporterXferCurrentVersion4F5300 = uint16(60)

// transporterXferDeps4F5300 exposes every observable object/update-data
// access, transfer, global-mode read, and external call in GAME.EXE 004F5300.
// Object and update-data identities remain generic so this contract cannot
// inherit PE32 pointer width.
type transporterXferDeps4F5300[O comparable, D any] struct {
	mapObjectTransferDeps[O]
	loadUpdateData      func(O) D
	rwTargetExtent      func(D)
	hasTarget           func(D) bool
	loadTargetExtent    func(D) uint32
	rwLocalTargetExtent func(uint32)
}

// transporterXfer4F5300 reads the saved destination or writes the extent of
// the current target.
func transporterXfer4F5300[O comparable, D any](
	object O,
	deps transporterXferDeps4F5300[O, D],
) int32 {
	data := deps.loadUpdateData(object)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord, ok := deps.transferObject(object, transporterXferCurrentVersion4F5300)
	if !ok {
		return 0
	}

	if deps.readMode() != 0 {
		deps.rwTargetExtent(data)
	} else {
		var targetExtent uint32
		if deps.hasTarget(data) {
			targetExtent = deps.loadTargetExtent(data)
		}
		deps.rwLocalTargetExtent(targetExtent)
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
