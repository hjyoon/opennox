package legacy

import "github.com/opennox/opennox/v1/common/memmap"

var (
	confusionStatusAnimation_6E009C *ImageRef // GAME.EXE 0047393F publishes ConfusedBirdies.
	sphericalShieldAnimation_6E00A0 *ImageRef // GAME.EXE 0047394C publishes SphericalShieldAnim.
)

func ResumeStartupMusic_4137E0()          { resumeStartupMusic_4137E0() }
func LoadClientStatusAnimations_473930()  { loadClientStatusAnimations_473930() }
func ClearClientStatusAnimations_473960() { clearClientStatusAnimations_473960() }
func PushScriptMusicScope_43DB60()        { pushScriptMusicScope_43DB60() }
func PopScriptMusicScope_43DBA0()         { popScriptMusicScope_43DBA0() }

func ConfusionStatusAnimation_6E009C() *ImageRef { return confusionStatusAnimation_6E009C }
func SphericalShieldAnimation_6E00A0() *ImageRef { return sphericalShieldAnimation_6E00A0 }

func loadClientStatusAnimations_473930() *ImageRef {
	// GAME.EXE 00473930 publishes the first reference before loading the
	// second and returns the second reference.
	confusionStatusAnimation_6E009C = Nox_xxx_gLoadAnim("ConfusedBirdies")
	shield := Nox_xxx_gLoadAnim("SphericalShieldAnim")
	sphericalShieldAnimation_6E00A0 = shield
	return shield
}

func clearClientStatusAnimations_473960() {
	confusionStatusAnimation_6E009C = nil
	sphericalShieldAnimation_6E00A0 = nil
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
