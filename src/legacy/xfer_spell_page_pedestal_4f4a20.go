package legacy

const spellPagePedestalXferCurrentVersion4F4A20 = uint16(60)

// spellPagePedestalXferDeps4F4A20 exposes every observable object access,
// transfer, and global read in GAME.EXE 004F4A20. Object and collide-data
// identities remain generic so the contract cannot inherit PE32 pointer width.
type spellPagePedestalXferDeps4F4A20[O, D any] struct {
	mapObjectTransferDeps[O]
	loadCollideData func(O) D
	rwSpellPayload  func(D)
}

// spellPagePedestalXfer4F4A20 loads the live collide data after transferring
// the object record, then transfers the four-byte spell ID.
func spellPagePedestalXfer4F4A20[O, D any](
	object O,
	deps spellPagePedestalXferDeps4F4A20[O, D],
) int32 {
	savedStateFrame := deps.loadStateFrame(object)

	version, ok := deps.transferObject(object, spellPagePedestalXferCurrentVersion4F4A20)
	if !ok {
		return 0
	}

	spellPayload := deps.loadCollideData(object)
	deps.rwSpellPayload(spellPayload)

	return deps.finish(object, version, savedStateFrame)
}
