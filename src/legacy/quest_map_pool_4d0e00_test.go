package legacy

import (
	"testing"
	"time"

	"github.com/opennox/libs/platform"
)

type questMapPoolSeedPlatform struct {
	platform.Platform
	seeds []int64
}

func (p *questMapPoolSeedPlatform) RandSeed(seed int64) {
	p.seeds = append(p.seeds, seed)
}

func TestBuildQuestMapPool4D0E00SeedsLegacyCRTEvenWithNoMaps(t *testing.T) {
	head := (*intrusiveListNode425760)(Get_nox_common_maplist())
	oldHead := *head
	intrusiveListClear425760(head)
	t.Cleanup(func() { *head = oldHead })
	count, _ := questMapHistoryWords_4D0F60()
	oldCount := *count
	*count = 5
	t.Cleanup(func() { *count = oldCount })
	oldPlatform := platform.Get()
	clock := &questMapPoolSeedPlatform{Platform: oldPlatform}
	platform.Set(clock)
	t.Cleanup(func() { platform.Set(oldPlatform) })
	legacyCRTRand.Lock()
	oldSeed := legacyCRTRand.state
	legacyCRTRand.state = 0xfacefeed
	legacyCRTRand.Unlock()
	t.Cleanup(func() {
		legacyCRTRand.Lock()
		legacyCRTRand.state = oldSeed
		legacyCRTRand.Unlock()
	})

	before := time.Now().Unix()
	BuildQuestMapHistory_4D0E00()
	after := time.Now().Unix()
	if *count != 0 || len(clock.seeds) != 1 || clock.seeds[0] < before || clock.seeds[0] > after {
		t.Fatalf("empty catalog count=%d seeds=%v, want one seed in [%d, %d]", *count, clock.seeds, before, after)
	}
	legacyCRTRand.Lock()
	seed := legacyCRTRand.state
	legacyCRTRand.Unlock()
	if seed != uint32(clock.seeds[0]) {
		t.Fatalf("CRT received seed %d, want clock seed %d", seed, clock.seeds[0])
	}
}
