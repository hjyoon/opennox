package legacy

import (
	"unsafe"

	"github.com/opennox/libs/player"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	spellFlashCounterOffset_6D495C          = 0x6D495C - 0x5D4594
	clientAbilityTableOffset_6D4268         = 0x6D4268 - 0x5D4594 // Includes unused ability zero.
	clientAbilityFirstRecordOffset_6D4280   = 0x6D4280 - 0x5D4594 // 0045EEC9 writes the first runtime ability.
	clientAbilityDefaultsOffset_5A79A0      = 0x5A79A0 - 0x587000 // 0045EEC3 reads the first default ability.
	clientAbilityRecordCount                = 5
	clientAbilityRecordSize                 = 0x18
	clientAbilityCastImmediatelyFieldOffset = 0x04
	clientAbilityAvailableFieldOffset       = 0x08
	clientAbilityActiveMaskFieldOffset      = 0x0C
	clientAbilityCooldownStartFieldOffset   = 0x14
)

type clientAbilityState struct {
	abilityID          uint32 // PE32 +0x00, matched by 004610A5.
	castImmediately    uint32 // PE32 +0x04, checked by 0045DFE0 before entering ability targeting.
	available          uint32 // PE32 +0x08, stored by 004610B6.
	activeMask         uint32 // PE32 +0x0C, read by 0046118C.
	learnedLevel       uint32 // PE32 +0x10, cleared by 00460385.
	cooldownStartFrame uint32 // PE32 +0x14, cleared by 0045EEFF.
}

var (
	_ [clientAbilityRecordSize]byte                 = [unsafe.Sizeof(clientAbilityState{})]byte{}
	_ [clientAbilityCastImmediatelyFieldOffset]byte = [unsafe.Offsetof(clientAbilityState{}.castImmediately)]byte{}
	_ [clientAbilityAvailableFieldOffset]byte       = [unsafe.Offsetof(clientAbilityState{}.available)]byte{}
	_ [clientAbilityActiveMaskFieldOffset]byte      = [unsafe.Offsetof(clientAbilityState{}.activeMask)]byte{}
	_ [clientAbilityCooldownStartFieldOffset]byte   = [unsafe.Offsetof(clientAbilityState{}.cooldownStartFrame)]byte{}
)

func clientAbilityStates() []clientAbilityState {
	return memmap.PtrT[[clientAbilityRecordCount]clientAbilityState](0x5D4594, clientAbilityFirstRecordOffset_6D4280)[:]
}

func clientAbilityActive(id uint32) bool {
	mask := uint32(1) << (id & 31)
	for _, state := range clientAbilityStates() {
		if state.abilityID == id {
			return state.activeMask&mask != 0
		}
	}
	return false
}

// initializeQuickbarAbilities_45EEAE rechecks the player at PE32 0x05EEAE
// after the quickbar windows are created. Keep the initial class if the local
// player disappeared during window creation.
func initializeQuickbarAbilities_45EEAE(warriorAtCreation bool) {
	warrior := warriorAtCreation
	if localPlayer := LocalClientPlayer_853BB0(); localPlayer != nil {
		warrior = localPlayer.PlayerClass() == player.Warrior
	}
	if !warrior {
		return
	}
	defaults := memmap.PtrT[[clientAbilityRecordCount]clientAbilityState](0x587000, clientAbilityDefaultsOffset_5A79A0)
	states := clientAbilityStates()
	for index := range states {
		ability := &defaults[index]
		states[index] = clientAbilityState{
			abilityID:       ability.abilityID,
			castImmediately: ability.castImmediately,
			available:       ability.available,
			activeMask:      ability.activeMask,
			learnedLevel:    ability.learnedLevel,
		}
	}
}

func setClientSpellFlash_460EB0(spellID int32, flashCount byte) {
	if spellID >= 0 && spellID < 140 {
		*memmap.PtrUint8(0x5D4594, spellFlashCounterOffset_6D495C+uintptr(spellID)) = flashCount
	}
}

func setClientAbilityAvailability(id, availability int32) unsafe.Pointer {
	frame := gameFrame()
	if availability != 0 {
		frame = 0
	}
	states := clientAbilityStates()
	for i := range states {
		state := &states[i]
		if state.abilityID == uint32(id) {
			state.available = uint32(availability)
			state.cooldownStartFrame = frame
		}
	}
	return (unsafe.Pointer)(memmap.PtrOff(0x5D4594, clientAbilityTableOffset_6D4268+6*clientAbilityRecordSize+clientAbilityCooldownStartFieldOffset))
}

func resetClientAbilityAvailability(index byte) unsafe.Pointer {
	if index != 6 {
		id := memmap.Uint32(0x5D4594, clientAbilityTableOffset_6D4268+clientAbilityRecordSize*uintptr(index))
		return setClientAbilityAvailability(int32(id), 1)
	}
	var result unsafe.Pointer
	for _, state := range clientAbilityStates() {
		result = setClientAbilityAvailability(int32(state.abilityID), 1)
	}
	return result
}

func setClientAbilityActive(id, active int32) unsafe.Pointer {
	mask := uint32(1) << (uint32(id) & 31)
	states := clientAbilityStates()
	for i := range states {
		state := &states[i]
		if state.abilityID != uint32(id) {
			continue
		}
		if active != 0 {
			state.activeMask |= mask
		} else {
			state.activeMask &^= mask
		}
	}
	return (unsafe.Pointer)(memmap.PtrOff(0x5D4594, clientAbilityTableOffset_6D4268+6*clientAbilityRecordSize+clientAbilityActiveMaskFieldOffset))
}

func clientAbilityReward(id, value int32, notify bool) {
	if id < 1 || id >= 6 {
		return
	}
	states := clientAbilityStates()
	for i := range states {
		state := &states[i]
		if state.abilityID != uint32(id) || state.learnedLevel == uint32(value) {
			continue
		}
		if noxflags.HasGame(noxflags.GameClient) {
			if p := LocalClientPlayer_853BB0(); p != nil {
				p.SpellLvl[id] = uint32(value)
			}
		}
		state.learnedLevel = uint32(value)
		if value != 0 {
			bit := int32(bool2int(notify))
			notifyClientAbilityReward(id, uintptr(bit), bit)
		}
	}
}
