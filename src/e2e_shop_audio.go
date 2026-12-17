//go:build !server

package opennox

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
)

type e2eShopAudioRecord struct {
	voice             ail.Sample
	playback          *ail.SamplePlayback
	gain              float32
	queued, processed uint64
	finished          bool
	completed         bool
	awaitingBuffers   bool
}

type e2eShopAudioProbeState struct {
	records []*e2eShopAudioRecord
	failure string
	id      sound.ID
	mode    int
}

var e2eShopAudioProbe *e2eShopAudioProbeState

// This probe reads the voice's contribution to the hardware queue. It works on a remote client
// without a local HostUnit or server trade session.
func e2eObserveShopAudioPacket(op netmsg.Op, id sound.ID, volume, pan int, voice ail.Sample) {
	probe := e2eShopAudioProbe
	if probe == nil || id != probe.id {
		return
	}
	if op != netmsg.MSG_AUDIO_PLAYER_EVENT || voice == 0 || volume <= 0 {
		probe.failure = fmt.Sprintf("shop audio packet=%s submitted=%t volume=%d", op, voice != 0, volume)
		return
	}
	nativeAudioFX.mu.Lock()
	defer nativeAudioFX.mu.Unlock()
	def := &nativeAudioFX.defs[id]
	owned := false
	for _, event := range nativeAudioFX.events {
		if event.id == id {
			for _, candidate := range event.voices {
				owned = owned || candidate == voice
			}
		}
	}
	if id == sound.SoundTreasurePickup {
		if nativeAudioFX.bank == nil || len(nativeAudioFX.voices) == 0 || len(def.sampleIDs) == 0 {
			probe.failure = "trade coin audio requires the stock effect bank and native voices"
			return
		}
		playback := voice.MixedPlayback()
		if !owned || playback == nil {
			probe.failure = "trade coin effect has no owned mixer voice"
			return
		}
		left, right := voice.OutputGains()
		gain := max(left, right)
		if !(gain > 0) {
			probe.failure = fmt.Sprintf("trade coin voice gain=%g", gain)
			return
		}
		probe.records = append(probe.records, &e2eShopAudioRecord{voice: voice, playback: playback, gain: gain, awaitingBuffers: true})
		e2eLog.Printf("SHOP COIN AUDIO SUBMITTED: event=%d original-id=%d opcode=%s samples=%q voice=%#x gain=%g wire-volume=%d pan=%d", len(probe.records), id, op, def.sampleIDs, voice, gain, volume, pan)
		return
	}
	if nativeAudioFX.bank == nil || len(nativeAudioFX.voices) == 0 || len(def.sampleIDs) != 1 {
		probe.failure = "shop audio requires one stock InventoryPickup sample and a real voice pool"
		return
	}
	entry := nativeAudioFX.bank.entries[strings.ToLower(def.sampleIDs[0])]
	if entry == nil || entry.adpcmBlockSize == 0 || len(entry.data) == 0 || len(entry.data)%int(entry.adpcmBlockSize) != 0 {
		probe.failure = "invalid stock InventoryPickup ADPCM metadata"
		return
	}
	blocks := len(entry.data) / int(entry.adpcmBlockSize)
	if blocks != 4 || entry.name != "otrapclk" {
		probe.failure = fmt.Sprintf("unexpected stock InventoryPickup sample=%q blocks=%d", entry.name, blocks)
		return
	}
	playback := voice.MixedPlayback()
	if !owned || playback == nil {
		probe.failure = "submitted shop click has no owned mixer voice"
		return
	}
	left, right := voice.OutputGains()
	gain := max(left, right)
	if !(gain > 0) {
		probe.failure = fmt.Sprintf("shop click source gain=%g", gain)
		return
	}
	record := &e2eShopAudioRecord{voice: voice, playback: playback, gain: gain}
	probe.records = append(probe.records, record)
	e2eLog.Printf("SHOP AUDIO SUBMITTED: event=%d opcode=%s sample=%s bytes=%d block=%d expected=%d voice=%#x gain=%g wire-volume=%d pan=%d", len(probe.records), op, entry.name, len(entry.data), entry.adpcmBlockSize, blocks, voice, gain, volume, pan)
}

func e2eObserveShopAudioRecord(record *e2eShopAudioRecord) {
	if record.completed {
		return
	}
	record.queued, record.processed, record.finished = record.playback.Progress()
	if record.awaitingBuffers {
		if record.queued > 0 {
			record.completed = true
			e2eLog.Printf("SHOP COIN AUDIO BUFFERS: voice=%#x queued-frames=%d processed-frames=%d gain=%g", record.voice, record.queued, record.processed, record.gain)
		}
		return
	}
	if record.finished && record.queued > 0 && record.queued == record.processed {
		record.completed = true
		e2eLog.Printf("SHOP AUDIO DRAINED: voice=%#x queued-frames=%d processed-frames=%d gain=%g", record.voice, record.queued, record.processed, record.gain)
	}
}

