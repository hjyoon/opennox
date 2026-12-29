package legacy

import (
	"sync"

	"github.com/opennox/libs/platform"
)

// GAME.EXE 0040200D consumes a uint32 CRT state and returns only bits 16..30.
// Its two live consumers are the classic generator's integer/float helpers;
// an arbitrary Go RandInt value can put prefab coordinates outside the map.
// The original state belongs to the game thread. Serialize that stream here
// without tying it to whichever OS thread executes a CGo callback.
var legacyCRTRand = struct {
	sync.Mutex
	state uint32
}{state: 1}

func legacyCRTNextRand() int32 {
	legacyCRTRand.Lock()
	legacyCRTRand.state = legacyCRTRand.state*214013 + 2531011
	v := int32((legacyCRTRand.state >> 16) & 0x7fff)
	legacyCRTRand.Unlock()
	return v
}

func legacyCRTSeedRand(seed uint32) {
	legacyCRTRand.Lock()
	legacyCRTRand.state = seed
	legacyCRTRand.Unlock()
	// Retain the existing platform hook and its exact unsigned seed forwarding.
	platform.RandSeed(int64(seed))
}

func seedMapgenRandom(seed uint32) {
	legacyCRTSeedRand(seed)
}

// These GAME.EXE entry points pass fixed seed words to srand at 00402000.
func SeedLegacyRandom_4E4DC0() { legacyCRTSeedRand(0x1429) }
func SeedLegacyRandom_4E4DD0() { legacyCRTSeedRand(0x490) }
func SeedLegacyRandom_4E5AC0() { legacyCRTSeedRand(0x13d11) }
func SeedLegacyRandom_4EED30() { legacyCRTSeedRand(0x22d6) }
func SeedLegacyRandom_4EF560() { legacyCRTSeedRand(0x22d7) }
func SeedLegacyRandom_4EF570() { legacyCRTSeedRand(0x7da) }
func SeedLegacyRandom_4F0630() { legacyCRTSeedRand(0x7db) }
func SeedLegacyRandom_4F3E20() { legacyCRTSeedRand(0x4e2a) }
func seedLegacyRandom_4F78D0() { legacyCRTSeedRand(0x4e34) }
func SeedLegacyRandom_4FB940() { legacyCRTSeedRand(0x143d) }
func SeedLegacyRandom_4FB950() { legacyCRTSeedRand(0x22ea) }
func SeedLegacyRandom_4FC560() { legacyCRTSeedRand(0x22eb) }
func SeedLegacyRandom_4FC950() { legacyCRTSeedRand(0x1446) }
func SeedLegacyRandom_4FE840() { legacyCRTSeedRand(0x1447) }

func mapgenRandomRange_526AC0(low, high int32) int32 {
	span := int32(high - low + 1)
	// The original converts the wrapped product to unsigned for division.
	offset := uint32(span*legacyCRTNextRand()) / 0x7fff
	return min(int32(uint32(low)+offset), high)
}

func mapgenRandomCentered_526B00(center, spread int32) int32 {
	if spread == 0 {
		return center
	}
	limit := 10000 / spread
	for {
		value := mapgenRandomRange_526AC0(-spread, spread)
		weight := mapgenRandomRange_526AC0(0, limit)
		if weight < limit*(spread-value)/spread && weight < limit*(value+spread)/spread {
			return value + center
		}
	}
}
