package legacy

func Nox_xxx_loadLook_415D50() { titleLoadTable415960(titleArmor415960) }

func Nox_xxx_loadModifyers_4158C0() { titleLoadTable415960(titleWeapon415960) }

func Nox_xxx_tileAlloc_410F60_init() int { return int(tileAllocNative410F60()) }

func Nox_xxx_tileFree_410FC0_free() { tileFreeNative410FC0() }

func Nox_xxx_initSinCosTables_414C90() { trigInitNative414C90() }

func InitStartupPauseState_4134D0() { initStartupPauseState_4134D0() }

func RegisterPauseFocusCallbacks_413920() { registerPauseFocusCallbacks_413920() }

func ResetFocusCallbacks_42EDC0() { resetFocusCallbacks_42EDC0() }

func ReleasePlaybackAudioContext_431270() { releasePlaybackAudioContext_431270() }

func StopPlaybackAudioVoices_431290() { stopPlaybackAudioVoices_431290() }

func DestroyAllAudioContexts_4875F0() { destroyAllAudioContexts_4875F0() }

func DestroyAllAudioDevices_4870A0() { destroyAllAudioDevices_4870A0() }

func InitTextInputHelper_431370() int {
	// GAME.EXE 00488B79 installs a helper at 006F7B18. Go entry fields own its text state.
	return 1
}

func ReleaseTextInputHelpers_431380() {
	// GAME.EXE 00488BA0 releases the entry field helper, and 004896E0 frees the static text line buffer.
}
