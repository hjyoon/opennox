package opennox

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
)

// Retain event identity outside Sample.UserData, which the live FX mixer needs
// as a uint32 gain.
type nativeAudioEffectEvent struct {
	id           sound.ID
	bank         *nativeAudioBank
	volume       uint32
	voices       []ail.Sample
	sequence     *nativeAudioSequence
	ambientOwner *client.Drawable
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
	if entry != nil && len(entry.data) != 0 && entry.formatFlags&sound.BankFormatADPCM != 0 && entry.adpcmBlockSize != 0 {
		return entry
	}
	return nil
}

func (s *nativeAudioEffectsState) pruneAudioEventsLocked() {
	current := make(map[ail.Sample]bool, len(s.voices))
	for _, voice := range s.voices {
		current[voice] = true
	}
	active := s.events[:0]
	for _, event := range s.events {
		if event.bank != s.bank {
			s.detachAmbientOwnerLocked(event)
			continue // A closed/reopened driver must not retain the old bank.
		}
		voices := event.voices[:0]
		for _, voice := range event.voices {
			if current[voice] && (event.sequence != nil || voice.Status() == 4) {
				voices = append(voices, voice)
			}
		}
		event.voices = voices
		if len(voices) != 0 {
			active = append(active, event)
		} else {
			s.detachAmbientOwnerLocked(event)
		}
	}
	clear(s.events[len(active):])
	s.events = active
}

// GAME.EXE 00451BE0 orders each sound's events by relative volume. Within
// one tenth of the definition volume, it keeps the already-active event;
// behavior bit 0x10 instead prefers the new event. maxConcurrentEvents is def+56's
// maximum event count; zero means no per-sound limit, not silence.
func (s *nativeAudioEffectsState) audioEventInsertionLocked(id sound.ID, def *nativeSoundDef, volume uint32) int {
	for i, event := range s.events {
		if event.id != id {
			continue
		}
		delta := int64(event.volume) - int64(volume)
		if delta < 0 {
			delta = -delta
		}
		if delta < int64(def.volume/10) {
			if def.playbackFlags&sound.EventPreferNewAtSimilarVolume != 0 {
				return i
			}
		} else if event.volume < volume {
			return i
		}
	}
	return len(s.events)
}

func (s *nativeAudioEffectsState) admitAudioEventLocked(id sound.ID, def *nativeSoundDef, volume uint32) bool {
	if def.maxConcurrentEvents == 0 {
		return true
	}
	count, last := 0, -1
	for i, event := range s.events {
		if event.id == id {
			count++
			last = i
		}
	}
	if count < int(def.maxConcurrentEvents) {
		return true
	}
	if s.audioEventInsertionLocked(id, def, volume) > last {
		return false // Original list tail would be this new event itself.
	}
	s.removeAudioEventLocked(last)
	return true
}

func (s *nativeAudioEffectsState) removeAudioEventLocked(index int) {
	event := s.events[index]
	for _, voice := range event.voices {
		voice.Init()
		delete(s.voiceMix, voice)
	}
	s.detachAmbientOwnerLocked(event)
	copy(s.events[index:], s.events[index+1:])
	s.events[len(s.events)-1] = nil
	s.events = s.events[:len(s.events)-1]
}

func (s *nativeAudioEffectsState) detachAmbientOwnerLocked(event *nativeAudioEffectEvent) {
	if event.ambientOwner != nil && s.ambient[event.ambientOwner] == event {
		delete(s.ambient, event.ambientOwner)
	}
}

func (s *nativeAudioEffectsState) insertAudioEventLocked(event *nativeAudioEffectEvent, def *nativeSoundDef) {
	index := s.audioEventInsertionLocked(event.id, def, event.volume)
	s.events = append(s.events, nil)
	copy(s.events[index+1:], s.events[index:])
	s.events[index] = event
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
		old.voices = remove(old.voices) // Global voice-pool stealing.
		if len(old.voices) == 0 {
			s.detachAmbientOwnerLocked(old)
		}
	}
	event.voices = append(remove(event.voices), voice)
}
