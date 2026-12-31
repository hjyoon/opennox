package legacy

import (
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/server"
)

func TestMapgenObjectSelection527980(t *testing.T) {
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	for _, name := range []string{"A", "B", "C", "D", "E", "F"} {
		if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	original := snapshotMapgenTileState_4D3C70()
	placement := &world.MapgenWorkspace.Placement
	placement.NextObjectExtent = 54
	limit := int32(world.Types.Count())
	if limit != 7 {
		t.Fatalf("type limit %d, want 7", limit)
	}
	for _, index := range []int32{-1, 0, 1, limit, limit + 1, 1<<31 - 1, -1 << 31} {
		placement.ObjectType = 123
		valid := index >= 0 && index <= limit
		want := uint32(123)
		if valid {
			want = uint32(index)
		}
		if ok := selectMapgenObjectTypeByIndex_527980(index, world); ok != valid || placement.ObjectType != want {
			t.Fatalf("index %d with limit %d: selected %d, ok %v", index, limit, placement.ObjectType, ok)
		}
	}
	selectMapgenObjectTypeByName_527940("C", world)
	if placement.ObjectType == 0 || placement.ObjectType != uint32(world.Types.IndByID("C")) ||
		placement.NextObjectExtent != 54 || snapshotMapgenTileState_4D3C70() != original {
		t.Fatal("selection did not stay in the map's own type slot")
	}
}
