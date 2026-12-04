package legacy

func Nox_xxx_loadLook_415D50() { titleLoadTable415960(titleArmor415960) }

func Nox_xxx_loadModifyers_4158C0() { titleLoadTable415960(titleWeapon415960) }

func Nox_xxx_tileAlloc_410F60_init() int { return int(tileAllocNative410F60()) }

func Nox_xxx_tileFree_410FC0_free() { tileFreeNative410FC0() }

func Nox_xxx_initSinCosTables_414C90() { trigInitNative414C90() }

func InitStartupPauseState_4134D0() { initStartupPauseState_4134D0() }

func RegisterPauseFocusCallbacks_413920() { registerPauseFocusCallbacks_413920() }

func ResetFocusCallbacks_42EDC0() { resetFocusCallbacks_42EDC0() }

func Sub_451970() { Game2AudioShutdownNative() }

func ReleasePlaybackAudioContext_431270() { releasePlaybackAudioContext_431270() }

func StopPlaybackAudioVoices_431290() { stopPlaybackAudioVoices_431290() }

func Sub_4875F0() { destroyAllAudioContexts_4875F0() }

func Sub_4870A0() { destroyAllAudioDevices_4870A0() }

func Sub_431370() int {
	// The original initializes a four-byte text-input helper and stores its
	// pointer in a PE32 uint32 global. Native entry fields keep this state in Go.
	return 1
}

func Sub_431380() {
	// Native entry fields do not allocate the PE32 text-input helper.
}
