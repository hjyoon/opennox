package legacy

const fieldGuideXferCurrentVersion4F6390 = uint16(60)

// fieldGuideXferDeps4F6390 exposes every observable object, use-data,
// stream, mode, and inventory access in GAME.EXE 004F6390. Object and
// use-data identities remain generic so the contract cannot inherit PE32
// pointer truncation.
type fieldGuideXferDeps4F6390[O, D any] struct {
	mapObjectTransferDeps[O]
	loadUseData             func(O) D
	creatureLength          func(D) uint32
	rwByte                  func(uint8) uint8
	rwCreature              func(D, uint8)
	storeCreatureTerminator func(D, uint8)
}

// fieldGuideXfer4F6390 caches the creature buffer before the object's frame.
// It reads a one-byte count before touching the buffer and terminates even an
// empty name.
func fieldGuideXfer4F6390[O, D any](
	object O,
	deps fieldGuideXferDeps4F6390[O, D],
) int32 {
	data := deps.loadUseData(object)
	savedStateFrame := deps.loadStateFrame(object)

	version, ok := deps.transferObject(object, fieldGuideXferCurrentVersion4F6390)
	if !ok {
		return 0
	}

	if deps.readMode() == 0 {
		size := deps.rwByte(uint8(deps.creatureLength(data)))
		deps.rwCreature(data, size)
	} else {
		size := deps.rwByte(0)
		if size >= 64 {
			return 0
		}
		deps.rwCreature(data, size)
		deps.storeCreatureTerminator(data, size)
	}

	return deps.finish(object, version, savedStateFrame)
}
