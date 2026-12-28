package opennox

import (
	"image"
	"math"
	"slices"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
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

type nativeAmbientMix struct {
	gain, pan timer.Timer
}

func (event *nativeAudioEffectEvent) setAmbientMixTargets(gain, pan uint32) {
	if event.ambientMix == nil {
		// GAME.EXE 0045AAF6 sets the initial gain immediately. The pan
		// written at 0045AB01 becomes current at the next frame update.
		event.ambientMix = &nativeAmbientMix{}
		event.ambientMix.gain.Init(int32(gain))
		event.ambientMix.pan.Init(VolumeMax / 2)
		event.ambientMix.pan.SetRaw(pan)
		event.pan = VolumeMax / 2
		return
	}
	// GAME.EXE 00452F50 and 00452FE0 interpolate toward a moved source.
	event.ambientMix.pan.SetInterp(pan)
	event.ambientMix.gain.SetInterp(gain)
}

func (event *nativeAudioEffectEvent) updateAmbientMix() {
	if mix := event.ambientMix; mix != nil {
		mix.gain.Update()
		mix.pan.Update()
		event.volume = mix.gain.Current >> 16
		event.pan = mix.pan.Current >> 16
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
	if volume == 0 || !def.enabled || s.bank == nil || len(s.voices) == 0 || legacy.EffectsAudioEnabled_453070() == 0 {
		s.stopAmbientOwnerLocked(source)
		return
	}
	if !*pruned {
		s.pruneAudioEventsLocked()
		*pruned = true
	}

	// The original handle at drawable PE32 +0x1F0 cached the event, serial
	// and definition. The map holds the actual owning event in Go.
	event := s.ambient[source]
	if event != nil && (event.id != id || event.bank != s.bank) {
		s.stopAmbientOwnerLocked(source)
		event = nil
	}
	if event == nil {
		if event = s.allocateAudioEventLocked_452300(id, def, int(volume), int(pan), 0); event != nil {
			if s.ambient == nil {
				s.ambient = make(map[*client.Drawable]*nativeAudioEffectEvent)
			}
			event.ambientOwner = source
			event.setAmbientMixTargets(event.volume, event.pan)
			s.ambient[source] = event
		}
		return
	}

	event.setAmbientMixTargets(nativeAudioEventGain_452F10(int(volume), def.volume), sound.EventPan_452FA0(int(pan)))
}

func (s *nativeAudioEffectsState) stopAmbientOwnerLocked(source *client.Drawable) {
	if event := s.ambient[source]; event != nil {
		if index := slices.Index(s.events, event); index >= 0 {
			s.removeAudioEventLocked(index)
		}
		delete(s.ambient, source)
	}
}
