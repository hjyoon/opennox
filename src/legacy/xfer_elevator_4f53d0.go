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
	loadUpdateData    func(O) D
	loadStateFrame    func(O) uint32
	rwVersion         func(uint16) uint16
	mapReadWrite      func(O, int32) int32
	rwShaftExtent     func(D)
	rwPlatformHeight  func(D)
	rwMovementState   func(D)
	readOnly          func() int32
	transferInventory func(uint16, O, int32) int32
	storeStateFrame   func(O, uint32)
}

// elevatorXfer4F53D0 preserves the entry-time UpdateData and StateFrame caches,
// signed version checks and branches, live inventory-count load, exact-one
// inventory gate, zero-extended inventory version, and failure prefixes.
// There are deliberately no object or update-data guards.
func elevatorXfer4F53D0[O comparable, D any](
	object O,
	deps elevatorXferDeps4F53D0[O, D],
) int32 {
	data := deps.loadUpdateData(object)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord := deps.rwVersion(elevatorXferCurrentVersion4F53D0)
	version := int16(versionWord)
	if version > int16(elevatorXferCurrentVersion4F53D0) {
		return 0
	}
	if deps.mapReadWrite(object, int32(version)) == 0 {
		return 0
	}

	deps.rwShaftExtent(data)
	if version >= elevatorXferHeightVersion4F53D0 {
		deps.rwPlatformHeight(data)
	}
	if version >= elevatorXferMovementStateVersion4F53D0 {
		deps.rwMovementState(data)
	}

	inventoryCount := deps.loadStateFrame(object)
	if inventoryCount != 0 && deps.readOnly() == 1 {
		if deps.transferInventory(versionWord, object, int32(inventoryCount)) == 0 {
			return 0
		}
	}
	deps.storeStateFrame(object, savedStateFrame)
	return 1
}
