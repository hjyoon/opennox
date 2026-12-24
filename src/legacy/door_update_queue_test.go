package legacy

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestDoorContactQueuesOriginalSwing_548B60(t *testing.T) {
	for _, tc := range []struct {
		name      string
		massBits  uint32
		fraction  int16
		direction int32
	}{
		{"below-one-step", 0x3e7fffff, 7, 0},
		{"at-one-step", 0x3e800000, 8, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initCollisionRecordsFixture(t)
			t.Cleanup(UpdateQueuedDoors_548B60)
			// Original direction entry 167 for fractional direction 7.
			rigidNativeTable(t, 192088+167*8, []byte{0xf8, 0xff, 0xff, 0xff, 0xf4, 0xff, 0xff, 0xff})
			world := new(server.Server)
			world.SetFrame(120)
			point := types.Ptf(200, 200)
			update := &server.DoorUpdateData{FractionalDir: 7}
			door := &server.Object{
				NetCode: 1, ObjClass: object.ClassDoor,
				NextPosition: point, UpdateData: unsafe.Pointer(update),
			}
			circle := &server.Object{NetCode: 2, NextPosition: point, Mass: math.Float32frombits(tc.massBits)}
			circle.Shape.Kind = server.ShapeKindCircle
			circle.Shape.Circle.Radius = 1.1
			wakeCount := 0
			hitCount := 0
			circle.Collide = unsafe.Pointer(new(byte))
			server.RegisterObjectCollideGo(fmt.Sprintf("door hinge fixture %p", circle.Collide), circle.Collide,
				func(first, second *server.Object, _ unsafe.Pointer) {
					if first != circle || second != door {
						t.Fatalf("hinge hit = (%p, %p), want (%p, %p)", first, second, circle, door)
					}
					hitCount++
				}, 0)

			world.DoorCircleCollision5488B0(door, circle, 0, nil, abiCollisionHits548630.AddPair, func(obj *server.Object) {
				if obj != door {
					t.Fatalf("woke %p, want door %p", obj, door)
				}
				wakeCount++
			}, queueDoorUpdate_548830)

			abiCollisionHits548630.Resolve_548740(func(_, _ *server.Object) {}, func(_ *server.Object) {})
			if hitCount != 1 || wakeCount != 1 || world.Objs.UpdatableList != door {
				t.Fatalf("hinge contact missed its collision, wake or update registration")
			}
			if got := math.Float32bits(update.AngularVelocity); got != tc.massBits || update.Queued != 1 || update.LastMoveFrame != 120 {
				t.Fatalf("queued contact = %+v, angular velocity bits %08x", *update, got)
			}
			UpdateQueuedDoors_548B60()
			if update.FractionalDir != tc.fraction || update.CurrentDirection != tc.direction ||
				update.Queued != 0 || update.AngularVelocity != 0 {
				t.Fatalf("resolved swing = %+v, want fraction %d and direction %d", *update, tc.fraction, tc.direction)
			}
		})
	}
}

func TestQueuedDoorSwingUsesSignedWordAndReleasesQueue_548B60(t *testing.T) {
	t.Cleanup(UpdateQueuedDoors_548B60)
	wrapped := &server.DoorUpdateData{FractionalDir: 32766, AngularVelocity: 2}
	unordered := &server.DoorUpdateData{FractionalDir: -12, AngularVelocity: float32(math.NaN())}
	alreadyQueued := &server.DoorUpdateData{FractionalDir: 7, AngularVelocity: 2, Queued: 2}
	for _, door := range []*server.DoorUpdateData{wrapped, nil, unordered, wrapped, alreadyQueued} {
		queueDoorUpdate_548830(door)
	}
	if len(queuedDoorUpdates_834A34) != 2 || legacyWords.doorUpdatePending_834A34 != 1 {
		t.Fatal("queue did not admit each new door once")
	}
	UpdateQueuedDoors_548B60()
	UpdateQueuedDoors_548B60()

	if wrapped.FractionalDir != -32766 || wrapped.CurrentDirection != 1 {
		t.Fatalf("signed WORD rotation = %d, direction %d", wrapped.FractionalDir, wrapped.CurrentDirection)
	}
	if unordered.FractionalDir != 244 || unordered.CurrentDirection != 30 {
		t.Fatalf("unordered rotation = %d, direction %d", unordered.FractionalDir, unordered.CurrentDirection)
	}
	for _, door := range []*server.DoorUpdateData{wrapped, unordered} {
		if door.Queued != 0 || door.AngularVelocity != 0 {
			t.Fatalf("drained door kept its queue flag or angular velocity: %+v", *door)
		}
	}
	if alreadyQueued.Queued != 2 || alreadyQueued.AngularVelocity != 2 || alreadyQueued.FractionalDir != 7 {
		t.Fatalf("queue processed an existing nonzero marker: %+v", *alreadyQueued)
	}
	if len(queuedDoorUpdates_834A34) != 0 || legacyWords.doorUpdatePending_834A34 != 0 {
		t.Fatal("queue stayed pending after the flush")
	}
	for _, door := range queuedDoorUpdates_834A34[:cap(queuedDoorUpdates_834A34)] {
		if door != nil {
			t.Fatal("queue retained a door in its reusable storage")
		}
	}
}