// Called with the FX mutex held, immediately before the chosen voice can be
// reinitialized. The previous generation can still be draining on the mixer.
func e2eObserveShopAudioVoiceReuseLocked(state *nativeAudioEffectsState, voice ail.Sample) {
	probe := e2eShopAudioProbe
	if probe == nil || state != &nativeAudioFX {
		return
	}
	for _, record := range probe.records {
		if record.voice != voice || record.completed {
			continue
		}
		e2eObserveShopAudioRecord(record)
		if !record.completed && !record.finished {
			probe.failure = fmt.Sprintf("shop sound voice reused before input ended: queued=%d processed=%d", record.queued, record.processed)
		}
	}
}

func (sc *e2eScenario) CheckShopAudio(mode, count int, effect, name string) {
	if mode == 0 || mode == 2 {
		sc.add(0, name, func() {
			if mode == 2 && e2eShopAudioProbe != nil {
				if e2eShopAudioProbe.failure != "" {
					e2eError(fmt.Errorf("previous shop audio probe failed: %s", e2eShopAudioProbe.failure))
					return
				}
				for _, record := range e2eShopAudioProbe.records {
					if !record.completed {
						e2eError(fmt.Errorf("previous shop audio has not finished"))
						return
					}
				}
				e2eShopAudioProbe = nil
			}
			if os.Getenv("NOX_E2E_AUDIO") != "openal" || digitalAudioDriver_69BAC4 == 0 || !nox_client_isConnected() || e2eShopAudioProbe != nil {
				e2eError(fmt.Errorf("shop audio audit requires one connected client and real OpenAL"))
				return
			}
			id := sound.SoundInventoryPickup
			if mode == 2 || effect == sound.SoundTreasurePickup.String() {
				id = sound.SoundTreasurePickup
				e2eLog.Printf("SHOP COIN AUDIO ARMED: original-id=307 real stock effect and native source submission")
				if noxServer != nil {
					e2eLog.Printf("SHOP AUDIO DESCRIPTORS: TreasurePickup=%d InventoryPickup=%d", noxServer.Audio.SampleReferenceCount_501940(sound.SoundTreasurePickup), noxServer.Audio.SampleReferenceCount_501940(sound.SoundInventoryPickup))
				}
			} else {
				if effect != "" && effect != id.String() {
					e2eError(fmt.Errorf("unknown shop audio effect %q", effect))
					return
				}
				e2eLog.Printf("SHOP AUDIO ARMED: real stock InventoryPickup source gain and complete hardware drain")
			}
			e2eShopAudioProbe = &e2eShopAudioProbeState{id: id, mode: mode}
		})
		return
	}
	if mode != 1 && mode != 3 || count < 1 {
		sc.add(0, name, func() { e2eError(fmt.Errorf("invalid shop audio mode/count: %d/%d", mode, count)) })
		return
	}
	sc.addWhen(0, name, 10*time.Second, func() bool {
		probe := e2eShopAudioProbe
		if probe == nil {
			e2eError(fmt.Errorf("shop audio probe was not armed"))
			return false
		}
		if mode != probe.mode+1 {
			e2eError(fmt.Errorf("shop audio verification mode does not match its armed probe"))
			return false
		}
		nativeAudioFX.mu.Lock()
		for _, record := range probe.records {
			e2eObserveShopAudioRecord(record)
		}
		nativeAudioFX.mu.Unlock()
		if probe.failure != "" {
			e2eError(fmt.Errorf("%s", probe.failure))
			return false
		}
		if len(probe.records) > count {
			e2eError(fmt.Errorf("shop audio event count=%d, expected=%d", len(probe.records), count))
			return false
		}
		if len(probe.records) != count {
			return false
		}
		for _, record := range probe.records {
			if !record.completed {
				return false
			}
		}
		return true
	}, func() {
		if e2eShopAudioProbe.id == sound.SoundTreasurePickup {
			e2eLog.Printf("SHOP COIN AUDIO VERIFIED: events=%d original-id=307 all-client-submitted=true all-positive-gain=true all-native-buffers-queued=true", count)
		} else {
			e2eLog.Printf("SHOP AUDIO VERIFIED: events=%d all-positive-gain=true all-mixed-frames-consumed=true", count)
		}
		if mode == 1 {
			e2eShopAudioProbe = nil
		}
	})
}
