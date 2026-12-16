package server

import (
	"testing"
	"time"

	"github.com/opennox/libs/platform"
)

type gameRandomSeedSource struct {
	platform.Platform
	seed int64
}

func (s gameRandomSeedSource) TimeSeed() int64 { return s.seed }

func TestGameRandomReset415F70SeedsBothCursors(t *testing.T) {
	for _, tc := range []struct {
		seconds int64
		index   int
	}{
		{0, 0},
		{4095, 4095},
		{4096, 0},
		{1700000123, 379},
		{1797434078, 2782},
	} {
		var random serverRandom
		random.init(gameRandomSeedSource{seed: tc.seconds})
		random.Logic.Reset(17)
		random.Other.Reset(31)
		random.Reset()
		if logic, other := random.Logic.Index(), random.Other.Index(); logic != tc.index || other != tc.index {
			t.Errorf("seed %d set cursors %d/%d, want %d", tc.seconds, logic, other, tc.index)
		}
	}
}

func TestHardwareGameRandomSeedUsesUnixSeconds(t *testing.T) {
	source := platform.New()
	before := time.Now().Unix()
	seed := source.TimeSeed()
	after := time.Now().Unix()
	if seed < before || seed > after {
		t.Fatalf("game time seed %d is outside Unix seconds [%d, %d]", seed, before, after)
	}
}
