package legacy

import "iter"

type AudioVoiceCandidate struct {
	Priority  int32
	MixedGain uint32
	Occupied  bool
	Playing   bool
}

func audioVoiceCandidate487810(flags uint32, priority int32, mixedGain uint32) AudioVoiceCandidate {
	return AudioVoiceCandidate{
		Priority:  priority,
		MixedGain: mixedGain,
		Occupied:  flags&audioVoiceOccupiedMask != 0,
		Playing:   flags&audioVoicePlaying != 0,
	}
}

// SelectAudioVoice_487810 visits one voice kind in native list order. A free
// voice wins immediately. Otherwise a reservation or paused voice wins a
// priority tie with a playing voice. Playing ties use the mixed gain at +0xB4.
func SelectAudioVoice_487810[Voice comparable](ordered iter.Seq2[Voice, AudioVoiceCandidate]) (Voice, AudioVoiceCandidate) {
	const mixedGainDifference_487889 = 0x666
	var playing, pending, zero Voice
	playingState := AudioVoiceCandidate{Priority: 127, MixedGain: ^uint32(0)}
	pendingState := AudioVoiceCandidate{Priority: 127}
	for voice, state := range ordered {
		if !state.Occupied {
			return voice, state
		}
		if !state.Playing {
			if state.Priority < pendingState.Priority {
				pending, pendingState = voice, state
			}
			continue
		}
		if state.Priority < playingState.Priority ||
			(state.Priority == playingState.Priority && state.MixedGain < playingState.MixedGain &&
				playingState.MixedGain-state.MixedGain >= mixedGainDifference_487889) {
			playing, playingState = voice, state
		}
	}
	if pending != zero && pendingState.Priority <= playingState.Priority {
		return pending, pendingState
	}
	return playing, playingState
}

// AcquireAudioVoice_452810 applies the requested priority to the selected
// occupied voice before the caller stops or reinitializes it.
func AcquireAudioVoice_452810[Voice comparable](ordered iter.Seq2[Voice, AudioVoiceCandidate], priority int32) Voice {
	voice, state := SelectAudioVoice_487810(ordered)
	if state.Occupied && state.Priority > priority {
		var none Voice
		return none
	}
	return voice
}
