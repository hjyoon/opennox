package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func guiBarStateNativeWord(index int) *uint32 {
	switch uint32(index) {
	case 0:
		return &clientTubeState.normalHealthShadow
	case 1:
		return &clientTubeState.normalHealthColor
	case 2:
		return memmap.PtrUint32(0x5D4594, poisonMeterColorOffset_6DEF10)
	case 3:
		return memmap.PtrUint32(0x5D4594, poisonMeterShadowOffset_6DF314)
	case 4:
		return &clientTubeMeters[0].current
	case 5:
		return &clientTubeMeters[0].maximum
	case 6:
		return &clientTubeMeters[0].color
	case 7:
		return &clientTubeMeters[0].shadow
	case 8:
		return &clientTubeMeters[1].current
	case 9:
		return &clientTubeMeters[1].maximum
	case 10:
		return &clientTubeState.iconTicks
	case 11:
		return &clientTubeState.poisoned
	default:
		return nil
	}
}

func setClientCurrentHealth_470CB0(current int32) int32 {
	clientTubeMeters[0].current = uint32(current)
	return current
}

func clientCurrentHealth_470CC0() int32 { return int32(clientTubeMeters[0].current) }

func clientMaximumHealth_470CD0() int32 { return int32(clientTubeMeters[0].maximum) }

func guiBarStateNative(index int, value, maximum int32) int32 {
	switch index {
	case 0:
		*guiBarStateNativeWord(11) = uint32(value)
		first, second := *guiBarStateNativeWord(1), *guiBarStateNativeWord(0)
		result := second
		if value != 0 {
			first, second = *guiBarStateNativeWord(2), *guiBarStateNativeWord(3)
			result = first
		}
		*guiBarStateNativeWord(6), *guiBarStateNativeWord(7) = first, second
		return int32(result)
	case 1, 3:
		if player := (*server.Player)(alloc.PointerFromNativeWord(worldOwnerStorage.localClientPlayerWord_853BB0)); player != nil {
			if index == 1 {
				player.Info().SetMaxHealth(uint32(maximum))
			} else {
				player.Info().SetMaxMana(uint32(maximum))
			}
		}
		current := 4
		if index == 3 {
			current = 8
		}
		*guiBarStateNativeWord(current + 1) = uint32(maximum)
		*guiBarStateNativeWord(current) = uint32(value)
		*guiBarStateNativeWord(10) = 32
		return value
	case 2:
		return setClientCurrentHealth_470CB0(value)
	case 4:
		*guiBarStateNativeWord(8) = uint32(value)
		return value
	case 5:
		return int32(*guiBarStateNativeWord(8))
	}
	panic("invalid GUI bar state entry")
}
