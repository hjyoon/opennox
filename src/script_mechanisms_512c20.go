package opennox

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// unlockScriptDoor_512C20 clears the lock code and emits the unlock sound.
// GAME.EXE PE32 file offset 0x112C20.
func unlockScriptDoor_512C20(vm noxscript.VM) int {
	writeScriptDoorLock_512C48(vm.(*noxScript), 0, sound.SoundUnlock)
	return 0
}

// lockScriptDoor_512C60 writes the forced lock code and emits the lock sound.
// GAME.EXE PE32 file offset 0x112C60.
func lockScriptDoor_512C60(vm noxscript.VM) int {
	writeScriptDoorLock_512C48(vm.(*noxScript), 5, sound.SoundLock)
	return 0
}

// writeScriptDoorLock_512C48 applies the lock byte before the direct audio
// call. The corresponding store in LockDoor is at GAME.EXE 00512C88.
func writeScriptDoorLock_512C48(script *noxScript, lockCode byte, soundID sound.ID) {
	if door := script.PopObject(); door != nil && door.Class().Has(object.ClassDoor) {
		door.UpdateDataDoor().LockCode = lockCode
		script.s.Audio.EventObjNative501960(soundID, door, 0, 0)
	}
}

// isScriptDoorLocked_512D20 tests the lock byte at DoorUpdateData +0x01.
// GAME.EXE PE32 file offset 0x112D20.
func isScriptDoorLocked_512D20(vm noxscript.VM) int {
	script := vm.(*noxScript)
	door := script.PopObject()
	script.PushBool(door != nil && door.IsLocked())
	return 0
}

// readScriptElevatorState_5154A0 zero-extends the byte at update data +0x0C.
// GAME.EXE PE32 file offset 0x1154A0.
func readScriptElevatorState_5154A0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	state := int32(-1)
	if elevator := script.PopObject(); elevator != nil && elevator.Class().Has(object.ClassElevator) {
		state = int32(elevator.UpdateDataElevator().MovementState)
	}
	script.PushI32(state)
	return 0
}
