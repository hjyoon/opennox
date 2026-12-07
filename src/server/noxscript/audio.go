package noxscript

import "github.com/opennox/noxscript/ns/asm"

func init() {
	Register(asm.BuiltinMusic, nsMusic)
	Register(asm.BuiltinMusicPushEvent, nsMusicPushEvent)
	Register(asm.BuiltinMusicPopEvent, nsMusicPopEvent)
	Register(asm.BuiltinMusicEvent, nsMusicEvent)
}

// GAME.EXE 00516430 pops the volume before the track.
func nsMusic(s VM) int {
	volume := int(s.PopU32())
	track := int(s.PopU32())
	s.NoxScript().Music(track, volume)
	return 0
}

func nsMusicPushEvent(s VM) int {
	s.NoxScript().MusicPushEvent()
	return 0
}

func nsMusicPopEvent(s VM) int {
	s.NoxScript().MusicPopEvent()
	return 0
}

func nsMusicEvent(s VM) int {
	s.NoxScript().MusicEvent()
	return 0
}
