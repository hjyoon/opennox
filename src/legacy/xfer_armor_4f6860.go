package legacy

const armorXferCurrentVersion4F6860 = uint16(62)

// armorXferDeps4F6860 exposes every observable load, store, stream transfer,
// mode read, and callback in GAME.EXE 004F6860. Pointer-bearing records remain
// generic so the contract cannot inherit the original PE32 pointer width.
type armorXferDeps4F6860[
	O, I any,
	S comparable,
	M, H any,
	A comparable,
	W any,
] struct {
	mapObjectTransferDeps[O]

	applyLegacyEmptyModifiers func(O)
	loadModifierData          func(O) I
	loadModifierSlot          func(I, int) S
	modifierNameLength        func(S) uint32
	rwByte                    func(uint8) uint8
	rwModifierName            func(S, uint8)
	readModifierName          func(uint8) string
	modifierIDByName          func(string) int32
	modifierByID              func(int32) M
	applyModifiers            func(O, [4]M, uint32)

	unitGetHP           func(O) uint16
	rwWord              func(uint16) uint16
	loadHealthData      func(O) H
	loadHealthMaximum   func(H) uint16
	switchToSolo        func() int32
	notMultiplayer      func() int32
	questMode           func() bool
	anyTrackedPlayers   func() int32
	unitSetHP           func(O, uint16)
	loadTypeIndex       func(O) uint16
	armorClass          func(uint16) A
	loadArmorHP         func(A) uint16
	storeHealthMaximum  func(H, uint16)
	storeHealthBaseline func(H, uint16) // GAME.EXE 004F6A82 writes HealthData +0x02.

	rwDummyByte    func()
	loadUpdateData func(O) W
	rwResaleFlags  func(W)
}

// armorXfer4F6860 transfers durability starting in version 41.
// In read mode, versions before 11 apply only the empty modifier list.
func armorXfer4F6860[
	O, I any,
	S comparable,
	M, H any,
	A comparable,
	W any,
](object O, deps armorXferDeps4F6860[O, I, S, M, H, A, W]) int32 {
	savedStateFrame := deps.loadStateFrame(object)
	versionWord, ok := deps.transferObject(object, armorXferCurrentVersion4F6860)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	// 004F68C8 loads the mode once and reuses that value for both the legacy
	// shortcut and the normal modifier direction.
	modifierMode := deps.readMode()
	if version < 11 && modifierMode == 1 {
		deps.applyLegacyEmptyModifiers(object)
		return 1
	}

	if modifierMode != 0 {
		modifiers := readMapModifierSlots(deps.rwByte, deps.readModifierName, deps.modifierIDByName, deps.modifierByID)
		deps.applyModifiers(object, modifiers, ^uint32(0))
	} else {
		data := deps.loadModifierData(object)
		writeMapModifierSlots(data, deps.loadModifierSlot, deps.modifierNameLength, deps.rwByte, deps.rwModifierName)
	}

	if version >= 41 {
		hp := deps.rwWord(deps.unitGetHP(object))
		health := deps.loadHealthData(object)
		if maximum := deps.loadHealthMaximum(health); hp > maximum {
			hp = maximum
		}

		if deps.readMode() == 1 {
			direct := deps.switchToSolo() == 1
			if !direct {
				direct = deps.notMultiplayer() == 1
			}
			if !direct && deps.questMode() {
				direct = deps.anyTrackedPlayers() != 0
			}

			if direct {
				deps.unitSetHP(object, hp)
			} else {
				armor := deps.armorClass(deps.loadTypeIndex(object))
				var zero A
				if armor != zero {
					health := deps.loadHealthData(object)
					maximum := deps.loadArmorHP(armor)
					deps.storeHealthMaximum(health, maximum)

					health = deps.loadHealthData(object)
					baselineHP := deps.loadArmorHP(armor)
					deps.storeHealthBaseline(health, baselineHP)

					deps.unitSetHP(object, deps.loadArmorHP(armor))
				}
			}
		}
	}

	if versionWord == 61 {
		// The original writes an uninitialized stack byte in save mode, so
		// only the one-byte stream event—not a stable input value—is contractual.
		deps.rwDummyByte()
	}
	if version >= 62 {
		deps.rwResaleFlags(deps.loadUpdateData(object))
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
