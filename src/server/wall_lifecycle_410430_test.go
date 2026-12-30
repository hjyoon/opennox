package server

import (
	"fmt"
	"image"
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func wallLifecycleFixture410430(t *testing.T) *serverWalls {
	t.Helper()
	byPos, freePos := alloc.MakeHigh([]*Wall{}, wallBucketCount)
	indexY, freeY := alloc.MakeHigh([]*Wall{}, WallGridSize)
	t.Cleanup(freePos)
	t.Cleanup(freeY)
	s := &serverWalls{byPos: byPos, indexY: indexY}
	for i := 0; i < 4; i++ {
		w, free := alloc.NewHigh(Wall{})
		t.Cleanup(free)
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(w)) <= math.MaxUint32 {
			t.Fatal("wall fixture must retain a native address above 4 GiB")
		}
		w.NextInList, s.freeList = s.freeList, w
	}
	return s
}

func TestVisitMapWalls410640CachesNextBeforeCallback(t *testing.T) {
	last := new(Wall)
	broken := &Wall{WallFlags: wall.FlagBroken, NextInList: last}
	first := &Wall{NextInList: broken}
	door := &Wall{WallFlags: wall.FlagDoor, NextInList: first}
	walls := &serverWalls{head: door}
	var visits []*Wall
	walls.VisitMapWalls_410640(func(tile *Wall) {
		visits = append(visits, tile)
		tile.NextInList = nil
	})
	if !slices.Equal(visits, []*Wall{first, last}) {
		t.Fatalf("visited %v, want the two serializable walls", visits)
	}

	first.NextInList = broken
	visits = nil
	walls.EachMapWall_410640(func(tile *Wall) bool {
		visits = append(visits, tile)
		return false
	})
	if !slices.Equal(visits, []*Wall{first}) {
		t.Fatalf("early stop visited %v, want only the first wall", visits)
	}
}

func checkWallLifecycle410430(t *testing.T, s *serverWalls, live map[image.Point]*Wall) {
	t.Helper()
	seen := make(map[*Wall]bool)
	s.EachWallRaw(func(w *Wall) bool {
		if seen[w] || live[w.GridPos()] != w {
			t.Fatalf("global list contains duplicate/deleted wall %p at %v", w, w.GridPos())
		}
		seen[w] = true
		return true
	})
	if len(seen) != len(live) {
		t.Fatalf("global list has %d walls, want %d; live=%v", len(seen), len(live), live)
	}
	for pos, w := range live {
		if !seen[w] || s.GetWallAtGridRaw(pos) != w || s.GetWallAtGrid(pos) != w ||
			w.TileIndex != 71 || w.Direction != 1 || w.AudioZoneWord != 0x8123 || w.Explored != 0xdeadbeef {
			t.Fatalf("live wall at %v lost its index or scalar state: %p", pos, w)
		}
	}
	rowSeen := make(map[*Wall]bool)
	for y := 0; y < WallGridSize; y++ {
		lastX := -1
		for w := s.IndexByY(y); w != nil; w = w.NextInRow {
			if rowSeen[w] || !seen[w] || int(w.GridY) != y || int(w.GridX) <= lastX {
				t.Fatalf("minimap row %d has stale/duplicate/out-of-order wall %p", y, w)
			}
			rowSeen[w], lastX = true, int(w.GridX)
		}
	}
	if len(rowSeen) != len(live) {
		t.Fatalf("minimap row index has %d walls, want %d", len(rowSeen), len(live))
	}
	freeSeen := make(map[*Wall]bool)
	for w := s.freeList; w != nil; w = w.NextInList {
		if freeSeen[w] || seen[w] {
			t.Fatalf("wall %p occurs in both live/free lists or twice in free list", w)
		}
		freeSeen[w] = true
	}
	if len(freeSeen)+len(live) != 4 {
		t.Fatalf("wall pool lost entries: live=%d free=%d", len(live), len(freeSeen))
	}
}

func TestWallReset410160KeepsOriginalRecyclingOrder(t *testing.T) {
	walls := wallLifecycleFixture410430(t)
	positions := []image.Point{image.Pt(31, 255), image.Pt(2, 2), image.Pt(0, 0), image.Pt(34, 2)}
	var created []*Wall
	for _, position := range positions {
		w := walls.CreateAtGrid(position)
		if w == nil {
			t.Fatalf("could not allocate wall at %v", position)
		}
		created = append(created, w)
	}

	walls.Reset()
	for _, position := range positions {
		if walls.GetWallAtGridRaw(position) != nil || walls.IndexByY(position.Y) != nil {
			t.Fatalf("wall indexes retain %v after reset", position)
		}
	}
	// GAME.EXE sweeps the first bucket, both collisions, and the last bucket.
	for i, original := range []int{0, 1, 3, 2} {
		if w := walls.CreateAtGrid(image.Pt(120+2*i, 120)); w != created[original] {
			t.Fatalf("recycled wall %d = %p, want %p", i, w, created[original])
		}
	}
}

