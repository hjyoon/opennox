package legacy

const toxicCloudXferCurrentVersion4F70A0 = uint16(61)

// toxicCloudXferDeps4F70A0 exposes every observable object, update-data,
// stream, mode, and inventory access in GAME.EXE 004F70A0. Object and
// update-data identities stay generic so this contract cannot inherit the
// original PE32 pointer width.
type toxicCloudXferDeps4F70A0[O, U any] struct {
	mapObjectTransferDeps[O]
	loadUpdateData func(O) U
	rwDuration     func(U)
}

// toxicCloudXfer4F70A0 accepts positive versions and transfers the remaining
// lifetime from the update data cached before the frame.
func toxicCloudXfer4F70A0[O, U any](
	object O,
	deps toxicCloudXferDeps4F70A0[O, U],
) int32 {
	updateData := deps.loadUpdateData(object)
	savedStateFrame := deps.loadStateFrame(object)

	version, ok := deps.transferObjectFromVersion(object, 1, toxicCloudXferCurrentVersion4F70A0)
	if !ok {
		return 0
	}

	deps.rwDuration(updateData)

	return deps.finish(object, version, savedStateFrame)
}
