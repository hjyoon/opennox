package legacy

import objectlib "github.com/opennox/libs/object"

const teamXferCurrentVersion4F6D20 = uint16(60)

// teamXferDeps4F6D20 exposes every observable object, modifier, flag-update,
// stream, mode, and inventory access in GAME.EXE 004F6D20. Pointer-bearing
// identities remain generic so this contract cannot inherit PE32 width.
type teamXferDeps4F6D20[O, I any, S comparable, M, U any] struct {
	mapObjectTransferDeps[O]

	loadModifierData   func(O) I
	loadModifierSlot   func(I, int) S
	modifierNameLength func(S) uint32
	rwByte             func(uint8) uint8
	rwModifierName     func(S, uint8)
	readModifierName   func(uint8) string
	modifierIDByName   func(string) int32
	modifierByID       func(int32) M
	applyModifiers     func(O, [4]M, uint32)

	loadObjClass         func(O) uint32
	loadUpdateData       func(O) U
	loadPositionX        func(O) float32
	storeUpdatePositionX func(U, float32)
	loadPositionY        func(O) float32
	storeUpdatePositionY func(U, float32)
}

// teamXfer4F6D20 transfers modifiers and resets a loaded team flag's home to
// its map position.
func teamXfer4F6D20[O, I any, S comparable, M, U any](
	object O,
	deps teamXferDeps4F6D20[O, I, S, M, U],
) int32 {
	savedStateFrame := deps.loadStateFrame(object)

	versionWord, ok := deps.transferObject(object, teamXferCurrentVersion4F6D20)
	if !ok {
		return 0
	}

	if deps.readMode() != 0 {
		modifiers := readMapModifierSlots(deps.rwByte, deps.readModifierName, deps.modifierIDByName, deps.modifierByID)
		deps.applyModifiers(object, modifiers, ^uint32(0))

		if deps.loadObjClass(object)&uint32(objectlib.ClassFlag) != 0 {
			update := deps.loadUpdateData(object)
			x := deps.loadPositionX(object)
			deps.storeUpdatePositionX(update, x)
			y := deps.loadPositionY(object)
			deps.storeUpdatePositionY(update, y)
		}
	} else {
		data := deps.loadModifierData(object)
		writeMapModifierSlots(data, deps.loadModifierSlot, deps.modifierNameLength, deps.rwByte, deps.rwModifierName)
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
