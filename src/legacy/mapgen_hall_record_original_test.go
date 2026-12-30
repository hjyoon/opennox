package legacy

import (
	"encoding/json"
	"os"
	"testing"
	"unsafe"
)

func TestMapgenHallRecordAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00523E30 with a zeroed native allocation and synthetic
	// signed width and depth inputs. The fixture also verifies the zeroed tail.
	data, err := os.ReadFile("testdata/mapgen_hall_record_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind, Width, Depth int32
		Words              [9]uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 576 {
		t.Fatalf("original comparison has %d records, want 576", len(cases))
	}
	for _, entry := range cases {
		hall := allocateMapgenHall(legacyInt32(entry.Kind), legacyInt32(entry.Width), legacyInt32(entry.Depth))
		if hall == nil {
			t.Fatalf("hall allocation failed for %d %d %d", entry.Kind, entry.Width, entry.Depth)
		}
		raw := unsafe.Pointer(hall)
		words := *(*[mapgenRoomRecordSize / 4]uint32)(raw)
		freeMapgenRoomRecord_521A10(hall)
		if head := [9]uint32(words[:9]); head != entry.Words {
			t.Errorf("kind %d width %d depth %d record = %08x, want %08x", entry.Kind, entry.Width, entry.Depth, head, entry.Words)
		}
		for i, word := range words[9:] {
			if word != 0 {
				t.Errorf("kind %d width %d depth %d word %d = %08x, want zero", entry.Kind, entry.Width, entry.Depth, i+9, word)
				break
			}
		}
	}

	t.Run("allocation-failure", func(t *testing.T) {
		allocate := game4SupportAllocationService
		t.Cleanup(func() { game4SupportAllocationService = allocate })
		calls := 0
		game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
			calls++
			if count != 1 || size != 0x178 {
				t.Errorf("hall allocation count, size = %d, %#x", count, size)
			}
			return nil
		}
		if hall := allocateMapgenHall(2, 1, 1); hall != nil || calls != 1 {
			t.Errorf("failed allocation returned %p after %d calls", hall, calls)
		}
	})
}
