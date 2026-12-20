package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/types"
)

func TestMapgenOccupiedEdgesAgainstGameEXE(t *testing.T) {
	// Synthetic coordinates from GAME.EXE 00521BC0, 00521EB0, 00521F10,
	// and 005227B0 under the game's x87 control word. The construction
	// sums also run the exact FLD/FADD/FSTP sequence through macOS x86
	// translation to cover signaling NaN loads independently of Unicorn.
	data, err := os.ReadFile("testdata/mapgen_occupied_edges_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Construction []struct {
			Position, Size [2]uint32
			Record         [6]uint32
		}
		Inside []struct {
			Room, Rectangle [4]uint32
			Inside          bool
		}
		Overlaps []struct {
			First, Candidate [4]uint32
			Overlaps         bool
		}
		Points []struct {
			Rectangle [4]uint32
			Point     [2]uint32
			Occupied  bool
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.Construction) != 326 || len(cases.Inside) != 288 || len(cases.Overlaps) != 166 || len(cases.Points) != 96 {
		t.Fatal("original occupied-rectangle fixture coverage changed")
	}
	t.Run("construction", func(t *testing.T) {
		for i, entry := range cases.Construction {
			point := types.Pointf{X: math.Float32frombits(entry.Position[0]), Y: math.Float32frombits(entry.Position[1])}
			width, height := math.Float32frombits(entry.Size[0]), math.Float32frombits(entry.Size[1])
			var storage mapGenOccupiedRect5227B0
			head := uint32(2)
			rect := mapGenAddOccupiedRect521BC0(&head, &point, width, height, func() (*mapGenOccupiedRect5227B0, uint32) {
				return &storage, 1
			})
			if rect != &storage || head != 1 || storage.next != 2 {
				t.Fatalf("case %d: wrong record or list links, head %d, next %d", i, head, storage.next)
			}
			edges := mapgenTestBoundsBits(rect.bounds)
			got := [6]uint32{rect.transient, edges[0], edges[1], edges[2], edges[3], uint32(rect.objectIndex)}
			if got != entry.Record {
				t.Errorf("case %d (%08x + %08x): record = %08x, want %08x", i, entry.Position, entry.Size, got, entry.Record)
			}
		}
	})
	t.Run("inside", func(t *testing.T) {
		for i, entry := range cases.Inside {
			got := mapGenOccupiedRectInside521EB0(mapgenTestBounds(entry.Room), mapgenTestBounds(entry.Rectangle))
			if got != entry.Inside {
				t.Errorf("case %d: inside %t for room %08x, rectangle %08x, want %t", i, got, entry.Room, entry.Rectangle, entry.Inside)
			}
		}
	})
	t.Run("overlaps", func(t *testing.T) {
		for i, entry := range cases.Overlaps {
			first := &mapGenOccupiedRect5227B0{bounds: mapgenTestBounds(entry.First)}
			candidate := &mapGenOccupiedRect5227B0{bounds: mapgenTestBounds(entry.Candidate)}
			resolve := func(uint32) *mapGenOccupiedRect5227B0 { return first }
			got := mapGenOccupiedRectsIntersect521F10(1, candidate, resolve)
			if (got != nil) != entry.Overlaps {
				t.Errorf("case %d: overlap %t for %08x and %08x, want %t", i, got != nil, entry.First, entry.Candidate, entry.Overlaps)
			}
		}
	})
	t.Run("points", func(t *testing.T) {
		for i, entry := range cases.Points {
			rect := &mapGenOccupiedRect5227B0{bounds: mapgenTestBounds(entry.Rectangle)}
			point := types.Pointf{X: math.Float32frombits(entry.Point[0]), Y: math.Float32frombits(entry.Point[1])}
			resolve := func(uint32) *mapGenOccupiedRect5227B0 { return rect }
			if got := mapGenPointOccupied5227B0(1, &point, resolve); got != entry.Occupied {
				t.Errorf("case %d: occupied %t for %08x in %08x, want %t", i, got, entry.Point, entry.Rectangle, entry.Occupied)
			}
		}
	})
	t.Run("list-order", func(t *testing.T) {
		const candidateToken, firstToken, secondToken = 1, 2, 3
		bounds := mapgenRectBounds{min: mapgenWorldPoint{x: 100, y: 100}, max: mapgenWorldPoint{x: 110, y: 110}}
		candidate := &mapGenOccupiedRect5227B0{bounds: bounds, transient: 1, next: firstToken}
		first := &mapGenOccupiedRect5227B0{bounds: bounds, transient: 2, next: secondToken}
		second := &mapGenOccupiedRect5227B0{bounds: bounds, transient: 1}
		records := [4]*mapGenOccupiedRect5227B0{nil, candidate, first, second}
		resolve := func(token uint32) *mapGenOccupiedRect5227B0 { return records[token] }
		head := uint32(candidateToken)
		if got := mapGenOccupiedRectsIntersect521F10(head, candidate, resolve); got != first {
			t.Fatal("overlap traversal did not skip the candidate and return the first match")
		}
		var released []*mapGenOccupiedRect5227B0
		var links [][2]uint32
		mapGenClearTransientOccupiedRects521C10(&head, resolve, func(rect *mapGenOccupiedRect5227B0) {
			released = append(released, rect)
			links = append(links, [2]uint32{head, first.next})
		})
		if !slices.Equal(released, []*mapGenOccupiedRect5227B0{candidate, second}) {
			t.Fatal("cleanup released the wrong records or changed release order")
		}
		if !slices.Equal(links, [][2]uint32{{firstToken, secondToken}, {firstToken, 0}}) {
			t.Errorf("cleanup links at release = %v", links)
		}
	})
}

func mapgenTestBounds(raw [4]uint32) mapgenRectBounds {
	return mapgenRectBounds{
		min: mapgenWorldPoint{x: math.Float32frombits(raw[0]), y: math.Float32frombits(raw[1])},
		max: mapgenWorldPoint{x: math.Float32frombits(raw[2]), y: math.Float32frombits(raw[3])},
	}
}

func mapgenTestBoundsBits(bounds mapgenRectBounds) [4]uint32 {
	return [4]uint32{
		math.Float32bits(bounds.min.x), math.Float32bits(bounds.min.y),
		math.Float32bits(bounds.max.x), math.Float32bits(bounds.max.y),
	}
}
