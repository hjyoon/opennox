package opennox

import (
	"image"
	"math"
	"strings"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/timer"
)

func init() {
	legacy.UpdateDrawableAudioLoop45A9B0 = func(source, listener *client.Drawable) {
		if source == nil {
			return
		}
		if listener == nil || noxClient == nil || noxClient.Viewport() == nil {
			nativeAudioFX.stopDrawableLoop(source)
			return
		}
		vp := noxClient.Viewport()
		nativeAudioFX.updateDrawableLoop(source, listener, vp.Screen.Min.X, vp.World.Min.X, nox_win_width)
	}
}

// ambientParameters45A9B0 calculates volume and pan as at GAME.EXE PE32 file
// offset 0x05A9B0. The squared distance wraps to a DWORD before FSQRT, and a
// negative square produces INT64_MIN on conversion, whose low DWORD is zero.
func ambientParameters45A9B0(
	source, listener image.Point,
	objectFlags, extendedStatus uint32,
	viewportScreenLeft, viewportWorldLeft, displayWidth, audibleRadius int32,
) (volumePercent, stereoPan int32) {
	const ambientMuteStatusMask = 0x0C // GAME.EXE 0045A9FD tests drawable PE32 +0x118.
	if !object.Flags(objectFlags).Has(object.FlagEnabled) || extendedStatus&ambientMuteStatusMask != 0 {
		return
	}
	dx, dy := int32(listener.X)-int32(source.X), int32(listener.Y)-int32(source.Y)
	if dx >= audibleRadius || dy >= audibleRadius || audibleRadius <= 0 {
		return
	}
	distanceSquared := dx*dx + dy*dy + 1
	distance := int32(0)
	if distanceSquared >= 0 {
		distance = int32(math.Sqrt(float64(distanceSquared)))
	}
	if distance >= audibleRadius {
		return
	}
	volumePercent = 100 * (audibleRadius - distance) / audibleRadius
	if volumePercent < 0 {
		volumePercent = 0
	} else if volumePercent > 100 {
		volumePercent = 100
	}
	if halfWidth := displayWidth / 2; halfWidth != 0 {
		stereoPan = 50 * (int32(source.X) - viewportWorldLeft - viewportScreenLeft) / halfWidth
	}
	return
}

// Each nativeAmbientLoop owns playback for one drawable in the Go mixer. The
// original handle at drawable PE32 +0x1F0 cached the event, serial, and sound
// definition. Playback uses the shared FX voice pool and is detached before
// drawable memory reuse.
type nativeAmbientLoop struct {
	id          sound.ID
	bank        *nativeAudioBank
	event       *nativeAudioEffectEvent
	remaining   []string
	cycles      uint32
	until       uint64
	volume, pan int
	exhausted   bool
	format      *nativeAudioBankEntry
}

func (s *nativeAudioEffectsState) ambientDelayLocked(def *nativeSoundDef) uint64 {
	if def.playbackFlags&sound.EventUseSampleDelay == 0 {
		return 0
	}
	delay := def.delayMin
	if def.delayMax > delay {
		delay += uint32(s.randomAudioIndexLocked(int(uint64(def.delayMax) - uint64(delay) + 1)))
	}
	if delay <= 33 {
		return 0
	}
	return uint64(delay)
}

