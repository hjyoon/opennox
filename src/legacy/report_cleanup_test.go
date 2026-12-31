package legacy

import (
	"runtime"
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestReleaseSoundSetDefinitions4242C0(t *testing.T) {
	head, byName := soundSetHead, soundSetByName
	soundSetHead, soundSetByName = nil, make(map[string]*soundSetRecord)
	t.Cleanup(func() { soundSetHead, soundSetByName = head, byName })
	first, _ := alloc.Malloc(soundSetRecordSize)
	second, _ := alloc.Malloc(soundSetRecordSize)
	addSoundSetRecord("Duplicate", first)
	addSoundSetRecord("Duplicate", second)
	runtime.GC()
	if getDefaultSoundSet("Duplicate") != second || soundSetName(first) != "Duplicate" {
		t.Fatal("list and index did not retain both definitions")
	}
	for range 2 {
		releaseSoundSetDefinitions_4242C0()
		if soundSetHead != nil || len(soundSetByName) != 0 || getDefaultSoundSet("Duplicate") != nil {
			t.Fatal("released sound set is still reachable")
		}
		if _, ok := alloc.AllocationSize(first); ok {
			t.Fatal("shadowed sound set leaked")
		}
		if _, ok := alloc.AllocationSize(second); ok {
			t.Fatal("indexed sound set leaked")
		}
	}
}

func TestReleaseLegacyGameStatsReportColumns428910(t *testing.T) {
	for _, count := range []int{0, 2} {
		for mask := range 32 {
			c := nativeStatsColumns{active: []byte{11}, durations: []uint32{22}, participants: []byte{33}}
			if mask&1 != 0 {
				c.names = []string{"A", "B"}[:count]
			}
			if mask&2 != 0 {
				c.ips = []uint32{1, 2}
			}
			if mask&4 != 0 {
				c.teams = []uint32{3, 4}
			}
			if mask&8 != 0 {
				c.classes = []byte{5, 6}
			}
			if mask&16 != 0 {
				c.pairs = []byte{7, 8}
			}
			for range 2 {
				c.releaseLegacyGameStatsReportColumns_428910()
				if c.names != nil || c.ips != nil || c.teams != nil || c.classes != nil || c.pairs != nil {
					t.Fatalf("count=%d mask=%d: released fields retained", count, mask)
				}
				if c.active[0] != 11 || c.durations[0] != 22 || c.participants[0] != 33 {
					t.Fatalf("count=%d mask=%d: unrelated fields changed", count, mask)
				}
			}
		}
	}
}
