package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func gameSettingsActualDirtyCell4161E0() unsafe.Pointer {
	if world := activeGameSettingsWorld(); world != nil {
		if word := world.GameSettingsDirtyWord_62F180(); word != nil {
			return unsafe.Pointer(word)
		}
	}
	return unsafe.Pointer(&legacyAddressableWords.gameSettingsDirty_62F180)
}

func gameSettingsDefaultWord4161E0(service int, arg int32) uint32 {
	switch int32(service) {
	case gameSettingsPlayerCount4161E0:
		return uint32(GetServer().S().Players.Count())
	case gameSettingsPlayerLimit4161E0:
		return uint32(serverPlayerLimit_409FA0())
	case gameSettingsHeadless4161E0:
		return uint32(bool2int(noxflags.HasEngine(noxflags.EngineFlag(arg))))
	case gameSettingsHostSlotActive4161E0:
		return uint32(bool2int(GetServer().S().Players.ByIndRaw(server.HostPlayerIndex).IsActive()))
	case gameSettingsVideo4161E0:
		return uint32(CurrentVideoModeID_43BE50())
	case gameSettingsFlags4161E0:
		return uint32(noxflags.GetGame())
	case gameSettingsGameData4161E0:
		return uint32(int32(gameModeScoreLimit_40A020(int16(arg))))
	case gameSettingsModeByte4161E0:
		return uint32(gameModeTimeLimitMinutes_40A180(int16(arg)))
	case gameSettingsCheckFlag4161E0:
		return uint32(bool2int(noxflags.HasGame(noxflags.GameFlag(arg))))
	case gameSettingsArmorMask4161E0:
		return gameSettingsArmorMask453710()
	default:
		return 0
	}
}

func gameSettingsDefaultString4161E0(service int) unsafe.Pointer {
	if int32(service) == gameSettingsServerName4161E0 {
		return serverNamePtr_40A4C0()
	}
	return currentMapNamePtr_409B40()
}

func gameSettingsDefaultFill4161E0(service int, out []byte) {
	if int32(service) == gameSettingsSpellMask4161E0 {
		var mask server.SpellAllowanceMask
		gameSettingsSpellMask454040(&mask)
		words := mask.LittleEndianBytes()
		copy(out, words[:])
		return
	}
	var mask server.WeaponAllowanceMask
	gameSettingsWeaponMask4536B0(&mask)
	copy(out, mask[:])
}

func gameSettingsCopy4161E0(dst, src unsafe.Pointer, n uintptr) {
	copy(unsafe.Slice((*byte)(dst), n), unsafe.Slice((*byte)(src), n))
}
