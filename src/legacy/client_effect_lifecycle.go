package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	ConfusionStatusAnimationOffset_6E009C = 1096456 // GAME.EXE 0047393F publishes ConfusedBirdies.
	SphericalShieldAnimationOffset_6E00A0 = 1096460 // GAME.EXE 0047394C publishes SphericalShieldAnim.
)

func ResumeStartupMusic_4137E0()          { resumeStartupMusic_4137E0() }
func LoadClientStatusAnimations_473930()  { loadClientStatusAnimations_473930() }
func ClearClientStatusAnimations_473960() { clearClientStatusAnimations_473960() }
func PushScriptMusicScope_43DB60()        { pushScriptMusicScope_43DB60() }
func PopScriptMusicScope_43DBA0()         { popScriptMusicScope_43DBA0() }

func loadClientStatusAnimations_473930() unsafe.Pointer {
	// GAME.EXE 00473930 publishes the first reference before loading the
	// second and returns the second reference. Packed PE32 globals keep their
	// four-byte layout; native builds store the full addresses in side slots.
	*memmap.PtrPtr(0x5D4594, ConfusionStatusAnimationOffset_6E009C) = Nox_xxx_gLoadAnim("ConfusedBirdies").C()
	shield := Nox_xxx_gLoadAnim("SphericalShieldAnim").C()
	*memmap.PtrPtr(0x5D4594, SphericalShieldAnimationOffset_6E00A0) = shield
	return shield
}

func clearClientStatusAnimations_473960() {
	*memmap.PtrPtr(0x5D4594, ConfusionStatusAnimationOffset_6E009C) = nil
	*memmap.PtrPtr(0x5D4594, SphericalShieldAnimationOffset_6E00A0) = nil
}

func pushScriptMusicScope_43DB60() int32 {
	if int32(clientAudioStorage.musicScopeDepth_69BA88) >= 3 {
		clientAudioStorage.musicScopeDepth_69BA88 = 3
		return 3
	}
	pushScriptMusic_43DA80()
	level := uint32(clientAudioStorage.musicScopeDepth_69BA88)
	*memmap.PtrUint32(0x5D4594, 816076+uintptr(4*level)) = uint32(clientAudioStorage.musicStackDepth_69BA84)
	clientAudioStorage.musicStackDepth_69BA84 = 0
	clientAudioStorage.musicScopeDepth_69BA88++
	return int32(clientAudioStorage.musicScopeDepth_69BA88)
}

func popScriptMusicScope_43DBA0() {
	if clientAudioStorage.musicScopeDepth_69BA88 > 0 {
		clientAudioStorage.musicScopeDepth_69BA88--
		clientAudioStorage.musicStackDepth_69BA84 = memmap.Uint32(0x5D4594, 816076+uintptr(4*clientAudioStorage.musicScopeDepth_69BA88))
		restoreScriptMusic_43DAD0()
	} else {
		clientAudioStorage.musicScopeDepth_69BA88 = 0
	}
}
