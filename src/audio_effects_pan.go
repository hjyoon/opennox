package opennox

import (
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/timer"
)

// GAME.EXE 0043F060 converts the current event pan to the sample's 0..127 scale.
func nativeAudioSamplePan(pan uint32) int {
	return int(127 * pan >> 14)
}

// The caller receives the voice that accepted the buffer. GAME.EXE 00452580
// likewise records the handle returned by 00452810 on the event.
func (s *nativeAudioEffectsState) playSamplePannedLocked(id sound.ID, def *nativeSoundDef, sample string, requestedVolume, pan, priority, pitch int) ail.Sample {
	entry := s.bank.lookupSample_486A10(sample)
	if entry == nil || len(entry.data) == 0 {
		if audioEffectsDebug {
			audioEffectsLog.Printf("sound %s references missing sample %q", id, sample)
		}
		return 0
	}
	if entry.formatFlags&sound.BankFormatADPCM == 0 || entry.adpcmBlockSize == 0 {
		if audioEffectsDebug {
			audioEffectsLog.Printf("sound %s sample %q is not supported ADPCM", id, sample)
		}
		return 0
	}

	voice := s.selectVoiceLocked(priority)
	if voice == 0 || !s.submitAudioSampleLocked(voice, id, def, entry, requestedVolume, pan, priority, pitch) {
		return 0
	}
	return voice
}

func (s *nativeAudioEffectsState) submitAudioSampleLocked(voice ail.Sample, id sound.ID, def *nativeSoundDef, entry *nativeAudioBankEntry, requestedVolume, pan, priority, pitch int) bool {
	s.resetAudioVoiceLocked(voice, priority, false)
	return s.submitPreparedAudioSampleLocked(voice, id, entry, nativeAudioEventGain_452F10(requestedVolume, def.volume), sound.EventPan_452FA0(pan), pitch)
}

func (s *nativeAudioEffectsState) resetAudioVoiceLocked(voice ail.Sample, priority int, reserved bool) {
	e2eObserveShopAudioVoiceReuseLocked(s, voice)
	e2eObserveDoorAudioVoiceReuseLocked(s, voice)
	voice.RegisterEOBCallback(nil)
	voice.Init()
	if s.voiceMix == nil {
		s.voiceMix = make(map[ail.Sample]nativeAudioVoiceMix, len(s.voices))
	}
	s.voiceMix[voice] = nativeAudioVoiceMix{
		priority: int32(priority), reserved: reserved,
		mixedGain: VolumeMax << 16, // Sample.Init restores unity gain.
		samplePan: 63,              // Sample.Init centers the voice.
	}
}

func (s *nativeAudioEffectsState) submitPreparedAudioSampleLocked(voice ail.Sample, id sound.ID, entry *nativeAudioBankEntry, gain, pan uint32, pitch int) bool {
	rate := s.configureAudioVoiceLocked(voice, entry, gain, pan, pitch)
	ready := voice.BufferReady()
	if ready < 0 {
		return false
	}
	voice.LoadBuffer(uint32(ready), entry.data)
	if audioEffectsDebug {
		audioEffectsLog.Printf("playing %s via %s (%d bytes, %d Hz)", id, entry.name, len(entry.data), rate)
	}
	return true
}

func (s *nativeAudioEffectsState) configureAudioVoiceLocked(voice ail.Sample, entry *nativeAudioBankEntry, gain, pan uint32, pitch int) int {
	format := int32(ail.SampleFormatMonoADPCM)
	if entry.formatFlags&sound.BankFormatStereo != 0 {
		format = ail.SampleFormatStereoADPCM
	}
	voice.SetType(format, 0)
	voice.SetADPCMBlockSize(entry.adpcmBlockSize)
	rate := int(max(1, uint64(entry.sampleRate)*uint64(pitch)/100))
	voice.SetPlaybackRate(rate)
	s.applyAudioEventMixLocked(voice, gain, pan)
	return rate
}

func (s *nativeAudioEffectsState) applyAudioEventMixLocked(voice ail.Sample, gain, pan uint32) {
	fx := (*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C())
	fx.Update()
	s.setAudioVoicePanLocked(voice, pan)
	voice.SetUserData(gain)
	s.setAudioVoiceGainLocked(voice, gain, fx.Timers[0].Current>>16)
}

func (s *nativeAudioEffectsState) setAudioVoicePanLocked(voice ail.Sample, pan uint32) {
	samplePan := nativeAudioSamplePan(pan)
	if mix, ok := s.voiceMix[voice]; ok {
		if mix.samplePan == samplePan {
			return
		}
		mix.samplePan = samplePan
		s.voiceMix[voice] = mix
	}
	voice.SetPan(samplePan)
}

func nativeAudioEventGain_452F10(requestedVolume int, definitionVolume uint32) uint32 {
	return uint32((uint64(163*requestedVolume) * uint64(definitionVolume)) >> 14)
}

// GAME.EXE 00451ADA–00451B26 adjusts the context gain using every
// retained event's definition volume, including events waiting to play.
func (s *nativeAudioEffectsState) updateAudioEventMasterVolumeLocked() {
	var load uint32
	for _, event := range s.events {
		if event.phase != audioEventFinished {
			load += 33 * s.defs[event.id].volume >> 14
		}
	}
	target := uint32(VolumeMax)
	if load > 100 {
		target = 100 * VolumeMax / load
	}
	master := &s.eventMasterVolume
	if master.MaxTickDelta == 0 {
		master.Init(VolumeMax)
	}
	master.SetInterp(target)
	master.Update()
}

func (s *nativeAudioEffectsState) mixedAudioEventGainLocked(eventGain, effectsGain uint32) uint32 {
	// GAME.EXE 004BD840 composes the FX group and then the event master,
	// truncating to the integer gain after each mix at 00486570.
	mixed := eventGain * effectsGain / VolumeMax
	if s.eventMasterVolume.MaxTickDelta != 0 {
		mixed = mixed * (s.eventMasterVolume.Current >> 16) / VolumeMax
	}
	return mixed
}

func (s *nativeAudioEffectsState) setAudioVoiceGainLocked(voice ail.Sample, eventGain, effectsGain uint32) {
	mixed := s.mixedAudioEventGainLocked(eventGain, effectsGain)
	if mix, ok := s.voiceMix[voice]; ok {
		current := mixed << 16
		if mix.mixedGain == current {
			return
		}
		mix.mixedGain = current
		s.voiceMix[voice] = mix
	}
	voice.SetVolume(int(min(127, 127*mixed>>14)))
}
