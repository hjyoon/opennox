package opennox

import (
	"slices"
	"strings"
	"testing"

	"github.com/opennox/libs/prand"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func TestNativeAmbientSampleOrder_451CF0_451E80(t *testing.T) {
	oldServer := noxServer
	world := &server.Server{}
	noxServer = &Server{Server: world}
	t.Cleanup(func() { noxServer = oldServer })

	// Run two permutations with the cosmetic cursor at the last entry of
	// GAME.EXE's table. Buffered batches use 00451CF0; delayed batches use
	// 00451E80. The original cursor also advances for a one-entry draw.
	for _, tc := range []struct {
		name       string
		samples    string
		delayed    bool
		random     bool
		order      []int
		randCursor int
	}{
		{"BirdAmbient1", "abird01a abird01b abird01c abird01d abird01e abird01f abird01g", true, true, []int{3, 4, 0, 5, 6, 1, 2, 6, 0, 2, 5, 4, 3, 1}, 13},
		{"LoopAmbienceCastle", "atown2a atown2b atown2c atown2d", false, true, []int{2, 3, 0, 1, 0, 3, 2, 1}, 7},
		{"ordered with delay", "a b c", true, false, []int{0, 1, 2, 0, 1, 2}, 4095},
		{"single sample", "a", false, true, []int{0, 0}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world.Rand.Other = prand.New(4095)
			bank := &nativeAudioBank{entries: make(map[string]*nativeAudioBankEntry)}
			state := &nativeAudioEffectsState{bank: bank}
			def := defaultNativeSoundDef()
			def.sampleIDs = strings.Fields(tc.samples)
			def.playbackFlags = sound.EventPlaySampleSequence | sound.EventRepeatSequence
			if tc.delayed {
				def.delayMin, def.delayMax = 33, 33
			}
			if tc.random {
				def.playbackFlags |= sound.EventRandomSampleOrder
			}
			for _, name := range def.sampleIDs {
				bank.entries[name] = &nativeAudioBankEntry{
					name: name, formatFlags: sound.BankFormatADPCM, adpcmBlockSize: 256, data: make([]byte, 256),
				}
			}
			seq := &nativeAudioSequence{def: def}
			if !tc.delayed {
				state.loadAudioSequenceBatchLocked(seq)
				seq.remaining = append(seq.remaining, seq.batch...)
			}
			got := make([]int, 0, len(tc.order))
			for range tc.order {
				var entry *nativeAudioBankEntry
				if tc.delayed {
					state.loadAudioSequenceBatchLocked(seq)
					entry = seq.batch[0]
				} else {
					entry = state.nextAudioSequenceBufferLocked(seq)
				}
				if entry == nil {
					t.Fatal("sample sequence stopped before its second cycle")
				}
				got = append(got, slices.Index(def.sampleIDs, entry.name))
			}
			if !slices.Equal(got, tc.order) || world.Rand.Other.Index() != tc.randCursor {
				t.Fatalf("order %v, cursor %d; want %v, %d", got, world.Rand.Other.Index(), tc.order, tc.randCursor)
			}
		})
	}
}