func TestWallLifecycle410430KeepsGlobalAndMinimapIndices(t *testing.T) {
	// The first two coordinates share a bucket and row; the others use
	// different rows. All 24 orders exercise global head/middle/tail deletes.
	positions := []image.Point{image.Pt(2, 2), image.Pt(34, 2), image.Pt(4, 4), image.Pt(6, 6)}
	var permute func([]int, []int)
	permute = func(order, rest []int) {
		if len(rest) != 0 {
			for i, index := range rest {
				next := append([]int(nil), rest[:i]...)
				next = append(next, rest[i+1:]...)
				permute(append(append([]int(nil), order...), index), next)
			}
			return
		}
		t.Run(fmt.Sprint(order), func(t *testing.T) {
			s := wallLifecycleFixture410430(t)
			live := make(map[image.Point]*Wall)
			for _, pos := range positions {
				w := s.CreateAtGrid(pos)
				if w == nil {
					t.Fatal("wall pool unexpectedly exhausted")
				}
				w.TileIndex, w.Direction, w.AudioZoneWord, w.Explored = 71, 1, 0x8123, 0xdeadbeef
				live[pos] = w
				checkWallLifecycle410430(t, s, live)
			}
			for _, index := range order {
				pos, deleted := positions[index], live[positions[index]]
				s.DeleteAtGrid(pos)
				delete(live, pos)
				if s.GetWallAtGridRaw(pos) != nil {
					t.Fatalf("deleted wall remains at %v", pos)
				}
				checkWallLifecycle410430(t, s, live)
				// Reuse through the ordinary free-list path, with no stale
				// geometry, scalar data, bucket or minimap-row links.
				reusedPos := image.Pt(120+2*index, 120)
				reused := s.CreateAtGrid(reusedPos)
				if reused != deleted || reused.Direction != 0 || reused.TileIndex != 0 || reused.ServerAttachment != nil ||
					reused.AudioZoneWord != 0 || reused.Explored != 0 || reused.NextInRow != nil {
					t.Fatalf("wall reuse at %v retained stale state: %p, want %p", reusedPos, reused, deleted)
				}
				reused.TileIndex, reused.Direction, reused.AudioZoneWord, reused.Explored = 71, 1, 0x8123, 0xdeadbeef
				live[reusedPos] = reused
				checkWallLifecycle410430(t, s, live)
				s.DeleteAtGrid(reusedPos)
				delete(live, reusedPos)
				checkWallLifecycle410430(t, s, live)
				s.DeleteAtGrid(reusedPos) // absent deletion must be harmless
				checkWallLifecycle410430(t, s, live)
			}
		})
	}
	permute(nil, []int{0, 1, 2, 3})
}

func TestMapWallRectMatchesGridLookup(t *testing.T) {
	s := wallLifecycleFixture410430(t)
	pos := image.Pt(2, 2)
	older := s.CreateAtGrid(pos)
	older.WallFlags = wall.FlagDoor
	newer := s.CreateAtGrid(pos)
	s.CreateAtGrid(image.Pt(3, 2)) // the legacy lookup skips odd cells
	s.CreateAtGrid(image.Pt(4, 2))

	check := func() {
		t.Helper()
		for _, bounds := range []image.Rectangle{
			image.Rect(-2, -2, 7, 6),
			image.Rect(2, 2, 4, 3),
			image.Rect(4, 2, 6, 6),
			image.Rect(256, 2, 262, 6),
		} {
			var want, got []*Wall
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					if w := s.GetWallAtGrid(image.Pt(x, y)); w != nil {
						want = append(want, w)
					}
				}
			}
			s.EachMapWallInGridRect(bounds, func(w *Wall) {
				got = append(got, w)
			})
			if !slices.Equal(got, want) {
				t.Fatalf("row traversal of %v = %v, want %v", bounds, got, want)
			}
		}
	}
	check()
	older.WallFlags = 0
	check()
	newer.WallFlags |= wall.FlagBroken
	check()
	s.DeleteAtGrid(pos)
	check()
	if got := s.CreateAtGrid(image.Pt(4, 4)); got != newer {
		t.Fatalf("reused wall = %p, want %p", got, newer)
	}
	check()
	s.Reset()
	check()
	s.CreateAtGrid(image.Pt(4, 4))
	check()
}
