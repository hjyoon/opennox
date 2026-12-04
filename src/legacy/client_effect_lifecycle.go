package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func ResumeStartupMusic_4137E0() { resumeStartupMusic_4137E0() }
func Sub_473930()                { loadClientStatusAnimations() }
func Sub_473960()                { clearClientStatusAnimations() }
func Sub_43DB60()                { pushScriptMusicScope() }
func Sub_43DBA0()                { popScriptMusicScope() }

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

func pushScriptMusicScope() int32 {
	if int32(clientAudioStorage.music_word_816372) >= 3 {
		clientAudioStorage.music_word_816372 = 3
		return 3
	}
	pushScriptMusic()
	level := uint32(clientAudioStorage.music_word_816372)
	*memmap.PtrUint32(0x5D4594, 816076+uintptr(4*level)) = uint32(clientAudioStorage.music_word_816368)
	clientAudioStorage.music_word_816368 = 0
	clientAudioStorage.music_word_816372++
	return int32(clientAudioStorage.music_word_816372)
}

func popScriptMusicScope() {
	if clientAudioStorage.music_word_816372 > 0 {
		clientAudioStorage.music_word_816372--
		clientAudioStorage.music_word_816368 = memmap.Uint32(0x5D4594, 816076+uintptr(4*clientAudioStorage.music_word_816372))
		restoreScriptMusic()
	} else {
		clientAudioStorage.music_word_816372 = 0
	}
}
