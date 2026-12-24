package legacy

import (
	"fmt"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestWallCollisionUsesMovingWorld_548100(t *testing.T) {
	InitBlobData()
	movingWorld := newMapgenTestWallGrid(t)
	otherWorld := newMapgenTestWallGrid(t) // The active legacy lookup now points here.
	if !movingWorld.Objs.InitHigh(4) {
		t.Fatal("initialize objects")
	}
	t.Cleanup(movingWorld.Objs.FreeObjects)
	initCollisionRecordsFixture(t)
	unit := movingWorld.Objs.NewObject(&server.ObjectType{})
	if unit == nil || unit.Server() != movingWorld {
		t.Fatal("create a unit in the moving world")
	}
	unit.ObjClass = object.ClassMonster
	unit.Shape.Kind = server.ShapeKindCircle
	unit.Shape.Circle.Radius = 7
	unit.Mass = 1
	unit.WorldPosition, unit.NextPosition = types.Ptf(357, 355), types.Ptf(357, 355)
	unit.CollisionBoundsMin, unit.CollisionBoundsMax = types.Ptf(350, 348), types.Ptf(364, 362)
	hitCount := 0
	unit.Collide = unsafe.Pointer(new(byte))
	server.RegisterObjectCollideGo(fmt.Sprintf("world wall fixture %p", unit.Collide), unit.Collide,
		func(first, peer *server.Object, _ unsafe.Pointer) {
			if first != unit || peer != nil {
				t.Errorf("wall hit = (%p, %p), want (%p, nil)", first, peer, unit)
			}
			hitCount++
		}, 0)

	pos := image.Pt(15, 15)
	var secrets [2]*server.SecretWall
	for i, world := range [2]*server.Server{movingWorld, otherWorld} {
		w := world.Walls.CreateAtGrid(pos)
		if w == nil {
			t.Fatal("create a secret wall")
		}
		w.Direction = byte(server.WallDirCross)
		secret, free := alloc.NewHigh(server.SecretWall{})
		if secret == nil {
			t.Fatal("create a secret wall state record")
		}
		t.Cleanup(free)
		*secret = server.SecretWall{
			GridX: int32(pos.X), GridY: int32(pos.Y), Wall: w,
			State: server.SecretWallClosed, Flags: server.SecretWallFlagOpensOnTouch,
		}
		w.AttachSecret(secret, 0)
		secrets[i] = secret
	}

	for _, fixture := range []struct {
		name    string
		kind    server.ShapeKind
		collide func(*server.Object, *server.Server)
	}{
		{"circle", server.ShapeKindCircle, collideCircleWithWall},
		{"box", server.ShapeKindBox, collideBoxWithWall},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			hitCount = 0
			movingWorld.CollisionHits.Reset_5486D0()
			for i := range secrets {
				secrets[i].State = server.SecretWallClosed
			}
			unit.Shape.Kind = fixture.kind
			unit.Shape.Box = server.ShapeBox{Width: 16, Height: 16}
			unit.Shape.Box.Calc()
			unit.PreviousPosition = types.Ptf(362, 348)
			fixture.collide(unit, movingWorld)
			abiCollisionHits548630.Resolve_548740(nil, nil)
			if hitCount != 0 {
				t.Fatal("typed wall contact entered the ABI pool")
			}
			movingWorld.CollisionHits.Resolve_548740(nil, nil)
			if hitCount != 1 {
				t.Fatalf("wall contacts = %d, want 1", hitCount)
			}
			if secrets[0].State != server.SecretWallOpening || secrets[1].State != server.SecretWallClosed {
				t.Errorf("moving world's wall state=%d, unrelated world's wall state=%d", secrets[0].State, secrets[1].State)
			}
		})
	}
}

func TestCircleWallGameBallUsesWorldTypeTable_550480(t *testing.T) {
	first, second := server.New(nil, nil, nil), server.New(nil, nil, nil)
	t.Cleanup(first.Close)
	t.Cleanup(second.Close)
	t.Cleanup(first.Types.Free)
	t.Cleanup(second.Types.Free)
	first.Types.Free()
	second.Types.Free()
	load := func(world *server.Server, names ...string) {
		t.Helper()
		for _, name := range names {
			if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
		}
	}
	load(first, "GameBall", "CircleWallBallProbe")
	load(second, "CircleWallBallProbe", "GameBall")
	firstCheck := circleWallRuntimeNative54FEF0(first).IsGameBall
	secondCheck := circleWallRuntimeNative54FEF0(second).IsGameBall
	probe := &server.Object{TypeInd: uint16(first.Types.IndByID("GameBall"))}
	if probe.TypeInd == 0 || !firstCheck(probe) || secondCheck(probe) {
		t.Fatalf("GameBall index %d was not resolved separately for both worlds", probe.TypeInd)
	}
	first.Types.Free()
	load(first, "CircleWallBallProbe", "GameBall")
	if firstCheck(probe) {
		t.Error("reloading the type table kept the old GameBall index")
	}
	probe.TypeInd = uint16(first.Types.IndByID("GameBall"))
	if !firstCheck(probe) || !secondCheck(probe) {
		t.Errorf("new GameBall index %d was not recognized", probe.TypeInd)
	}
}
