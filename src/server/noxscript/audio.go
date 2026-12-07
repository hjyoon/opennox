package noxscript

import "github.com/opennox/noxscript/ns/asm"

func init() {
	Register(asm.BuiltinMusic, requestScriptMusicTrack_516430)
	Register(asm.BuiltinMusicPushEvent, saveScriptMusicRequest_5164A0)
	Register(asm.BuiltinMusicPopEvent, restoreScriptMusicRequest_5164E0)
	Register(asm.BuiltinMusicEvent, stopScriptMusicTrack_516520)
}

// requestScriptMusicTrack_516430 pops the volume word before the track word.
// GAME.EXE PE32 file offset 0x116430.
func requestScriptMusicTrack_516430(vm VM) int {
	volumePercent := int(vm.PopU32())
	trackIndex := int(vm.PopU32())
	vm.NoxScript().Music(trackIndex, volumePercent)
	return 0
}

// saveScriptMusicRequest_5164A0 saves the current request in the active scope.
// GAME.EXE PE32 file offset 0x1164A0.
func saveScriptMusicRequest_5164A0(vm VM) int {
	vm.NoxScript().MusicPushEvent()
	return 0
}

// restoreScriptMusicRequest_5164E0 restores the most recent saved request.
// GAME.EXE PE32 file offset 0x1164E0.
func restoreScriptMusicRequest_5164E0(vm VM) int {
	vm.NoxScript().MusicPopEvent()
	return 0
}

// stopScriptMusicTrack_516520 requests track zero. GAME.EXE PE32 file
// offset 0x116520.
func stopScriptMusicTrack_516520(vm VM) int {
	vm.NoxScript().MusicEvent()
	return 0
}
