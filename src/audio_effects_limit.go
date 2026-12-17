package opennox

import (
	"slices"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
)

type nativeAudioEventPhase uint8

const (
	audioEventAwaitingVoice nativeAudioEventPhase = iota
	audioEventReady
	audioEventWaiting
	audioEventPlaying
	audioEventFinished
)

// Retain event identity outside Sample.UserData, which the live FX mixer needs
// as a uint32 gain.
type nativeAudioEffectEvent struct {
	id           sound.ID
	bank         *nativeAudioBank
	volume       uint32
	pan          uint32 // High word of the event's pan timer, 0..16384.
	voices       []ail.Sample
	sequence     *nativeAudioSequence
	ambientOwner *client.Drawable
	ambientMix   *nativeAmbientMix
	phase        nativeAudioEventPhase
	nextRanked   *nativeAudioEffectEvent
}

func (s *nativeAudioEffectsState) hasPlayableEventSamplesLocked(samples []string) bool {
	for _, name := range samples {
		if s.playableAudioSampleLocked(name) != nil {
			return true
		}
	}
	return false
}

func (s *nativeAudioEffectsState) playableAudioSampleLocked(name string) *nativeAudioBankEntry {
	entry := s.bank.lookupSample_486A10(name)
	if entry != nil && (entry.playable() || s.bank.waveDirectory != "") {
		return entry
	}
	return nil
}

func (s *nativeAudioEffectsState) acquireAudioEventSampleLocked(name string) *nativeAudioBankEntry {
	entry := s.bank.acquireSample_4BD470(s.playableAudioSampleLocked(name))
	if entry.playable() {
		return entry
	}
	if entry != nil {
		entry.releaseSample_4BD660()
	}
	return nil
}

func (s *nativeAudioEffectsState) pruneAudioEventsLocked() {
	active := s.events[:0]
	for _, event := range s.events {
		if event.bank != s.bank {
			event.sequence.releaseBatch_451F90()
			s.detachAmbientOwnerLocked(event)
			continue // A closed/reopened driver must not retain the old bank.
		}
		voices := event.voices[:0]
		for _, voice := range event.voices {
			if slices.Contains(s.voices, voice) {
				voices = append(voices, voice)
			}
		}
		event.voices = voices
		if event.phase != audioEventFinished && (len(voices) != 0 || event.phase == audioEventAwaitingVoice) {
			active = append(active, event)
		} else {
			event.sequence.releaseBatch_451F90()
			s.detachAmbientOwnerLocked(event)
		}
	}
	clear(s.events[len(active):])
	s.events = active
}

// GAME.EXE 00451A5F rebuilds the per-definition ranks in allocation order.
// The tail is stopped as soon as each definition exceeds its limit.
func (s *nativeAudioEffectsState) enforceAudioEventLimitsLocked() {
	var heads [nativeSoundDefCount]*nativeAudioEffectEvent
	var sizes [nativeSoundDefCount]uint8
	for _, event := range s.events {
		def := &s.defs[event.id]
		if def.maxConcurrentEvents == 0 || event.phase == audioEventFinished {
			continue
		}
		link := &heads[event.id]
		for *link != nil && !sound.EventRanksBefore_451BE0(event.volume, (*link).volume,
			def.volume, uint32(def.playbackFlags), (*link).phase == audioEventAwaitingVoice) {
			link = &(*link).nextRanked
		}
		event.nextRanked, *link = *link, event
		if sizes[event.id] >= def.maxConcurrentEvents {
			for (*link).nextRanked != nil {
				link = &(*link).nextRanked
			}
			s.finishAudioEventLocked(*link, true)
			*link = nil
		} else {
			sizes[event.id]++
		}
	}
	for _, event := range s.events {
		event.nextRanked = nil
	}
}

func (s *nativeAudioEffectsState) removeAudioEventLocked(index int) {
	s.finishAudioEventLocked(s.events[index], true)
	copy(s.events[index:], s.events[index+1:])
	s.events[len(s.events)-1] = nil
	s.events = s.events[:len(s.events)-1]
}

func (s *nativeAudioEffectsState) finishAudioEventLocked(event *nativeAudioEffectEvent, stop bool) {
	for _, voice := range event.voices {
		if stop {
			e2eObserveShopAudioVoiceReuseLocked(s, voice)
			e2eObserveDoorAudioVoiceReuseLocked(s, voice)
			voice.Init()
		} else {
			voice.RegisterEOBCallback(nil)
			voice.RegisterEOSCallback(nil)
		}
		delete(s.voiceMix, voice)
	}
	event.voices = event.voices[:0]
	event.phase = audioEventFinished
	event.sequence.releaseBatch_451F90()
	s.detachAmbientOwnerLocked(event)
}

func (s *nativeAudioEffectsState) detachAmbientOwnerLocked(event *nativeAudioEffectEvent) {
	if event.ambientOwner != nil && s.ambient[event.ambientOwner] == event {
		delete(s.ambient, event.ambientOwner)
	}
}

func (s *nativeAudioEffectsState) appendAudioEventLocked(event *nativeAudioEffectEvent) {
	s.events = append(s.events, event)
}

func (s *nativeAudioEffectsState) trackAudioEventVoiceLocked(event *nativeAudioEffectEvent, voice ail.Sample) {
	remove := func(voices []ail.Sample) []ail.Sample {
		kept := voices[:0]
		for _, old := range voices {
			if old != voice {
				kept = append(kept, old)
			}
		}
		return kept
	}
	for _, old := range s.events {
		if old == event || len(old.voices) == 0 {
			continue
		}
		old.voices = remove(old.voices) // Global voice-pool stealing.
		if len(old.voices) == 0 {
			s.finishAudioEventLocked(old, false)
		}
	}
	event.voices = append(remove(event.voices), voice)
}
