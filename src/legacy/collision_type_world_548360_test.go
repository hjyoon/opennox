package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectCollisionTypeCachesUseTheirWorld_548360(t *testing.T) {
	InitBlobData()
	first, second := server.New(nil, nil, nil), server.New(nil, nil, nil)
	oldGetServer := GetServer
	GetServer = func() Server { return &mapgenWallTestServer{srv: first} }
	t.Cleanup(func() { GetServer = oldGetServer })
	trigger := &legacyWords.collisionTriggerType_834620
	pairWords := memmap.PtrT[[2]uint32](0x5D4594, collisionBlackPowderTypeOffset_834624)
	elevatorWords := memmap.PtrT[[5]uint32](0x5D4594, elevatorCollisionTypesOffset_834B24)
	oldTrigger, oldPairWords, oldElevatorWords := *trigger, *pairWords, *elevatorWords
	*trigger, *pairWords, *elevatorWords = 0, [2]uint32{}, [5]uint32{}
	t.Cleanup(func() { *trigger, *pairWords, *elevatorWords = oldTrigger, oldPairWords, oldElevatorWords })

	names := []string{"Trigger", "BlackPowder", "TelekinesisHand", "SmallFist", "MediumFist", "LargeFist", "Meteor"}
	extra := []string{"ProbeA", "ProbeB", "ProbeC", "ProbeD", "ProbeE"}
	for _, world := range []*server.Server{first, second} {
		t.Cleanup(world.Close)
		t.Cleanup(world.Types.Free)
	}
	addTypes := func(world *server.Server, names ...string) {
		t.Helper()
		for _, name := range names {
			if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
		}
	}
	reload := func(world *server.Server, prefixed bool) {
		t.Helper()
		world.Types.Free()
		if prefixed {
			addTypes(world, extra...)
		}
		addTypes(world, names...)
	}
	first.Types.Free()
	if first.Types.CollisionFilterTypes_548360() != (server.CollisionFilterTypes548360{}) ||
		first.Types.ElevatorCollisionType_551BF0("SmallFist") != 0 {
		t.Fatal("an empty type table resolved a collision type")
	}
	addTypes(first, "BlackPowder", "SmallFist")
	if ids := first.Types.CollisionFilterTypes_548360(); ids.Trigger != 0 || ids.BlackPowder == 0 {
		t.Error("missing Trigger did not retry the group of type lookups")
	}
	if first.Types.ElevatorCollisionType_551BF0("SmallFist") != 0 {
		t.Error("the initialized elevator cache repeated a lookup for a zero value")
	}

	reload(first, false)
	reload(second, true)
	callback := unsafe.Pointer(new(byte)) // The pair gate compares identities only.
	pos := types.Ptf(100, 100)
	platform := &server.Object{NextPosition: pos, UpdateData: unsafe.Pointer(&server.ElevatorUpdateData{PlatformHeight: 24})}
	platform.Shape.Kind = server.ShapeKindBox
	platform.Shape.Box = server.ShapeBox{Width: 40, Height: 40}
	platform.Shape.Box.Calc()

	check := func(world *server.Server) {
		t.Helper()
		typ := func(name string) uint16 { return uint16(world.Types.IndByID(name)) }
		flame := &server.Object{TypeInd: 100, Collide: callback, ObjClass: object.ClassFire, ObjFlags: object.FlagAllowOverlap}
		powder := &server.Object{TypeInd: typ("BlackPowder"), Collide: callback, ObjFlags: object.FlagAllowOverlap}
		if got := canObjectsCollide_548360(flame, powder, world); got != 1 {
			t.Errorf("BlackPowder %d failed its fire exception", powder.TypeInd)
		}
		low := &server.Object{TypeInd: 100, Collide: callback, ObjFlags: object.FlagBelow}
		air := &server.Object{TypeInd: typ("Trigger"), Collide: callback, ObjFlags: object.FlagAirborne}
		if got := canObjectsCollide_548360(low, air, world); got != 1 {
			t.Errorf("Trigger %d failed its elevation exception", air.TypeInd)
		}
		glyph := &server.Object{TypeInd: 100, Collide: objectCollideIDs.Pentagram}
		hand := &server.Object{TypeInd: typ("TelekinesisHand"), Collide: callback}
		if got := canObjectsCollide_548360(glyph, hand, world); got != 0 {
			t.Errorf("TelekinesisHand %d collided with a pentagram", hand.TypeInd)
		}
		if !world.Objs.InitHigh(2) {
			t.Fatal("initialize elevator fixtures")
		}
		fist := world.Objs.NewObject(&server.ObjectType{})
		if fist == nil {
			t.Fatal("allocate SmallFist")
		}
		fist.TypeInd, fist.NextPosition, fist.Elevation = typ("SmallFist"), pos, 24
		fist.Shape.Kind = server.ShapeKindCircle
		fist.Shape.Circle.Radius = 3
		collideElevator(platform, fist, true, world)
		if fist.Elevation != 24 || fist.Flags().Has(object.FlagOnObject) {
			t.Errorf("the elevator lifted SmallFist %d to %g", fist.TypeInd, fist.Elevation)
		}
		shaft := world.Objs.NewObject(&server.ObjectType{})
		if shaft == nil {
			t.Fatal("allocate elevator shaft")
		}
		shaft.NextPosition, shaft.Shape = pos, platform.Shape
		shaft.UpdateData = unsafe.Pointer(&server.ElevatorShaftUpdateData{})
		shaft.SetElevatorLink(platform)
		fist.Elevation, fist.ObjFlags = -40, object.FlagInHole
		collideElevatorShaft(shaft, fist, world)
		if fist.Elevation != -40 || fist.ObjFlags != object.FlagInHole {
			t.Errorf("the shaft lifted SmallFist %d to %g", fist.TypeInd, fist.Elevation)
		}
		fist.TypeInd, fist.Elevation, fist.ObjFlags = 100, 24, object.FlagInHole
		collideElevator(platform, fist, true, world)
		if fist.Elevation != 28 || !fist.Flags().Has(object.FlagOnObject) || fist.Flags().Has(object.FlagInHole) {
			t.Errorf("the elevator did not lift an ordinary passenger: height=%g flags=%#x", fist.Elevation, fist.ObjFlags)
		}
	}
	check(first)
	check(second)
	reload(first, true)
	check(first)
	if *trigger != 0 || *pairWords != ([2]uint32{}) || *elevatorWords != ([5]uint32{}) {
		t.Error("typed collision checks wrote to the ABI cache")
	}
}
