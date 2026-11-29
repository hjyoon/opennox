package legacy

import (
	"github.com/opennox/libs/platform"
	"sync"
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

func mapgenRandomRange(low, high int32) int32 {
	span := int32(high - low + 1)
	// The original converts the wrapped product to unsigned for division.
	offset := uint32(span*legacyCRTNextRand()) / 0x7fff
	return min(int32(uint32(low)+offset), high)
}

func mapgenRandomCentered(center, spread int32) int32 {
	if spread == 0 {
		return center
	}
	limit := 10000 / spread
	for {
		value := mapgenRandomRange(-spread, spread)
		weight := mapgenRandomRange(0, limit)
		if weight < limit*(spread-value)/spread && weight < limit*(value+spread)/spread {
			return value + center
		}
	}
}
