package legacy

import (
	"bytes"
	"encoding/binary"
	"image"
	"testing"

	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
)

func TestMapWallGridTransferDoesNotChangeAnotherWorld(t *testing.T) {
	InitBlobData()
	owner := newMapgenTestWallGrid(t)
	active := newMapgenTestWallGrid(t)
	bounds, counters := mapWallBounds_689580(), mapTaggedWallCounters_68956C()
	previousBounds, previousCounters, flags := *bounds, *counters, noxflags.GetGame()
	t.Cleanup(func() {
		*bounds, *counters = previousBounds, previousCounters
		noxflags.ResetGame()
		noxflags.SetGame(flags)
	})
	noxflags.UnsetGame(noxflags.GameMapGeneration)

	regionMin := ntype.Point32{X: 30 * wall.GridStep, Y: 32 * wall.GridStep}
	region := ntype.MapRegionCorners{North: regionMin, West: regionMin, East: regionMin, South: regionMin}
	readOther := func() {
		t.Helper()
		input := &wallMapFixtureReader{version: 7, payload: []byte{0xff}, change: func(int) {}}
		if err := transferMapWallGrid(input, &region, owner); err != nil {
			t.Fatal(err)
		}
	}
	initialBounds := mapWallBoundsPE32{MaxColumn: 43, MinColumn: 7, MaxRow: 51, MinRow: 9}
	initialCounters := mapTaggedWallCountersPE32{WindowCount: 4, BreakableCount: 7, SecretCount: 9, NextBreakableID: 77, NextSecretID: 91}
	*bounds, *counters = initialBounds, initialCounters
	owner.Walls.MapTaggedCounters.NextBreakableID, owner.Walls.MapTaggedCounters.NextSecretID = 10, 9
	readOther()
	if *bounds != initialBounds || *counters != initialCounters {
		t.Errorf("another map transfer left active bounds %+v and counters %+v", *bounds, *counters)
	}
	if got := owner.Walls.MapBounds; got.MinColumn != 30 || got.MinRow != 32 {
		t.Errorf("owner's wall bounds = %+v, want minimum (30, 32)", got)
	}
	if got := owner.Walls.MapTaggedCounters; got.NextBreakableID != 0 || got.NextSecretID != 0 {
		t.Errorf("wall grid load did not clear owner's wall IDs: %+v", got)
	}

	input := &wallMapFixtureReader{version: 5, payload: []byte{1, 0, 2, 44, 9, 0xff, 0xff}, change: func(item int) {
		if item == 5 {
			readOther()
		}
	}}
	if err := transferMapWallGrid(input, nil, active); err != nil {
		t.Fatal(err)
	}
	if tile := active.Walls.GetWallAtGrid(image.Pt(12, 14)); tile == nil || tile.Direction != 1 || byte(tile.AudioZoneWord) != 44 {
		t.Error("nested wall grid read displaced the active wall from (12, 14)")
	}
	if tile := active.Walls.GetWallAtGrid(image.Pt(30, 32)); tile != nil {
		t.Error("nested wall grid origin was used to place the active wall")
	}

	// Only the owning wall list consumes the low 16 bits of each next ID.
	*counters = initialCounters
	owner.Walls.MapTaggedCounters.NextBreakableID = 0xffff
	owner.Walls.MapTaggedCounters.NextSecretID = 0x10003
	for _, tc := range []struct {
		section mapTaggedWallSection
		grid    image.Point
		id      uint16
		extra   []byte
	}{
		{section: mapBreakableWalls, grid: image.Pt(4, 4), id: 0xffff},
		{section: mapSecretWalls, grid: image.Pt(6, 6), id: 3, extra: []byte{5, 0, 0, 0, 0}},
	} {
		tile := owner.Walls.CreateAtGrid(tc.grid)
		if tile == nil {
			t.Fatalf("could not create wall at %v", tc.grid)
		}
		wire := binary.LittleEndian.AppendUint32([]byte{1, 0, 1, 0}, uint32(tc.grid.X))
		wire = binary.LittleEndian.AppendUint32(wire, uint32(tc.grid.Y))
		stream := &testTaggedWallReadStream{Reader: bytes.NewReader(append(wire, tc.extra...)), afterRead: func(int) {}}
		if err := transferMapTaggedWalls(stream, nil, tc.section, owner); err != nil {
			t.Fatal(err)
		}
		if tile.ReplicationID != tc.id || !tile.WallFlags.Has(tc.section.flag) {
			t.Errorf("wall at %v: ID %#x, flags %v, want ID %#x and %s flag", tc.grid, tile.ReplicationID, tile.WallFlags, tc.id, tc.section.flag)
		}
	}
	if got := owner.Walls.MapTaggedCounters; got.BreakableCount != 1 || got.SecretCount != 1 || got.NextBreakableID != 0x10000 || got.NextSecretID != 0x10004 {
		t.Errorf("owner's counters after loading tagged walls = %+v", got)
	}
	if *counters != initialCounters {
		t.Errorf("owner's tagged walls changed the active counters to %+v", *counters)
	}
}
