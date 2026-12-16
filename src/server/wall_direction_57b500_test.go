package server

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/wall"
)

func TestWallDirection57B500ClearsKeyHolderBeforeOrientation(t *testing.T) {
	s := newDirectedVisionMap(t)
	s.Types.byInd = []*ObjectType{nil, {ind: 1, id: "SilverKey"}}
	key := &Object{ObjClass: object.ClassKey, TypeInd: 1}
	holder := &Object{ObjClass: object.ClassMonster, InvFirstItem: key}
	update := &DoorUpdateData{LockCode: 1, CurrentDirection: 5, TargetDirection: 5, SyncedDirection: 7}
	door := &Object{ObjClass: object.ClassDoor, ObjSubClass: 4, UpdateData: unsafe.Pointer(update)}
	cell := image.Pt(10, 12)
	bucket, _ := wallArrayInd(cell)
	s.Walls.byPos[bucket] = &Wall{GridX: 10, GridY: 12, WallFlags: wall.FlagDoor, ServerAttachment: unsafe.Pointer(door)}

	// GAME.EXE 0057B57A clears the active key-holder flag before reaching
	// the subclass and direction checks. The inventory still holds the key.
	s.Doors.SetKeyHolder(holder)
	const requireLock = wallDirectionIncludeDoors | wallDirectionRequireLock
	if got := s.WallDirectionAt_57B500(cell, requireLock); got != -1 || s.Doors.keyHolderSet || holder.InvFirstItem != key {
		t.Fatalf("keyed door: orientation=%d key holder active=%t key=%p", got, s.Doors.keyHolderSet, holder.InvFirstItem)
	}
	door.ObjSubClass = 0
	if got := s.WallDirectionAt_57B500(cell, requireLock); got != 0 {
		t.Fatalf("direction after bypassing the keyed door = %d, want 0", got)
	}

	s.Doors.SetKeyHolder(holder)
	if got := s.WallDirectionAt_57B500(cell, wallDirectionIncludeDoors); got != 0 || !s.Doors.keyHolderSet {
		t.Fatalf("ordinary direction lookup: orientation=%d key holder active=%t", got, s.Doors.keyHolderSet)
	}
}
