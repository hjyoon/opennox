package sound

// Playback flags are stored at PE32 client definition +0x04 and server descriptor +0x10.
const (
	EventRepeatSequence           = 0x01 // GAME.EXE 00451D06 restarts the exhausted sequence.
	EventRandomSampleOrder        = 0x02 // GAME.EXE 00451D3C selects a random remaining sample.
	EventPlaySampleSequence       = 0x04 // GAME.EXE 00451DEF selects the sample sequence.
	EventUseSampleDelay           = 0x08 // GAME.EXE 00452653 applies the configured delay.
	EventPreferNewAtSimilarVolume = 0x10 // GAME.EXE 00451C2A chooses the ordering for similar volumes.
)

// EventBufferDelayBoundaryMillis is the delay compared at GAME.EXE 00452671
// when starting an event and at 0045278B and 004527DD when refilling a voice.
const EventBufferDelayBoundaryMillis = 33

// EventRanksBefore_451BE0 is the insertion comparison for a sound's ranked
// events. Near ties depend on the already-ranked event's playback state.
func EventRanksBefore_451BE0(level, otherLevel, definitionVolume, flags uint32, otherAwaitingVoice bool) bool {
	if max(level, otherLevel)-min(level, otherLevel) >= definitionVolume/10 {
		return level > otherLevel
	}
	return otherAwaitingVoice != (flags&EventPreferNewAtSimilarVolume != 0)
}

// EventPan_452FA0 converts the signed pan to the event timer's 0..16384 scale.
func EventPan_452FA0(pan int) uint32 {
	return uint32(min(50, max(-50, pan))*8192/50 + 8192)
}

// Hearing flags occupy PE32 server descriptor offset +0x04.
const (
	HearingFromFriendlySources   = 0x10 // GAME.EXE 0050CF7D accepts a friendly source.
	HearingRequireHighAudibility = 0x20 // GAME.EXE 0050D0C4 uses the higher threshold at 005C0494.
	HearingAllowLowAudibility    = 0x40 // GAME.EXE 0050D0D9 uses the lower threshold at 005C049C.
)

// AVNT property IDs index the dispatch table at GAME.EXE 00452AD4 (PE32 file offset 0x52AD4).
const (
	AVNTEnd                  = 0
	AVNTVoicePriorityClass   = 1
	AVNTPlaybackFlags        = 2
	AVNTVolumePercent        = 3
	AVNTConcurrentEventLimit = 4
	AVNTLoopCycleLimit       = 5
	AVNTPitchRange           = 6
	AVNTSampleList           = 7
	AVNTSampleDelayRange     = 8
	AVNTAudibleDistance      = 9
	AVNTHearingFlags         = 10
)
