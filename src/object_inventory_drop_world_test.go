package opennox

import (
	"image"
	"math"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

var inventoryDropWorldHandlerOnce sync.Once
var inventoryDropWorldHandlerIdentity byte

func TestDropAllItemsUsesTheOwnersMapAndRNG(t *testing.T) {
	consoleCommandTestFlags(t)
	const handlerName = "InventoryDropWorldTest"
	inventoryDropWorldHandlerOnce.Do(func() {
		server.RegisterObjectDrop(handlerName, unsafe.Pointer(&inventoryDropWorldHandlerIdentity),
			func(_ *server.Object, item *server.Object, point *types.Pointf) int32 {
				item.WorldPosition = *point
				return 1
			})
	})
	handler, ok := server.ObjectDropHandler(handlerName)
	if !ok {
		t.Fatal("missing fixture drop handler")
	}
	oldServer := noxServer
	const activeSeed, ownerSeed = 47, 117
	origin := types.Ptf(240, 281)
	// First original drop candidate for seed 117, radius 2 and origin (240, 281).
	first := types.Ptf(math.Float32frombits(0x436d1c08), math.Float32frombits(0x43926381))
	newWorld := func(t *testing.T, seed int, withWall bool) *Server {
		t.Helper()
		s := NewServer(nil, nil, strman.New())
		t.Cleanup(s.Close)
		if s.Walls.Init() == 0 {
			t.Fatal("could not initialize wall storage")
		}
		t.Cleanup(s.Walls.Free)
		if !s.Objs.Init(2) {
			t.Fatal("could not initialize object storage")
		}
		if withWall {
			wall := s.Walls.CreateAtGrid(image.Pt(10, 12))
			if wall == nil {
				t.Fatal("could not place the diagonal wall")
			}
			wall.Direction = 1
		}
		s.Rand.Logic.Reset(seed)
		return s
	}
	for _, tc := range []struct {
		name      string
		ownerWall bool
		want      types.Pointf
		wantIndex int
	}{
		{"only the active match has a wall", false, first, 119},
		{"only the owning match has a wall", true, types.Ptf(math.Float32frombits(0x43783256), math.Float32frombits(0x4390434b)), 121},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active := newWorld(t, activeSeed, !tc.ownerWall)
			owner := newWorld(t, ownerSeed, tc.ownerWall)
			noxServer = active
			t.Cleanup(func() { noxServer = oldServer })
			const traceFlags = server.MapTraceIncludeDoors
			if clear := owner.MapTraceRayAt(origin, first, nil, nil, traceFlags); clear == tc.ownerWall {
				t.Fatalf("owning map trace clear = %t with wall = %t", clear, tc.ownerWall)
			}
			if clear := active.MapTraceRayAt(origin, first, nil, nil, traceFlags); clear != tc.ownerWall {
				t.Fatalf("active map trace clear = %t with wall = %t", clear, !tc.ownerWall)
			}
			unit := owner.Objs.NewObject(&server.ObjectType{})
			item := owner.Objs.NewObject(&server.ObjectType{})
			if unit == nil || item == nil || unit.Server() != owner.Server {
				t.Fatal("could not allocate objects owned by the test match")
			}
			unit.ObjClass, unit.WorldPosition, unit.InvFirstItem = object.ClassPlayer, origin, item
			item.InvHolder, item.Shape.Circle.Radius, item.Drop = unit, 2, handler
			asObjectS(unit).dropAllItems()
			if got := item.WorldPosition; got != tc.want {
				t.Errorf("drop coordinates = %+v, want %+v", got, tc.want)
			}
			if owner.Rand.Logic.Index() != tc.wantIndex || active.Rand.Logic.Index() != activeSeed {
				t.Errorf("RNG indices = %d/%d, want %d/%d", owner.Rand.Logic.Index(), active.Rand.Logic.Index(), tc.wantIndex, activeSeed)
			}
		})
	}
}