func (s *nativeAudioEffectsState) nextAmbientSampleLocked(loop *nativeAmbientLoop, def *nativeSoundDef) *nativeAudioBankEntry {
	if len(loop.remaining) == 0 {
		if loop.cycles != 0 && (def.playbackFlags&sound.EventRepeatSequence == 0 || def.maxLoopCycles != 0 && loop.cycles >= uint32(def.maxLoopCycles)) {
			loop.exhausted = true
			return nil
		}
		loop.remaining = append(loop.remaining[:0], def.sampleIDs...)
		if def.playbackFlags&sound.EventPlaySampleSequence == 0 && len(loop.remaining) > 1 {
			pick := 0
			if def.playbackFlags&sound.EventRandomSampleOrder != 0 {
				pick = s.randomAudioIndexLocked(len(loop.remaining))
			}
			loop.remaining = []string{loop.remaining[pick]}
		}
		loop.cycles++
	}
	for len(loop.remaining) != 0 {
		pick := 0
		if def.playbackFlags&sound.EventRandomSampleOrder != 0 {
			pick = s.randomAudioIndexLocked(len(loop.remaining))
		}
		name := loop.remaining[pick]
		loop.remaining = append(loop.remaining[:pick], loop.remaining[pick+1:]...)
		entry := s.bank.entries[strings.ToLower(name)]
		if entry != nil && len(entry.data) != 0 && entry.formatFlags&sound.BankFormatADPCM != 0 && entry.adpcmBlockSize != 0 {
			return entry
		}
	}
	return nil
}

func (s *nativeAudioEffectsState) stopAmbientEventLocked(loop *nativeAmbientLoop) {
	if loop.event == nil {
		return
	}
	for i, e := range s.events {
		if e == loop.event {
			for _, voice := range e.voices {
				voice.Init()
			}
			copy(s.events[i:], s.events[i+1:])
			s.events[len(s.events)-1] = nil
			s.events = s.events[:len(s.events)-1]
			break
		}
	}
	loop.event = nil
}

func (s *nativeAudioEffectsState) stopDrawableLoop(source *client.Drawable) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopAmbientOwnerLocked(source)
}

func (s *nativeAudioEffectsState) updateDrawableLoop(source, listener *client.Drawable, viewportScreenLeft, viewportWorldLeft, displayWidth int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pruned := false
	s.updateDrawableLoopLocked(source, listener, viewportScreenLeft, viewportWorldLeft, displayWidth, &pruned)
}

func (s *nativeAudioEffectsState) updateDrawableLoops(firstSource, listener *client.Drawable, vp *noxrender.Viewport, displayWidth int) {
	if firstSource == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	pruned := false
	for source := firstSource; source != nil; source = source.NextAmbientLoopDrawable {
		if source.AmbientLoopSoundID == 0 {
			continue
		}
		if listener == nil || vp == nil {
			s.stopAmbientOwnerLocked(source)
			continue
		}
		s.updateDrawableLoopLocked(source, listener, vp.Screen.Min.X, vp.World.Min.X, displayWidth, &pruned)
	}
}

func (s *nativeAudioEffectsState) updateDrawableLoopLocked(source, listener *client.Drawable, viewportScreenLeft, viewportWorldLeft, displayWidth int, pruned *bool) {
	id := sound.ID(source.AmbientLoopSoundID)
	if int(id) <= 0 || int(id) >= len(s.defs) {
		s.stopAmbientOwnerLocked(source)
		return
	}
	def := &s.defs[id]
	volume, pan := ambientParameters45A9B0(
		source.WorldPosition, listener.WorldPosition,
		uint32(source.ObjFlags), source.XStatusFlags,
		int32(viewportScreenLeft), int32(viewportWorldLeft), int32(displayWidth), int32(def.audibleRadius),
	)
	if volume == 0 || !def.enabled || s.bank == nil || len(s.voices) == 0 || legacy.EffectsAudioEnabled_453070() == 0 || !s.hasPlayableEventSamplesLocked(def.sampleIDs) {
		s.stopAmbientOwnerLocked(source)
		return
	}
	loop := s.ambient[source]
	if loop != nil && (loop.id != id || loop.bank != s.bank) {
		s.stopAmbientOwnerLocked(source)
		loop = nil
	}
	if loop == nil {
		loop = &nativeAmbientLoop{id: id, bank: s.bank, until: timer.PlatformTicks() + s.ambientDelayLocked(def)}
		if s.ambient == nil {
			s.ambient = make(map[*client.Drawable]*nativeAmbientLoop)
		}
		s.ambient[source] = loop
	}
	loop.volume, loop.pan = int(volume), int(pan)
	// Refresh playback once for the audible emitters in this update.
	if !*pruned {
		s.pruneAudioEventsLocked()
		*pruned = true
	}
	s.serviceAmbientLoopLocked(loop, def)
}

