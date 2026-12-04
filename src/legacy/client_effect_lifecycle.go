package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func ResumeStartupMusic_4137E0()   { resumeStartupMusic_4137E0() }
func Sub_473930()                  { loadClientStatusAnimations() }
func Sub_473960()                  { clearClientStatusAnimations() }
func PushScriptMusicScope_43DB60() { pushScriptMusicScope_43DB60() }
func PopScriptMusicScope_43DBA0()  { popScriptMusicScope_43DBA0() }

func loadClientStatusAnimations() unsafe.Pointer {
	// GAME.EXE 00473930 publishes the first reference before loading the
	// second and returns the second reference. Packed PE32 globals keep their
	// four-byte layout; native builds store the full addresses in side slots.
	*memmap.PtrPtr(0x5D4594, 1096456) = Nox_xxx_gLoadAnim("ConfusedBirdies").C()
	shield := Nox_xxx_gLoadAnim("SphericalShieldAnim").C()
	*memmap.PtrPtr(0x5D4594, 1096460) = shield
	return shield
}

func clearClientStatusAnimations() {
	*memmap.PtrPtr(0x5D4594, 1096456) = nil
	*memmap.PtrPtr(0x5D4594, 1096460) = nil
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
