package opennox

import (
	"slices"
	"strings"
	"testing"

	"github.com/opennox/libs/prand"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func TestNativeAudioSequenceOriginalEvent_451B4B(t *testing.T) {
	previous := noxServer
	world := &server.Server{}
	noxServer = &Server{Server: world}
	t.Cleanup(func() { noxServer = previous })

	// Two full cycles from GAME.EXE's frame start and refill (00451B4B,
	// 00452770), with stock samples and cosmetic cursor zero.
	for _, test := range []struct {
		name       string
		samples    string
		min, max   uint32
		startDelay uint64
		startIndex int
		choices    []int
		cursors    []int
		delays     []uint64
	}{
		{
			name: "BirdAmbient1", samples: "abird01a abird01b abird01c abird01d abird01e abird01f abird01g",
			min: 1000, max: 7000, startDelay: 4674, startIndex: 2,
			choices: []int{1, 0, 2, 3, 6, 4, 5, 3, 4, 6, 5, 0, 2, 1},
			cursors: []int{5, 10, 15, 20, 25, 30, 35, 40, 45, 50, 55, 60, 65, 70},
			delays:  []uint64{1372, 5174, 2642, 3444, 2939, 1820, 1569, 6425, 2928, 6022, 1095, 6055, 4892},
		},
		{
			name: "LoopAmbienceCastle", samples: "atown2a atown2b atown2c atown2d", startIndex: 1,
			choices: []int{1, 0, 3, 2, 3, 2, 0, 1}, cursors: []int{3, 4, 5, 6, 7, 8, 9, 10},
			delays: make([]uint64, 7),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			world.Rand.Other = prand.New(0)
			bank := &nativeAudioBank{entries: make(map[string]*nativeAudioBankEntry)}
			state := &nativeAudioEffectsState{bank: bank}
			def := nativeSoundDef{
				sampleIDs:     strings.Fields(test.samples),
				playbackFlags: sound.EventPlaySampleSequence | sound.EventRepeatSequence | sound.EventRandomSampleOrder,
				delayMin:      test.min,
				delayMax:      test.max,
			}
			if test.max != 0 {
				def.playbackFlags |= sound.EventUseSampleDelay
			}
			for _, name := range def.sampleIDs {
				bank.entries[name] = &nativeAudioBankEntry{name: name, formatFlags: sound.BankFormatADPCM, adpcmBlockSize: 256, data: make([]byte, 256)}
			}
			seq := &nativeAudioSequence{def: def, pitch: state.playbackPitchLocked(&def)}
			if delay := state.audioSequenceDelayLocked(&def, false); delay != test.startDelay || seq.pitch != 100 || world.Rand.Other.Index() != test.startIndex {
				t.Fatalf("first delay=%d pitch=%d cursor=%d, want %d/100/%d", delay, seq.pitch, world.Rand.Other.Index(), test.startDelay, test.startIndex)
			}
			entry := state.startAudioSequenceBatchLocked(seq)
			for i, want := range test.choices {
				if entry == nil || slices.Index(def.sampleIDs, entry.name) != want || world.Rand.Other.Index() != test.cursors[i] {
					t.Fatalf("sample %d = %v, cursor %d; want %s at %d", i, entry, world.Rand.Other.Index(), def.sampleIDs[want], test.cursors[i])
				}
				if i == len(test.delays) {
					break
				}
				next, reload, delay := state.nextAudioSequenceRefillLocked(seq)
				if delay != test.delays[i] || reload != (test.max != 0) {
					t.Fatalf("refill %d delay=%d reload=%t, want %d/%t", i, delay, reload, test.delays[i], test.max != 0)
				}
				entry = next
				if reload {
					entry = state.startAudioSequenceBatchLocked(seq)
				}
			}
		})
	}
}
