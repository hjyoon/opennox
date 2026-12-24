package legacy

import (
	"fmt"
	"testing"
	"time"

	"github.com/opennox/libs/platform"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type questMapPoolSeedPlatform struct {
	platform.Platform
	seeds []int64
}

func TestBuildQuestMapPool4D0E00ScansThroughCapacity(t *testing.T) {
	head := (*intrusiveListNode425760)(Get_nox_common_maplist())
	oldHead, oldFiles, oldConvert := *head, *questMapFiles_748720, Nox_mapToGameFlags
	count, _ := questMapHistoryWords_4D0F60()
	oldCount, oldPlatform := *count, platform.Get()
	legacyCRTRand.Lock()
	oldSeed := legacyCRTRand.state
	legacyCRTRand.Unlock()
	t.Cleanup(func() {
		*head, *questMapFiles_748720, Nox_mapToGameFlags = oldHead, oldFiles, oldConvert
		*count = oldCount
		platform.Set(oldPlatform)
		legacyCRTRand.Lock()
		legacyCRTRand.state = oldSeed
		legacyCRTRand.Unlock()
	})
	intrusiveListClear425760(head)
	platform.Set(&questMapPoolSeedPlatform{Platform: oldPlatform})
	var visited int
	Nox_mapToGameFlags = func(mask int) noxflags.GameFlag {
		visited++
		return noxflags.GameFlag(mask)
	}
	const catalogSize = questMapHistoryLimit + 2
	for i := range catalogSize {
		item, free := alloc.New(Nox_map_list_item{})
		t.Cleanup(free)
		copy(item.Name[:], fmt.Sprintf("g_%06d", i))
		item.Available, item.MapModeFlags = 1, uint32(noxflags.GameModeQuest)
		Nox_common_maplist_add_4D0760(item)
	}
	if size := buildQuestMapPool_4D0E00(); size != questMapHistoryLimit || visited != catalogSize {
		t.Fatalf("Quest pool saved %d maps, visited %d entries", size, visited)
	}
	last := questMapHistoryEntry_748B20(questMapHistoryLimit - 1)
	if got := alloc.GoStringS(last.Name[:]); got != "g_000127.map" {
		t.Fatalf("last Quest map = %q", got)
	}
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