func (s *nativeAudioEffectsState) stopAmbientOwnerLocked(source *client.Drawable) {
	if loop := s.ambient[source]; loop != nil {
		s.stopAmbientEventLocked(loop)
		delete(s.ambient, source)
	}
}

func (s *nativeAudioEffectsState) serviceAmbientLoopsLocked() {
	s.pruneAudioEventsLocked()
	for source, loop := range s.ambient {
		if loop.bank != s.bank || legacy.EffectsAudioEnabled_453070() == 0 {
			s.stopAmbientOwnerLocked(source)
			continue
		}
		s.serviceAmbientLoopLocked(loop, &s.defs[loop.id])
	}
}

func (s *nativeAudioEffectsState) serviceAmbientLoopLocked(loop *nativeAmbientLoop, def *nativeSoundDef) {
	gain := uint32(uint64(163*loop.volume) * uint64(def.volume) >> 14)
	if loop.event != nil {
		event := loop.event
		owned := false
		for _, current := range s.events {
			if current == event {
				owned = true
				break
			}
		}
		if !owned {
			event.voices = nil
		}
		if len(event.voices) != 0 {
			event.volume = gain
			for _, voice := range event.voices {
				voice.SetUserData(gain)
				voice.SetPan(nativeAudioSamplePan(loop.pan))
				setNativeAudioVoiceVolume(voice, gain)
				// Continuous sequences feed the second AIL buffer ahead of completion;
				// a moving emitter changes gain/pan without restarting either buffer.
				if def.playbackFlags&sound.EventUseSampleDelay == 0 && !loop.exhausted {
					if ready := voice.BufferReady(); ready >= 0 && ready < 2 {
						entry := s.nextAmbientSampleLocked(loop, def)
						if entry != nil {
							if entry.sampleRate == loop.format.sampleRate && entry.formatFlags&sound.BankFormatStereo == loop.format.formatFlags&sound.BankFormatStereo && entry.adpcmBlockSize == loop.format.adpcmBlockSize {
								voice.LoadBuffer(uint32(ready), entry.data)
							} else {
								loop.remaining = append([]string{entry.name}, loop.remaining...)
							}
						}
					}
				}
			}
			return
		}
		// A completed or stolen voice is no longer owned by this emitter.
		loop.event = nil
		loop.until = timer.PlatformTicks() + s.ambientDelayLocked(def)
	}
	if loop.exhausted || timer.PlatformTicks() < loop.until {
		return
	}
	// Apply the original per-sound limit first: a louder replacement can free
	// its old voice even when the pool is full. Other background loops yield
	// a saturated pool to active gameplay effects.
	if !s.admitAudioEventLocked(loop.id, def, gain) {
		return
	}
	idle := false
	for _, voice := range s.voices {
		if voice.Status() != 4 {
			idle = true
			break
		}
	}
	if !idle {
		return
	}
	entry := s.nextAmbientSampleLocked(loop, def)
	if entry == nil {
		return
	}
	event := &nativeAudioEffectEvent{id: loop.id, bank: s.bank, volume: gain}
	voice := s.playSamplePannedLocked(loop.id, def, entry.name, loop.volume, loop.pan, int(def.voicePriorityClass), s.playbackPitchLocked(def))
	if voice == 0 {
		return
	}
	s.trackAudioEventVoiceLocked(event, voice)
	index := s.audioEventInsertionLocked(loop.id, def, gain)
	s.events = append(s.events, nil)
	copy(s.events[index+1:], s.events[index:])
	s.events[index] = event
	loop.event, loop.format = event, entry
	s.serviceAmbientLoopLocked(loop, def)
}

func setNativeAudioVoiceVolume(voice ail.Sample, gain uint32) {
	fx := (*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C())
	mixed := uint64(gain) * uint64(fx.Timers[0].Current>>16) / VolumeMax
	volume := int(uint64(127) * mixed >> 14)
	if volume > 127 {
		volume = 127
	}
	voice.SetVolume(volume)
}
