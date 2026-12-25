package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

type testMapPlacementHost struct {
	mapgenWallTestServer
	position types.Pointf
}

func (host *testMapPlacementHost) CreateObjectAt(_, _ server.Obj, position types.Pointf) {
	host.position = position
}

func TestMapLoadPlaceObjectUsesTheOwningWorldOrigin(t *testing.T) {
	InitBlobData()
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	if err := world.Types.ReadObjectType(&things.Thing{Name: "PlacedObject"}); err != nil {
		t.Fatal(err)
	}
	objectType := world.Types.ByID("PlacedObject")
	objectType.SetAllowed(true)
	host := &testMapPlacementHost{mapgenWallTestServer: mapgenWallTestServer{srv: world}}
	previousServer, previousHost := GetServer, MapgenHostForWorld
	flags, previousOrigin := noxflags.GetGame(), *mapWallGridOrigin_426A70()
	t.Cleanup(func() {
		GetServer, MapgenHostForWorld = previousServer, previousHost
		noxflags.ResetGame()
		noxflags.SetGame(flags)
		setMapWallOrigin_426A80(&previousOrigin)
	})
	GetServer = nil
	MapgenHostForWorld = func(owner *server.Server) Server {
		if owner != world {
			t.Fatalf("placement host selected world %p, want %p", owner, world)
		}
		return host
	}
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapEditor)
	SetMapWallOrigin_426A80(4, 8)
	SetMapWallOriginInWorld_426A80(world, ntype.MapWallGridOrigin{Column: 8, Row: 6})
	obj := &server.Object{TypeInd: uint16(objectType.Ind()), WorldPosition: types.Ptf(220.5, 243.5)}
	if placed := PlaceLoadedMapObjectInWorld_4F3F50(obj, nil, &ntype.Point32{X: 300, Y: 400}, world); placed != 1 {
		t.Fatalf("placement returned %d", placed)
	}
	if got, want := host.position, types.Ptf(325.5, 494.5); got != want || obj.WorldPosition != want {
		t.Errorf("placed object at %v, record has %v, want %v", got, obj.WorldPosition, want)
	}
}

