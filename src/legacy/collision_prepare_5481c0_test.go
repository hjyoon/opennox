package legacy

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type collisionPrepareTestServer struct {
	Server
	world *server.Server
}

func (s *collisionPrepareTestServer) S() *server.Server { return s.world }

func TestPrepareObjectCollisionReadsLiveBounds_5481C0(t *testing.T) {
	initCollisionRecordsFixture(t)
	world := new(server.Server)
	world.Map.Init()
	t.Cleanup(world.Map.Free)

	collide := unsafe.Pointer(new(byte))
	makeCircle := func(code uint32, x, radius float32) *server.Object {
		pos := types.Ptf(x, 350)
		obj := &server.Object{
			NetCode: code, ObjFlags: object.FlagActive, Collide: collide,
			WorldPosition: pos, NextPosition: pos,
		}
		obj.Shape.Kind = server.ShapeKindCircle
		obj.Shape.Circle.Radius = radius
		obj.Shape.Circle.RadiusSquared = radius * radius
		obj.UpdateColliderAtNextPosition_4E7350()
		return obj
	}
	moving := makeCircle(1, 352, 7)
	moving.ObjFlags |= object.FlagAllowOverlap
	moving.ExternalAccel = types.Ptf(12, 34)
	near := makeCircle(2, 353, 4)
	laterInCell := makeCircle(3, 367, 4)
	unselectedCell := makeCircle(4, 430, 2)
	for _, obj := range []*server.Object{laterInCell, near, unselectedCell} {
		world.Map.AddObjectToIndex(obj)
	}

	oldServer := GetServer
	trigger := &legacyWords.collisionTriggerType_834620
	powder := memmap.PtrUint32(0x5D4594, collisionBlackPowderTypeOffset_834624)
	hand := memmap.PtrUint32(0x5D4594, collisionTelekinesisHandTypeOffset_834628)
	oldTrigger, oldPowder, oldHand := *trigger, *powder, *hand
	*trigger = 0
	t.Cleanup(func() {
		GetServer = oldServer
		*trigger, *powder, *hand = oldTrigger, oldPowder, oldHand
	})
	bridge := &collisionPrepareTestServer{world: world}
	requests := 0
	GetServer = func() Server {
		requests++
		if requests == 2 {
			// The first candidate's type lookup moves the bound after
			// 00517C10 has chosen the cells to scan.
			moving.Shape.Circle.Radius = 85
			moving.Shape.Circle.RadiusSquared = 85 * 85
			moving.UpdateColliderAtNextPosition_4E7350()
		}
		return bridge
	}

	var contacts []uint32
	server.RegisterObjectCollideGo(fmt.Sprintf("legacy preparation fixture %p", collide), collide,
		func(first, peer *server.Object, _ unsafe.Pointer) {
			if peer == moving {
				contacts = append(contacts, first.NetCode)
			}
		}, 0)
	prepareObjectCollision5481C0(moving)
	abiCollisionHits548630.Resolve_548740(func(_, _ *server.Object) {}, func(_ *server.Object) {})
	if want := []uint32{laterInCell.NetCode, near.NetCode}; !slices.Equal(contacts, want) {
		t.Fatalf("collision records = %v, want live bounds in the original cells %v", contacts, want)
	}
	if unselectedCell.RectVisitGenerations[0] != 0 {
		t.Fatal("the updated bounds expanded the selected cells")
	}
	if moving.ExternalAccel != (types.Pointf{}) {
		t.Fatalf("external acceleration = %v, want zero", moving.ExternalAccel)
	}
}
