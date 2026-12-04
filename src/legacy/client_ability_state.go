package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

const spellFlashCounterOffset_6D495C = 0x6D495C - 0x5D4594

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
