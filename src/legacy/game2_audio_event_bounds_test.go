package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestAudioEventSampleAndBucketBounds451CA0(t *testing.T) {
	prev := game2Audio
	t.Cleanup(func() { game2Audio = prev })
	p, free := alloc.Calloc(1, game2AudioDefinitionSizePE32)
	t.Cleanup(free)
	def := &game2AudioDefinition{Pointer: p}
	game2Audio = game2AudioState{DefinitionMap: map[unsafe.Pointer]*game2AudioDefinition{p: def}}
	for count := uint32(0); count <= 33; count++ {
		e := &game2AudioEvent{Definition: p, SampleCount: count}
		e.Samples[0] = p
		sample := game2AudioStart451CA0(e)
		if count == 0 {
			if sample != nil || e.Remaining != 0 {
				t.Fatal("empty event selected a sample")
			}
			continue
		}
		n := min(count, 32)
		if sample != p || e.Cursor != 0 || e.Remaining != n-1 {
			t.Fatalf("count %d: sample %p, cursor %d, remaining %d", count, sample, e.Cursor, e.Remaining)
		}
		for i := range n {
			if e.Order[i] != i {
				t.Fatalf("count %d: order[%d] = %d", count, i, e.Order[i])
			}
		}
	}
	def.set(audioDefVoicePriorityClassWord, 1)
	for category := int32(-1); category <= 6; category++ {
		for volume := uint32(0); volume <= 10; volume++ {
			game2AudioBucketReset452010()
			def.BucketLinked = false
			e := &game2AudioEvent{Definition: p, Category: category - 1}
			e.Group.Timers[0].Current = (volume * 0x666) << 16
			game2AudioBucket452050(e)
			valid := category >= 0 && category < 6 && volume < 10
			if def.BucketLinked != valid || def.BucketCategory != category || def.BucketVolume != int32(volume) {
				t.Fatalf("category %d, volume %d: %+v", category, volume, def)
			}
			for i, row := range game2Audio.Buckets {
				for j, entries := range row {
					if int32(i) == category && uint32(j) == volume {
						if len(entries) != 1 || entries[0] != def {
							t.Fatalf("missing bucket [%d][%d]", i, j)
						}
					} else if len(entries) != 0 {
						t.Fatalf("category %d, volume %d incorrectly used [%d][%d]", category, volume, i, j)
					}
				}
			}
		}
	}
}

func TestAudioEventPurge452230(t *testing.T) {
	prev := game2Audio
	t.Cleanup(func() { game2Audio = prev })
	game2Audio = game2AudioState{Initialized: true}
	if purgeStoppedAudioEvents_452230() != nil {
		t.Fatal("empty native list did not return nil")
	}
	first, live, last := new(game2AudioEvent), new(game2AudioEvent), new(game2AudioEvent)
	first.Next, live.Prev, live.Next, last.Prev = live, first, last, live
	first.LifecycleFlags, last.LifecycleFlags = audioEventStopped, audioEventStopped
	game2Audio.First, game2Audio.Last = first, last
	game2Audio.Live = map[*game2AudioEvent]bool{first: true, live: true, last: true}
	if purgeStoppedAudioEvents_452230() != nil || game2Audio.First != live || game2Audio.Last != live ||
		live.Prev != nil || live.Next != nil || len(game2Audio.Live) != 1 || !game2Audio.Live[live] ||
		len(game2Audio.Free) != 2 || game2Audio.Free[0] != first || game2Audio.Free[1] != last {
		t.Fatal("purge must release both stopped events in order and retain the live event")
	}
}
