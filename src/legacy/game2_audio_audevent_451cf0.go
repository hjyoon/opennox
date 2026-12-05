package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/sound"
)

// GAME.EXE 00452671 and 0045278B use 33 ms to choose buffered or delayed playback.
const audioEventBufferDelayBoundaryMillis = 33

// These five dependencies used PE32 packed event offsets in a separate C file.
// Selection arrays are scalar DWORDs; sample and buffer results are pointers.
func game2AudioStart451CA0(e *game2AudioEvent) unsafe.Pointer {
	e.Remaining = e.SampleCount
	if e.SampleCount == 0 {
		return nil
	}
	if e.SampleCount > 32 {
		e.Remaining = 32
	} // malformed native state policy.
	for i := uint32(0); i < e.Remaining; i++ {
		e.Order[i] = i
	}
	e.Cursor = -1
	return game2AudioNext451CF0(e)
}
func game2AudioNext451CF0(e *game2AudioEvent) unsafe.Pointer {
	d := game2AudioDef(e.Definition)
	if d == nil {
		return nil
	}
	if e.Remaining != 0 {
		if e.Remaining > 32 {
			return nil
		}
		if d.word(audioDefPlaybackFlagsWord)&sound.EventRandomSampleOrder != 0 {
			i := int(game2AudioRandom(0, int32(e.Remaining)-1, 376))
			if i < 0 || i >= int(e.Remaining) {
				return nil
			}
			e.Cursor = int32(e.Order[i])
			copy(e.Order[i:], e.Order[i+1:e.Remaining])
		} else {
			e.Cursor++
		}
		e.Remaining--
		if e.Cursor < 0 || e.Cursor >= 32 {
			return nil
		}
		// The old handle+24 buffer is represented by the real C-owned sample
		// token; only the native backend may interpret it, never packed C.
		return e.Samples[e.Cursor]
	}
	if d.word(audioDefPlaybackFlagsWord)&sound.EventRepeatSequence != 0 {
		if d.word(game2AudioMaxLoopCyclesWord_4529F2) != 0 {
			e.Loops++
			if int32(e.Loops) >= int32(d.word(game2AudioMaxLoopCyclesWord_4529F2)) {
				return nil
			}
		}
		return game2AudioStart451CA0(e)
	}
	return nil
}
func game2AudioLoadSample451F30(e *game2AudioEvent, index int32) int32 {
	d := game2AudioDef(e.Definition)
	if d == nil || index < 0 || index >= 32 || e.SampleCount >= 32 {
		return 0
	}
	p := game2AudioSampleAt(d.sample(int(index)))
	e.Samples[e.SampleCount] = p
	if p != nil {
		game2AudioRetain(p)
		e.SampleCount++
		return int32(e.SampleCount)
	}
	return 0 // failed sample has no scalar pointer-as-result alias.
}
func game2AudioReleaseSamples451F90(e *game2AudioEvent) int32 {
	count := e.SampleCount
	if count > 32 {
		count = 32
	}
	for i := uint32(0); i < count; i++ {
		game2AudioRelease(e.Samples[i])
		e.Samples[i] = nil
	}
	e.SampleCount = 0
	return int32(count)
}
func game2AudioLoad451DC0(e *game2AudioEvent) int32 {
	d := game2AudioDef(e.Definition)
	if d == nil {
		return 0
	}
	if e.SampleCount != 0 {
		if d.word(audioDefMinSampleDelayWord) < audioEventBufferDelayBoundaryMillis {
			return int32(e.SampleCount)
		}
		game2AudioReleaseSamples451F90(e)
	}
	if d.word(audioDefPlaybackFlagsWord)&sound.EventPlaySampleSequence != 0 {
		if d.word(audioDefMinSampleDelayWord) >= audioEventBufferDelayBoundaryMillis {
			return game2AudioLoadSample451F30(e, game2AudioShuffle451E80(e))
		}
		count := int32(d.word(audioDefSampleCountWord))
		if count > 32 {
			count = 32
		}
		for i := int32(0); i < count; i++ {
			game2AudioLoadSample451F30(e, i)
		}
		return int32(d.word(audioDefSampleCountWord))
	}
	i := int32(0)
	if d.word(audioDefPlaybackFlagsWord)&sound.EventRandomSampleOrder != 0 {
		i = game2AudioRandom(0, int32(d.word(audioDefSampleCountWord))-1, 536)
	}
	return game2AudioLoadSample451F30(e, i)
}
func game2AudioShuffle451E80(e *game2AudioEvent) int32 {
	d := game2AudioDef(e.Definition)
	if d == nil {
		return 0
	}
	if int32(e.ShuffleRemaining) <= 0 {
		e.ShuffleRemaining = d.word(audioDefSampleCountWord)
		if e.ShuffleRemaining > 32 {
			return 0
		}
		for i := uint32(0); i < e.ShuffleRemaining; i++ {
			e.Shuffle[i] = e.ShuffleRemaining - i - 1
		}
	}
	if e.ShuffleRemaining == 0 {
		return 0
	}
	e.ShuffleRemaining--
	if d.word(audioDefPlaybackFlagsWord)&sound.EventRandomSampleOrder == 0 {
		return int32(e.Shuffle[e.ShuffleRemaining])
	}
	i := int(game2AudioRandom(0, int32(e.ShuffleRemaining), 431))
	if i < 0 || i > int(e.ShuffleRemaining) {
		return 0
	}
	v := e.Shuffle[i]
	copy(e.Shuffle[i:], e.Shuffle[i+1:e.ShuffleRemaining+1])
	return int32(v)
}
func prepareAudioEventVoice_452580(event *game2AudioEvent) int32 {
	definition := game2AudioDef(event.Definition)
	if definition == nil || definition.word(audioDefSampleCountWord) == 0 {
		return 0
	}
	event.Loops = 0
	priority := int32(definition.word(audioDefVoicePriorityClassWord)) + event.Category
	event.Voice = acquireAudioEventVoice_452810(priority, 0)
	voice := event.Voice
	if voice == nil {
		return 0
	}
	pitch := game2AudioRandom(int32(definition.word(audioDefMinPitchWord)), int32(definition.word(audioDefMaxPitchWord)), 1482)
	voice.Group.Timers[1].SetRaw(uint32(pitch + 100))
	voice.Flags |= audioVoiceReserved
	voice.Owner = event
	event.PlaybackState = audioEventReadyToPlay
	if definition.word(audioDefPlaybackFlagsWord)&sound.EventUseSampleDelay != 0 {
		delay := game2AudioRandom(int32(definition.word(audioDefMinSampleDelayWord)), int32(definition.word(audioDefMaxSampleDelayWord)), 1497)
		if delay > audioEventBufferDelayBoundaryMillis {
			scheduleAudioEventDelay_452690(event, int64(delay), audioEventReadyToPlay)
		}
	}
	return 1
}
func refillAudioEventVoice_452770(voice *game2AudioVoice) int32 {
	if voice == nil || voice.Owner == nil {
		return 0
	}
	event := voice.Owner
	definition := game2AudioDef(event.Definition)
	if definition == nil {
		return 0
	}
	nextBuffer := game2AudioNext451CF0(event)
	if definition.word(audioDefMaxSampleDelayWord) < audioEventBufferDelayBoundaryMillis {
		voice.Buffer = nextBuffer
		if nextBuffer != nil {
			game2AudioVoicePlay(voice)
		}
		return 0
	}
	voice.Buffer = nil
	if definition.word(audioDefPlaybackFlagsWord)&sound.EventUseSampleDelay == 0 || nextBuffer != nil || event.ShuffleRemaining != 0 {
		delay := game2AudioRandom(int32(definition.word(audioDefMinSampleDelayWord)), int32(definition.word(audioDefMaxSampleDelayWord)), 706)
		if delay < audioEventBufferDelayBoundaryMillis {
			voice.Buffer = nextBuffer
			if nextBuffer != nil {
				game2AudioVoicePlay(voice)
			}
			return 0
		}
		event.RefillDelayMillis = uint32(delay)
		event.PendingBuffer = nextBuffer
	}
	return 0
}
