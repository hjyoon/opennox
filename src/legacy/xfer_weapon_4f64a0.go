package legacy

const (
	weaponXferCurrentVersion4F64A0 = uint16(64)

	weaponXferClassMask4F64A0      = uint32(0x00001000)
	weaponXferSubclassMask4F64A0   = uint32(0x047f0000)
	weaponXferLegacySkipMask4F64A0 = uint32(0x04000000)
)

// weaponXferDeps4F64A0 exposes every observable load, store, stream transfer,
// mode read, and callback in GAME.EXE 004F64A0. All pointer-bearing records
// remain generic so the contract cannot inherit PE32 pointer truncation.
type weaponXferDeps4F64A0[
	O, I any,
	S comparable,
	M, U, H any,
	P comparable,
	W any,
] struct {
	mapObjectTransferDeps[O]
	mapEquipmentDurabilityDeps[O, H, P]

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

	loadClass          func(O) uint32
	loadSubclass       func(O) uint32
	loadUseData        func(O) U
	loadChargeCurrent  func(U) uint8
	loadChargeMaximum  func(U) uint8
	loadChargeValue    func(U) int32
	rwDword            func(int32) int32
	storeChargeCurrent func(U, uint8)
	storeChargeMaximum func(U, uint8)
	storeChargeValue   func(U, int32)

	loadUpdateData func(O) W
	rwResaleFlags  func(W)
}

// weaponXfer4F64A0 transfers charges and durability for the recorded version.
// In read mode, versions before 11 apply only the empty modifier list.
func weaponXfer4F64A0[
	O, I any,
	S comparable,
	M, U, H any,
	P comparable,
	W any,
](object O, deps weaponXferDeps4F64A0[O, I, S, M, U, H, P, W]) int32 {
	savedStateFrame := deps.loadStateFrame(object)
	versionWord, ok := deps.transferObject(object, weaponXferCurrentVersion4F64A0)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	// 004F650B reads this mode once and reuses it for both the pre-v11
	// shortcut and the normal modifier direction.
	modifierMode := deps.readMode()
	if version < 11 && modifierMode == 1 {
		// Only the four PE32 modifier slots are cleared here. The fifth dword
		// in the stack record is not initialized, so this remains a distinct
		// hook rather than fabricating a stable TrailingWord value in Go.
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

	// v14 aliases the version-63 dummy-byte stack slot. When the charge
	// block executes it contains the transferred current charge. Otherwise
	// its original value is undefined; zero is a safe deterministic input for
	// write-mode compatibility, while read mode overwrites it.
	var scratchByte uint8
	if version >= 41 {
		classMask := deps.loadClass(object) & weaponXferClassMask4F64A0
		eligible := false
		if classMask != 0 {
			eligible = deps.loadSubclass(object)&weaponXferSubclassMask4F64A0 != 0
		}

		skipLegacyCharge := false
		if version < 62 && classMask != 0 {
			// This is a second, live subclass load even when the first load did
			// not make the object eligible.
			skipLegacyCharge = deps.loadSubclass(object)&weaponXferLegacySkipMask4F64A0 != 0
		}
		if eligible && !skipLegacyCharge {
			use := deps.loadUseData(object)
			oldCurrent := deps.loadChargeCurrent(use)
			oldMaximum := deps.loadChargeMaximum(use)
			oldValue := deps.loadChargeValue(use)

			_ = oldCurrent // cached by the original even though it is not validated
			scratchByte = deps.rwByte(deps.loadChargeCurrent(use))
			newMaximum := deps.rwByte(deps.loadChargeMaximum(use))
			newValue := oldValue
			if version >= 61 {
				newValue = deps.rwDword(deps.loadChargeValue(use))
			}

			valid := scratchByte <= oldMaximum &&
				newValue >= 0 && newValue <= oldValue &&
				newMaximum == oldMaximum
			if !deps.questMode() || valid {
				deps.storeChargeCurrent(use, scratchByte)
				deps.storeChargeMaximum(use, newMaximum)
				deps.storeChargeValue(use, newValue)
			} else {
				deps.storeChargeCurrent(use, 0)
				deps.storeChargeMaximum(use, oldMaximum)
				deps.storeChargeValue(use, 0)
			}
		}
	}

	if version >= 42 {
		deps.transferDurability(object, deps.readMode)
	}

	if versionWord == 63 {
		scratchByte = deps.rwByte(scratchByte)
	}
	if version >= 64 {
		deps.rwResaleFlags(deps.loadUpdateData(object))
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
