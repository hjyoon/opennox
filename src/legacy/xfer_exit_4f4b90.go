package legacy

const exitXferCurrentVersion4F4B90 = uint16(60)

// exitXferDeps4F4B90 exposes every observable object/collide-data access,
// transfer, and read-only query in GAME.EXE 004F4B90. Object and data
// identities remain generic so the contract cannot inherit PE32 pointer width.
type exitXferDeps4F4B90[O comparable, D any] struct {
	mapObjectTransferDeps[O]
	loadCollideData     func(O) D
	mapNameSizeWithNUL  func(D) uint32
	rwMapNameSize       func(uint32) uint32
	rwMapName           func(D, uint32)
	rwLegacyMapNameByte func(D, uint32)
	loadMapNameByte     func(D, uint32) byte
	rwDestinationX      func(D)
	rwDestinationY      func(D)
}

// exitXfer4F4B90 uses the cached name length for legacy writes and reads old
// map names up to their terminator.
func exitXfer4F4B90[O comparable, D any](
	object O,
	deps exitXferDeps4F4B90[O, D],
) int32 {
	data := deps.loadCollideData(object)
	mapNameSize := deps.mapNameSizeWithNUL(data)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord, ok := deps.transferObject(object, exitXferCurrentVersion4F4B90)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	if version < 2 {
		if deps.readMode() == 1 {
			for offset := uint32(0); ; offset++ {
				deps.rwLegacyMapNameByte(data, offset)
				if deps.loadMapNameByte(data, offset) == 0 {
					break
				}
			}
		} else {
			deps.rwMapName(data, mapNameSize)
		}
	} else {
		mapNameSize = deps.rwMapNameSize(mapNameSize)
		deps.rwMapName(data, mapNameSize)
	}

	if version >= 31 {
		deps.rwDestinationX(data)
		deps.rwDestinationY(data)
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
