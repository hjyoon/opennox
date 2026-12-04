package legacy

import (
	"testing"

	"github.com/opennox/libs/platform"
)

type seedCapturePlatform struct {
	platform.Platform
	seeds []int64
}

func (p *seedCapturePlatform) RandSeed(seed int64) {
	p.seeds = append(p.seeds, seed)
}

func TestFixedSeedWrappersMatchGAMEEXEContract(t *testing.T) {
	legacyCRTRand.Lock()
	oldState := legacyCRTRand.state
	legacyCRTRand.Unlock()
	old := platform.Get()
	probe := &seedCapturePlatform{Platform: old}
	platform.Set(probe)
	t.Cleanup(func() {
		legacyCRTRand.Lock()
		legacyCRTRand.state = oldState
		legacyCRTRand.Unlock()
		platform.Set(old)
	})

	// Seed words are the immediates at each entry. The first two draws
	// follow the multiply, shift and mask at GAME.EXE 0040200D.
	for _, tc := range []struct {
		seed func()
		word int64
		want [2]int32
	}{
		{SeedLegacyRandom_4E4DC0, 0x1429, [2]int32{16892, 4020}},
		{SeedLegacyRandom_4E4DD0, 0x490, [2]int32{3852, 11714}},
		{SeedLegacyRandom_4E5AC0, 0x13d11, [2]int32{2958, 29885}},
		{SeedLegacyRandom_4EED30, 0x22d6, [2]int32{29161, 15607}},
		{SeedLegacyRandom_4EF560, 0x22d7, [2]int32{29164, 26356}},
		{SeedLegacyRandom_4EF570, 0x7da, [2]int32{6602, 17904}},
		{SeedLegacyRandom_4F0630, 0x7db, [2]int32{6605, 28652}},
		{SeedLegacyRandom_4F3E20, 0x4e2a, [2]int32{32614, 26947}},
		{seedLegacyRandom_4F78D0, 0x4e34, [2]int32{32647, 3359}},
		{SeedLegacyRandom_4FB940, 0x143d, [2]int32{16957, 22381}},
		{SeedLegacyRandom_4FB950, 0x22ea, [2]int32{29226, 1199}},
		{SeedLegacyRandom_4FC560, 0x22eb, [2]int32{29229, 11948}},
		{SeedLegacyRandom_4FC950, 0x1446, [2]int32{16986, 20812}},
		{SeedLegacyRandom_4FE840, 0x1447, [2]int32{16990, 31561}},
	} {
		probe.seeds = probe.seeds[:0]
		tc.seed()
		if len(probe.seeds) != 1 || probe.seeds[0] != tc.word {
			t.Errorf("seed %#x forwarded %v, want one seed of %#x", tc.word, probe.seeds, tc.word)
		}
		for i, want := range tc.want {
			if got := legacyCRTNextRand(); got != want {
				t.Errorf("seed %#x draw %d: got %d, want %d", tc.word, i, got, want)
			}
		}
	}
}
