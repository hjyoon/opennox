package legacy

const (
	obeliskXferCurrentVersion4F6F60 = uint16(61)
	obeliskXferQuestFlag4F6F60      = uint32(2048)
)

// obeliskXferDeps4F6F60 exposes every observable object, update-data,
// stream, mode, drawable-list, and inventory access in GAME.EXE 004F6F60.
// Object and drawable identities stay generic so this contract cannot inherit
// the original PE32 pointer width.
type obeliskXferDeps4F6F60[O, U any, D comparable] struct {
	mapObjectTransferDeps[O]
	loadUpdateData   func(O) U
	rwMana           func(U)
	loadMana         func(U) int32
	syncManaLevel    func(O, float32)
	gameFlags        func(uint32) int32
	loadExtent       func(O) uint32
	staticDrawable   func(uint32) D
	firstMinimap     func() D
	nextMinimap      func(D) D
	rwMinimapPresent func(uint8) uint8
}

// obeliskXferManaLevel4F6F60 reproduces the original i386 arithmetic used by
// the read-side notification: the 80*mana product wraps to 32 bits, that
// wrapped value is divided as a signed int32 with truncation toward zero, and
// the quotient is stored as binary32 with the x87's rounding toward zero.
func obeliskXferManaLevel4F6F60(mana int32) float32 {
	wrapped := int32(uint32(mana) * uint32(80))
	return storeFloat32TowardZero(float64(wrapped / 50))
}

// obeliskXfer4F6F60 uses the update data cached before the frame. Version 61
// includes the mana quantity and the Quest minimap marker byte.
func obeliskXfer4F6F60[O, U any, D comparable](
	object O,
	deps obeliskXferDeps4F6F60[O, U, D],
) int32 {
	updateData := deps.loadUpdateData(object)
	savedStateFrame := deps.loadStateFrame(object)

	version, ok := deps.transferObject(object, obeliskXferCurrentVersion4F6F60)
	if !ok {
		return 0
	}

	if int16(version) >= int16(obeliskXferCurrentVersion4F6F60) {
		minimapPresent := uint8(0)
		deps.rwMana(updateData)
		if deps.readMode() == 1 {
			deps.syncManaLevel(object, obeliskXferManaLevel4F6F60(deps.loadMana(updateData)))
		}
		if deps.gameFlags(obeliskXferQuestFlag4F6F60) != 0 {
			var zero D
			drawable := deps.staticDrawable(deps.loadExtent(object))
			if drawable != zero {
				for current := deps.firstMinimap(); current != zero; current = deps.nextMinimap(current) {
					if current == drawable {
						minimapPresent = 1
						break
					}
				}
			}
		}
		_ = deps.rwMinimapPresent(minimapPresent)
	}

	return deps.finish(object, version, savedStateFrame)
}
