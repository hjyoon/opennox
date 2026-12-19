package legacy

const ammoXferCurrentVersion4F6B20 = uint16(60)

// ammoXferDeps4F6B20 exposes every observable object, use-data, modifier,
// stream, mode, quest-flag, and inventory access in GAME.EXE 004F6B20.
// Pointer-bearing identities remain generic so this contract cannot inherit
// the original PE32 pointer width.
type ammoXferDeps4F6B20[O, I any, S comparable, M, U any] struct {
	mapObjectTransferDeps[O]
	loadUseData func(O) U

	loadModifierData   func(O) I
	loadModifierSlot   func(I, int) S
	modifierNameLength func(S) uint32
	rwByte             func(uint8) uint8
	rwModifierName     func(S, uint8)
	readModifierName   func(uint8) string
	modifierIDByName   func(string) int32
	modifierByID       func(int32) M
	applyModifiers     func(O, [4]M, uint32)

	loadUseByte  func(U, int) uint8
	storeUseByte func(U, int, uint8)
	questMode    func() bool
}

// ammoXfer4F6B20 transfers modifiers, then the remaining charges and capacity.
// Quest reads clear infinite ammo before storing either count.
func ammoXfer4F6B20[O, I any, S comparable, M, U any](
	object O,
	deps ammoXferDeps4F6B20[O, I, S, M, U],
) int32 {
	useData := deps.loadUseData(object)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord, ok := deps.transferObject(object, ammoXferCurrentVersion4F6B20)
	if !ok {
		return 0
	}

	if deps.readMode() != 0 {
		modifiers := readMapModifierSlots(deps.rwByte, deps.readModifierName, deps.modifierIDByName, deps.modifierByID)
		deps.applyModifiers(object, modifiers, ^uint32(0))

		remainingCharges := deps.rwByte(0)
		capacityOrReloadCount := deps.rwByte(0)
		if deps.questMode() {
			deps.storeUseByte(useData, 2, 0)
		}
		deps.storeUseByte(useData, 1, remainingCharges)
		deps.storeUseByte(useData, 0, capacityOrReloadCount)
	} else {
		data := deps.loadModifierData(object)
		writeMapModifierSlots(data, deps.loadModifierSlot, deps.modifierNameLength, deps.rwByte, deps.rwModifierName)

		deps.rwByte(deps.loadUseByte(useData, 1))
		deps.rwByte(deps.loadUseByte(useData, 0))
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
