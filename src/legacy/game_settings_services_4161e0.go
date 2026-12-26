package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func gameSettingsActualDirtyCell4161E0() unsafe.Pointer {
	return gameSettingsActualDirtyCellInWorld_62F180(activeGameSettingsWorld())
}

func gameSettingsActualDirtyCellInWorld_62F180(world *server.Server) unsafe.Pointer {
	if world != nil {
		if word := world.GameSettingsDirtyWord_62F180(); word != nil {
			return unsafe.Pointer(word)
		}
	}
	return unsafe.Pointer(&legacyAddressableWords.gameSettingsDirty_62F180)
}

func gameSettingsDefaultWord4161E0(world *server.Server, service int, arg int32) uint32 {
	switch int32(service) {
	case gameSettingsPlayerCount4161E0:
		return uint32(world.Players.Count())
	case gameSettingsPlayerLimit4161E0:
		return uint32(ServerPlayerLimitInWorld_409FA0(world))
	case gameSettingsHeadless4161E0:
		return uint32(bool2int(noxflags.HasEngine(noxflags.EngineFlag(arg))))
	case gameSettingsHostSlotActive4161E0:
		return uint32(bool2int(world.Players.ByIndRaw(server.HostPlayerIndex).IsActive()))
	case gameSettingsVideo4161E0:
		if !usesSharedMapState(world) {
			// A secondary world has no display backend. Use its advertised mode.
			display := world.PublishedSettings_62F0D0().DisplayModeAndFlags
			return uint32(display) & publishedResolutionCompareMask_416262
		}
		return uint32(CurrentVideoModeID_43BE50())
	case gameSettingsFlags4161E0:
		return uint32(GameFlagsInWorld_40A5B0(world))
	case gameSettingsGameData4161E0:
		return uint32(int32(gameModeScoreLimitInWorld_40A020(world, int16(arg))))
	case gameSettingsModeByte4161E0:
		return uint32(gameModeTimeLimitMinutesInWorld_40A180(world, int16(arg)))
	case gameSettingsCheckFlag4161E0:
		return uint32(bool2int(GameFlagsInWorld_40A5B0(world).Has(noxflags.GameFlag(arg))))
	case gameSettingsArmorMask4161E0:
		return gameSettingsArmorMaskInWorld453710(world)
	default:
		return 0
	}
}

func gameSettingsDefaultString4161E0(world *server.Server, service int) unsafe.Pointer {
	if int32(service) == gameSettingsServerName4161E0 {
		return unsafe.Pointer(serverNameBufferInWorld_5D4AC0(world))
	}
	if !usesSharedMapState(world) {
		name := append([]byte(SelectedMapNameInWorld_409B40(world)), 0)
		return unsafe.Pointer(&name[0])
	}
	return currentMapNamePtr_409B40()
}

func gameSettingsDefaultFill4161E0(world *server.Server, service int, out []byte) {
	if int32(service) == gameSettingsSpellMask4161E0 {
		var mask server.SpellAllowanceMask
		gameSettingsSpellMaskInWorld454040(world, &mask)
		words := mask.LittleEndianBytes()
		copy(out, words[:])
		return
	}
	var mask server.WeaponAllowanceMask
	gameSettingsWeaponMaskInWorld4536B0(world, &mask)
	copy(out, mask[:])
}

func gameSettingsCopy4161E0(dst, src unsafe.Pointer, n uintptr) {
	copy(unsafe.Slice((*byte)(dst), n), unsafe.Slice((*byte)(src), n))
}
