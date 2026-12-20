package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestMapgenDecorShuffleAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00522370 rebuilds the temporary shuffle links and
	// visits the selected prefix. The draw and population callbacks
	// in the fixture expose reads made after those calls return.
	data, err := os.ReadFile("testdata/mapgen_decor_shuffle_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var entries []struct {
		Name                  string
		Length, Declared      int
		Draws                 []int32
		ChangeAt, ChangeCount int
		RedirectTail          bool
		Rolls                 [][3]int32
		Populated             []int
		Links                 [][3]int
		FinalCount            uint32
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 41 {
		t.Fatalf("original comparison has %d set traversals, want 41", len(entries))
	}
	draws, placed := 0, 0
	for _, entry := range entries {
		draws += len(entry.Rolls)
		placed += len(entry.Populated)
		t.Run(entry.Name, func(t *testing.T) {
			set := mapGenDecorSet{max_count: 20, entry_count: legacyUint32(entry.Declared)}
			records := make([]mapGenDecorEntry, entry.Length)
			if len(records) != 0 {
				set.entries_token = 1
			}
			ids := make(map[*mapGenDecorEntry]int, len(records))
			for i := range records {
				room := &records[i]
				if i+1 < len(records) {
					room.next_token = legacyUint32(i + 2)
				}
				room.shuffle_next_token, room.shuffle_prev_token = legacyUint32(len(records)), 1
				ids[room] = i + 1
			}
			resolve := func(id uint32) *mapGenDecorEntry {
				if id == 0 {
					return nil
				}
				if int(id) > len(records) {
					t.Fatalf("unexpected decoration entry %d", id)
				}
				return &records[id-1]
			}
			var rolls [][3]int32
			var populated []int
			mapGenPopulateDecorSet522370(&set, func(low, high int32) int32 {
				i := len(rolls)
				if i >= len(entry.Draws) {
					t.Fatalf("unexpected draw %d for %d–%d", i, low, high)
				}
				draw := entry.Draws[i]
				rolls = append(rolls, [3]int32{low, high, draw})
				if i == entry.ChangeAt {
					set.entry_count = legacyUint32(entry.ChangeCount)
				}
				return draw
			}, resolve, func(room *mapGenDecorEntry) {
				populated = append(populated, ids[room])
				if len(populated) == 1 && entry.RedirectTail {
					tail := room
					for steps := 0; tail.shuffle_next_token != 0; steps++ {
						if steps >= len(records) {
							t.Fatal("shuffle links form a cycle")
						}
						tail = resolve(uint32(tail.shuffle_next_token))
					}
					if tail != room {
						room.shuffle_next_token = legacyUint32(ids[tail])
					}
				}
			})
			if !slices.Equal(rolls, entry.Rolls) || !slices.Equal(populated, entry.Populated) {
				t.Errorf("draw calls %v, populated %v, want %v and %v", rolls, populated, entry.Rolls, entry.Populated)
			}
			if got := uint32(set.entry_count); got != entry.FinalCount {
				t.Errorf("entry count %d, want %d", got, entry.FinalCount)
			}
			for i, room := range records {
				got := [3]int{int(room.next_token), int(room.shuffle_next_token), int(room.shuffle_prev_token)}
				if want := entry.Links[i]; got != want {
					t.Errorf("entry %d links %v, want %v", i+1, got, want)
				}
			}
		})
	}
	if draws != 252 || placed != 84 {
		t.Fatalf("original comparison has %d draws and %d placements, want 252 and 84", draws, placed)
	}
}
