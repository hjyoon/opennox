package noxscript

import (
	"github.com/opennox/noxscript/ns/asm"
	"github.com/opennox/noxscript/ns/v4/audio"
)

func init() {
	Register(asm.BuiltinAudioEvent, nsAudioEvent)
	Register(asm.BuiltinMusic, nsMusic)
	Register(asm.BuiltinMusicPushEvent, nsMusicPushEvent)
	Register(asm.BuiltinMusicPopEvent, nsMusicPopEvent)
	Register(asm.BuiltinMusicEvent, nsMusicEvent)
}

func nsAudioEvent(s VM) int {
	wp := s.PopWaypointNS()
	snd := audio.Name(s.PopString())
	if wp != nil {
		s.NoxScript().AudioEvent(snd, wp)
	}
	return 0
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
