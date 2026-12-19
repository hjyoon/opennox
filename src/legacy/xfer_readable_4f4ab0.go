package legacy

const readableXferCurrentVersion4F4AB0 = uint16(60)

// readableXferDeps4F4AB0 exposes every observable object/use-data access,
// transfer, and global read in GAME.EXE 004F4AB0. Object and use-data
// identities remain generic so the contract cannot inherit PE32 pointer width.
type readableXferDeps4F4AB0[O comparable, D any] struct {
	mapObjectTransferDeps[O]
	loadUseData        func(O) D
	textSizeWithNUL    func(D) uint32
	rwTextSize         func(uint32) uint32
	rwText             func(D, uint32)
	clearTransientRead func(D)
}

// readableXfer4F4AB0 uses the cached length in legacy maps.
// Reading clears the transient state before checking inventory.
func readableXfer4F4AB0[O comparable, D any](
	object O,
	deps readableXferDeps4F4AB0[O, D],
) int32 {
	useData := deps.loadUseData(object)
	textSize := deps.textSizeWithNUL(useData)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord, ok := deps.transferObject(object, readableXferCurrentVersion4F4AB0)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	if version >= 2 {
		textSize = deps.rwTextSize(textSize)
	}
	deps.rwText(useData, textSize)

	if deps.readMode() == 1 {
		deps.clearTransientRead(useData)
		inventoryCount := deps.loadStateFrame(object)
		if inventoryCount != 0 {
			if deps.transferInventory(versionWord, object, int32(inventoryCount)) == 0 {
				return 0
			}
		}
	}
	deps.storeStateFrame(object, savedStateFrame)
	return 1
}
