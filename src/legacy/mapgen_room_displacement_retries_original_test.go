package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"
)

func TestMapgenRoomDisplacementRetriesAgainstGameEXE(t *testing.T) {
	// Capture 005212B0 with the real 00521880 positioning routine and
	// controlled 00521200 occupancy replies.
	data, err := os.ReadFile("testdata/mapgen_room_displacement_retries_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type roomGeometryWords = [13]uint32
	var samples []struct {
		Name        string
		Room, Final roomGeometryWords
		Blockers    []roomGeometryWords
		Feedback    []int
		Edits       []struct {
			At       int
			Position [2]uint32
		}
		Moves   [][2]uint32
		Lookups []struct {
			Words       roomGeometryWords
			NextBlocker int
		}
		Result int32
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 18 {
		t.Fatalf("original displacement runs=%d, want 18", len(samples))
	}
	total := 0
	for _, sample := range samples {
		total += len(sample.Moves)
		t.Run(sample.Name, func(t *testing.T) {
			room := *(*mapgenRoomGeometry)(unsafe.Pointer(&sample.Room))
			blockers := make([]mapgenRoomGeometry, len(sample.Blockers))
			for i := range blockers {
				*(*roomGeometryWords)(unsafe.Pointer(&blockers[i])) = sample.Blockers[i]
			}
			var moves [][2]uint32
			result := mapgenDisplaceRoom_5212B0(&room, &blockers[0], func(current *mapgenRoomGeometry, position mapgenWaypointPoint) *mapgenRoomGeometry {
				index := len(moves)
				if index >= len(sample.Lookups) {
					t.Fatalf("unexpected occupancy lookup %d", index)
				}
				moves = append(moves, mapgenWaypointBits(position))
				setMapgenRoomPosition_521880(current, &position)
				expected := sample.Lookups[index]
				if got := *(*roomGeometryWords)(unsafe.Pointer(current)); got != expected.Words {
					t.Errorf("geometry at lookup %d=%08x, want %08x", index, got, expected.Words)
				}
				for _, edit := range sample.Edits {
					if edit.At == index {
						current.position = [2]legacyUint32{legacyUint32(edit.Position[0]), legacyUint32(edit.Position[1])}
					}
				}
				if expected.NextBlocker != sample.Feedback[index] {
					t.Fatalf("inconsistent fixture reply at lookup %d", index)
				}
				if expected.NextBlocker == 0 {
					return nil
				}
				return &blockers[expected.NextBlocker-1]
			})
			if result != (sample.Result != 0) {
				t.Errorf("result=%t, want %d", result, sample.Result)
			}
			if !slices.Equal(moves, sample.Moves) {
				t.Errorf("placement calls=%d, want %d", len(moves), len(sample.Moves))
				for i := 0; i < min(len(moves), len(sample.Moves)); i++ {
					if moves[i] != sample.Moves[i] {
						t.Errorf("first different position at call %d: got %08x, want %08x", i, moves[i], sample.Moves[i])
						break
					}
				}
			}
			if got := *(*roomGeometryWords)(unsafe.Pointer(&room)); got != sample.Final {
				t.Errorf("final room=%08x, want %08x", got, sample.Final)
			}
		})
	}
	if total != 72 {
		t.Errorf("original placement and occupancy pairs=%d, want 72", total)
	}
	t.Run("no-position-on-first-attempt", func(t *testing.T) {
		room := mapgenRoomGeometry{cellDimensions: [2]mapgenDimension{200000, 200000}}
		blocker := room
		if mapgenDisplaceRoom_5212B0(&room, &blocker, func(*mapgenRoomGeometry, mapgenWaypointPoint) *mapgenRoomGeometry {
			t.Fatal("the first attempt has no computed position")
			return nil
		}) {
			t.Error("displacement without a position succeeded")
		}
	})
}
