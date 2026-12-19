package legacy

import noxflags "github.com/opennox/opennox/v1/common/flags"

const (
	sentryXferCurrentVersion4F5E50 = uint16(61)
	sentryXferUpdateSize4F5E50     = 12
	sentryXferMapEditorMask_4F5E50 = uint32(noxflags.GameMapEditor)
)

// sentryXferDeps4F5E50 exposes every observable object, update-data, stream,
// mode, game-flag, and inventory access in GAME.EXE 004F5E50. Object and
// update-data identities remain generic so the contract cannot inherit PE32
// pointer truncation.
type sentryXferDeps4F5E50[O, D any] struct {
	mapObjectTransferDeps[O]
	loadUpdateData func(object O) D

	rwRestAngle       func(D)
	rwAngleStep       func(D)
	rwCurrentAngle    func(D)
	gameFlags         func(uint32) int32
	loadRestAngle     func(D) uint32
	storeCurrentAngle func(D, uint32)
}

// sentryXfer4F5E50 loads the rest angle and rotation step before restoring the
// current angle.
func sentryXfer4F5E50[O, D any](
	object O,
	deps sentryXferDeps4F5E50[O, D],
) int32 {
	data := deps.loadUpdateData(object)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord, ok := deps.transferObject(object, sentryXferCurrentVersion4F5E50)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	deps.rwRestAngle(data)
	deps.rwAngleStep(data)
	mode := deps.readMode()
	if mode == 1 || deps.gameFlags(sentryXferMapEditorMask_4F5E50) == 1 {
		deps.storeCurrentAngle(data, deps.loadRestAngle(data))
	}
	if version >= int16(sentryXferCurrentVersion4F5E50) {
		deps.rwCurrentAngle(data)
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