func TestMapLoadPlaceObjectAgainstGameEXE(t *testing.T) {
	// GAME.EXE 004F3F50 ran with controlled type, allocation and mode services.
	type event struct {
		Call, Role string
		Values     []int64
	}
	type finalState struct {
		Position       [2]uint32
		Head, ItemNext string
		Type           uint16
		WallY          uint32
	}
	var cases []struct {
		Name                                 string
		Generation                           [2]int32
		Editor, Allowed, NeedsServer         int32
		Origin                               *[2]int32
		Wall, Position                       [2]uint32
		Owner, HasItems, ChangeInventoryNext bool
		NewWallY                             *uint32
		ChangeType                           *uint16
		Calls                                []event
		Result                               int32
		After                                finalState
	}
	data, err := os.ReadFile("testdata/loaded_map_object_placement_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	callCount := 0
	for _, tc := range cases {
		callCount += len(tc.Calls)
		t.Run(tc.Name, func(t *testing.T) {
			obj := &server.Object{
				TypeInd: 0xd123, WorldPosition: types.Ptf(math.Float32frombits(tc.Position[0]), math.Float32frombits(tc.Position[1])),
			}
			first, second := &server.Object{}, &server.Object{}
			first.InvNextItem = second
			if tc.HasItems {
				obj.InvFirstItem = first
			}
			var owner *server.Object
			if tc.Owner {
				owner = new(server.Object)
			}
			names := map[*server.Object]string{obj: "object", first: "first", second: "second"}
			if owner != nil {
				names[owner] = "owner"
			}
			wallOrigin := &mapWallGridOriginPE32{Column: tc.Wall[0], Row: tc.Wall[1]}
			modeReads := 0
			var calls []event
			record := func(call, role string, values ...int64) {
				calls = append(calls, event{Call: call, Role: role, Values: values})
			}
			ops := loadedMapObjectPlacementDeps_4F3F50[*server.Object, *mapWallGridOriginPE32]{
				checkMapGeneration: func() int32 {
					if modeReads >= len(tc.Generation) {
						t.Fatal("map generation flag read more than twice")
					}
					value := tc.Generation[modeReads]
					modeReads++
					record("generation", "", int64(value))
					return value
				},
				loadTypeIndex: func(object *server.Object) uint16 { return object.TypeInd },
				typeAllowedOnMap: func(kind uint16) int32 {
					record("allowed-type", "", int64(kind), int64(tc.Allowed))
					if tc.ChangeType != nil {
						obj.TypeInd = *tc.ChangeType
					}
					return tc.Allowed
				},
				loadInventoryHead:      func(object *server.Object) *server.Object { return object.InvFirstItem },
				loadInventorySuccessor: func(item *server.Object) *server.Object { return item.InvNextItem },
				releaseObject: func(object *server.Object) {
					record("free", names[object])
					if object == first && tc.ChangeInventoryNext {
						first.InvNextItem = nil
					}
				},
				wallOrigin: func() *mapWallGridOriginPE32 {
					record("wall-origin", "")
					return wallOrigin
				},
				loadWallOriginX:      func(origin *mapWallGridOriginPE32) uint32 { return origin.Column },
				loadWallOriginY:      func(origin *mapWallGridOriginPE32) uint32 { return origin.Row },
				loadPositionX:        func(object *server.Object) float32 { return object.WorldPosition.X },
				loadPositionY:        func(object *server.Object) float32 { return object.WorldPosition.Y },
				loadPlacementOriginX: func() int32 { return tc.Origin[0] },
				loadPlacementOriginY: func() int32 { return tc.Origin[1] },
				storePositionX: func(object *server.Object, value float32) {
					object.WorldPosition.X = value
					if tc.NewWallY != nil {
						wallOrigin.Row = *tc.NewWallY
					}
				},
				storePositionY: func(object *server.Object, value float32) { object.WorldPosition.Y = value },
				stageLoadedObject: func(object *server.Object) {
					record("stage", names[object], int64(math.Float32bits(object.WorldPosition.X)), int64(math.Float32bits(object.WorldPosition.Y)))
				},
				checkMapEditor: func() int32 {
					record("editor", "", int64(tc.Editor))
					return tc.Editor
				},
				typeNeedsServerObject: func(kind uint16) int32 {
					record("server-type", "", int64(kind), int64(tc.NeedsServer))
					return tc.NeedsServer
				},
				storeInventoryHead: func(object, item *server.Object) { object.InvFirstItem = item },
				createAtPosition: func(object, owner *server.Object, x, y float32, mode int32) {
					if object != obj {
						t.Fatal("creation received a different object")
					}
					record("create", names[owner], int64(math.Float32bits(x)), int64(math.Float32bits(y)), int64(mode))
				},
			}
			result := placeLoadedMapObject_4F3F50(obj, owner, tc.Origin != nil, ops)
			equal := func(a, b event) bool {
				return a.Call == b.Call && a.Role == b.Role && slices.Equal(a.Values, b.Values)
			}
			if result != tc.Result || !slices.EqualFunc(calls, tc.Calls, equal) {
				t.Errorf("placement result and calls = (%d, %+v), want (%d, %+v)", result, calls, tc.Result, tc.Calls)
			}
			after := finalState{
				Position: [2]uint32{math.Float32bits(obj.WorldPosition.X), math.Float32bits(obj.WorldPosition.Y)},
				Head:     names[obj.InvFirstItem], ItemNext: names[first.InvNextItem], Type: obj.TypeInd, WallY: wallOrigin.Row,
			}
			if after != tc.After {
				t.Errorf("placement state = %+v, want %+v", after, tc.After)
			}
		})
	}
	if len(cases) != 12 || callCount != 63 {
		t.Fatalf("comparison coverage = %d cases, %d calls", len(cases), callCount)
	}
}

func TestMapLoadPlaceObject4F3F50KeepsOriginalStageFailureResult(t *testing.T) {
	flags, allocate, head := noxflags.GetGame(), game4SupportAllocationService, mapStaging.objectHead
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(flags)
		game4SupportAllocationService = allocate
		mapStaging.objectHead = head
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapGeneration)
	calls := 0
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		calls++
		return nil
	}
	object := &server.Object{TypeInd: 17, WorldPosition: types.Ptf(10, -40)}
	result := PlaceLoadedMapObject_4F3F50(object, nil, nil)
	if result != 1 || calls != 1 || mapStaging.objectHead != head {
		t.Fatalf("failed stage returned %d, allocations = %d, head = %p, want 1/1/%p", result, calls, mapStaging.objectHead, head)
	}
}
