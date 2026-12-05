package legacy

import (
	"image"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func addPairCollision(first, second *server.Object, normal types.Pointf) {
	Nox_xxx_collSysAddCollision_548630(first, uintptr(second.CObj()), normal)
}

func addWallCollision(first *server.Object, impulse types.Pointf) {
	Nox_xxx_collSysAddCollision_548630(first, 0, impulse)
}

func collideBoxWithWall(obj *server.Object) {
	GetServer().S().BoxWallCollision5504B0(obj, collisionSpringNative5488B0, addWallCollision, touchSecretWall548100)
}

func collideDoorWithBox(door, box *server.Object, moveBox int32) {
	GetServer().S().DoorBoxCollision551250(door, box, moveBox, collisionSpringNative5488B0,
		addPairCollision, QueueObjectCollision_537610, game5EnqueueDoor)
}

func collideDoorWithCircle(door, circle *server.Object, moveCircle int32) {
	GetServer().S().DoorCircleCollision5488B0(door, circle, moveCircle, collisionSpringNative5488B0,
		addPairCollision, QueueObjectCollision_537610, game5EnqueueDoor)
}

func collideBoxes(first, second *server.Object) {
	GetServer().S().BoxBoxCollision550F80(first, second, collisionPushScaleNative550F80, addPairCollision, QueueObjectCollision_537610)
}

func collideElevator(elevator, candidate *server.Object, candidateMoves bool) {
	GetServer().S().ElevatorCollision551AE0(elevator, candidate, candidateMoves, elevatorCollisionTypeNative551BF0,
		func(circle, box *server.Object, moveBox bool) {
			collideCircleWithBox(circle, box, int32(bool2int(moveBox)))
		},
		collideBoxes,
	)
}

func collideElevatorShaft(shaft, candidate *server.Object) {
	GetServer().S().ElevatorShaftCollision551C40(shaft, candidate, elevatorCollisionTypeNative551BF0)
}

func collideCircleWithBox(circle, box *server.Object, moveBox int32) {
	server.CircleBoxCollision54AD50(circle, box, moveBox, circleCollisionRuntimeNative550D00())
}

func collideCircles(first, second *server.Object) {
	server.CircleCircleCollision550D00(first, second, circleCollisionRuntimeNative550D00())
}

func collideCircleWithWall(obj *server.Object) {
	server.CircleWallCollision54FEF0(obj, circleWallRuntimeNative54FEF0())
}

func circleCollisionDirection550D00(box bool) types.Pointf {
	direction := uintptr(commonRandomInt(0, 3))
	offset := uintptr(292784)
	if box {
		offset = 289928
	}
	return types.Ptf(memmap.Float32(0x587000, offset+8*direction), memmap.Float32(0x587000, offset+8*direction+4))
}

func circleCollisionRuntimeNative550D00() server.CircleCollisionRuntime550D00 {
	return server.CircleCollisionRuntime550D00{
		PushScale: collisionPushScaleNative550F80, RandomDirection: circleCollisionDirection550D00,
		Trace: func(first, second types.Pointf) bool {
			return GetServer().S().MapTraceRay(first, second, 0)
		},
		AddCollision: func(first, second *server.Object, normal types.Pointf) {
			Nox_xxx_collSysAddCollision_548630(first, uintptr(second.CObj()), normal)
		},
		Wake: QueueObjectCollision_537610,
	}
}

// The eleven wall definitions read by GAME.EXE at 0x550068.
var circleWallDefinitions54FFC0 = [...]server.CircleWallDefinition54FFC0{
	{NegativeSlopePresent: 1, NegativeSlopeMaxOffset: 23},
	{PositiveSlopePresent: 1, PositiveSlopeMaxOffset: 23},
	{
		PositiveSlopePresent: 1, PositiveSlopeMaxOffset: 23,
		NegativeSlopePresent: 1, NegativeSlopeMaxOffset: 23,
	},
	{
		PositiveSlopePresent: 1, PositiveSlopeMaxOffset: 11.5,
		NegativeSlopePresent: 1, NegativeSlopeMaxOffset: 23,
	},
	{
		PositiveSlopePresent: 1, PositiveSlopeMaxOffset: 23,
		NegativeSlopePresent: 1, NegativeSlopeMinOffset: 11.5, NegativeSlopeMaxOffset: 23,
	},
	{
		PositiveSlopePresent: 1, PositiveSlopeMinOffset: 11.5, PositiveSlopeMaxOffset: 23,
		NegativeSlopePresent: 1, NegativeSlopeMaxOffset: 23,
	},
	{
		PositiveSlopePresent: 1, PositiveSlopeMaxOffset: 23,
		NegativeSlopePresent: 1, NegativeSlopeMaxOffset: 11.5,
	},
	{
		PositiveSlopePresent: 1, PositiveSlopeMaxOffset: 11.5,
		NegativeSlopePresent: 1, NegativeSlopeMinOffset: 11.5, NegativeSlopeMaxOffset: 23,
	},
	{
		PositiveSlopePresent: 1, PositiveSlopeMinOffset: 11.5, PositiveSlopeMaxOffset: 23,
		NegativeSlopePresent: 1, NegativeSlopeMinOffset: 11.5, NegativeSlopeMaxOffset: 23,
	},
	{
		PositiveSlopePresent: 1, PositiveSlopeMinOffset: 11.5, PositiveSlopeMaxOffset: 23,
		NegativeSlopePresent: 1, NegativeSlopeMaxOffset: 11.5,
	},
	{
		PositiveSlopePresent: 1, PositiveSlopeMaxOffset: 11.5,
		NegativeSlopePresent: 1, NegativeSlopeMaxOffset: 11.5,
	},
}

func circleWallDefinitionNative54FFC0(index byte) server.CircleWallDefinition54FFC0 {
	return circleWallDefinitions54FFC0[index]
}

func circleWallRuntimeNative54FEF0() server.CircleWallRuntime54FEF0 {
	return server.CircleWallRuntime54FEF0{
		Spring: collisionSpringNative5488B0, Definition: circleWallDefinitionNative54FFC0,
		EdgeMask:     func(index byte) byte { return memmap.Uint8(0x587000, 292496+uintptr(index)) },
		WallType:     func(pos image.Point, flags byte) int8 { return GetServer().S().WallDirectionAt_57B500(pos, flags) },
		WallObject:   func(pos image.Point) *server.Wall { return GetServer().S().Walls.GetWallAtGrid(pos) },
		IsGameBall:   isGameBall550480,
		AddCollision: func(obj *server.Object, normal types.Pointf) { Nox_xxx_collSysAddCollision_548630(obj, 0, normal) },
		OpenSecret:   touchSecretWall548100,
	}
}

func touchSecretWall548100(grid image.Point, obj *server.Object) {
	w := GetServer().S().Walls.GetWallAtGrid(grid)
	if w == nil || w.WallFlags&4 == 0 || obj.ObjClass&6 == 0 {
		return
	}
	data := (*server.SecretWall)(w.ServerAttachment)
	if data == nil || data.State != 1 || data.Flags&server.SecretWallFlagOpensOnTouch == 0 {
		return
	}
	data.State = 4
	x := uint32(data.X)
	data.OpenDelay = 0
	y := uint32(data.Y)
	pos := types.Ptf(float32(float64(int32(23*x))+11.5), float32(float64(int32(23*y))+11.5))
	name := GetServer().S().Walls.DefByInd(int(w.TileIndex)).OpenSound()
	GetServer().S().Audio.EventPos(sound.ByName(name), pos, 0, 0)
}

func prepareObjectCollision5481C0(obj *server.Object) {
	obj.ExternalAccel = types.Pointf{}
	if obj.Flags()&0x60 != 0 {
		return
	}
	rect := types.Rectf{Min: obj.CollisionBoundsMin, Max: obj.CollisionBoundsMax}
	GetServer().S().Map.EachObjInRect(rect, func(candidate *server.Object) bool {
		dispatchObjectCollision548220(candidate, obj)
		return true
	})
	if obj.Flags()&8 == 0 {
		switch obj.Shape.Kind {
		case 2:
			collideCircleWithWall(obj)
		case 3:
			collideBoxWithWall(obj)
		}
	}
}

func dispatchObjectCollision548220(candidate, moving *server.Object) {
	if canObjectsCollide548360(moving, candidate) == 0 {
		return
	}
	switch {
	case moving.ObjClass&0x4000 != 0:
		collideElevator(moving, candidate, false)
	case candidate.ObjClass&0x4000 != 0:
		collideElevator(candidate, moving, true)
	case moving.ObjClass&0x8000 != 0:
		collideElevatorShaft(moving, candidate)
	case candidate.ObjClass&0x8000 != 0:
		collideElevatorShaft(candidate, moving)
	case moving.ObjClass&0x80 != 0:
		if candidate.Shape.Kind == 2 {
			collideDoorWithCircle(moving, candidate, 0)
		} else if candidate.Shape.Kind == 3 {
			collideDoorWithBox(moving, candidate, 0)
		}
	case moving.Shape.Kind == 2:
		if candidate.ObjClass&0x80 != 0 {
			collideDoorWithCircle(candidate, moving, 1)
		} else if candidate.Shape.Kind == 2 {
			collideCircles(moving, candidate)
		} else if candidate.Shape.Kind == 3 {
			collideCircleWithBox(moving, candidate, 0)
		}
	case moving.Shape.Kind == 3:
		if candidate.ObjClass&0x80 != 0 {
			collideDoorWithBox(candidate, moving, 1)
		} else if candidate.Shape.Kind == 2 {
			collideCircleWithBox(candidate, moving, 1)
		} else if candidate.Shape.Kind == 3 {
			collideBoxes(moving, candidate)
		}
	}
}

func canObjectsCollide548360(first, second *server.Object) int32 {
	if legacyWords.collisionTriggerType_834620 == 0 {
		legacyWords.collisionTriggerType_834620 = legacyUint32(GetServer().S().Types.IndByID("Trigger"))
		*memmap.PtrUint32(0x5D4594, 2490512) = uint32(GetServer().S().Types.IndByID("BlackPowder"))
		*memmap.PtrUint32(0x5D4594, 2490516) = uint32(GetServer().S().Types.IndByID("TelekinesisHand"))
	}
	telekinesis := memmap.Uint32(0x5D4594, 2490516)
	fc, sc := first.Collide, second.Collide
	pentagram := objectCollideIDs.Pentagram
	if fc == pentagram && uint32(second.TypeInd) == telekinesis || sc == pentagram && uint32(first.TypeInd) == telekinesis {
		return 0
	}
	fclass, sclass := first.ObjClass, second.ObjClass
	if fclass&0x80 != 0 && second.Flags()&9 != 0 || sclass&0x80 != 0 && first.Flags()&9 != 0 {
		return 0
	}
	ff, sf := first.Flags(), second.Flags()
	if ff&0x60 != 0 || sf&0x60 != 0 || first == second || fc == nil || sc == nil {
		return 0
	}
	if fclass&2 != 0 && ff&0x4000 != 0 && sclass&0xCC00 != 0 {
		return monsterPathTraversalContainsObject_5485B0(first, second)
	}
	if sclass&2 != 0 && sf&0x4000 != 0 && fclass&0xCC00 != 0 {
		return monsterPathTraversalContainsObject_5485B0(second, first)
	}
	powder := memmap.Uint32(0x5D4594, 2490512)
	if fclass&0x2000 != 0 && uint32(second.TypeInd) == powder || sclass&0x2000 != 0 && uint32(first.TypeInd) == powder {
		return 1
	}
	trigger := uint32(legacyWords.collisionTriggerType_834620)
	if ff&8 != 0 && sf&8 != 0 || fclass&0x80 != 0 && sf&8 != 0 || sclass&0x80 != 0 && ff&8 != 0 ||
		uint32(first.TypeInd) != trigger && uint32(second.TypeInd) != trigger && (ff&0x11 != 0 && sf&0x24000 != 0 || sf&0x11 != 0 && ff&0x24000 != 0) ||
		fclass&sclass&0xC080 != 0 || ff&0x400 != 0 && server.UnitsHaveSameTeam4EC520(first, second) {
		return 0
	}
	return 1
}

func isGameBall550480(obj *server.Object) bool {
	id := memmap.PtrUint32(0x5D4594, 2491788)
	if *id == 0 {
		*id = uint32(GetServer().S().Types.IndByID("GameBall"))
	}
	return uint32(obj.TypeInd) == *id
}

func initElevatorCollisionTypes551BF0() {
	for i, name := range [...]string{"SmallFist", "MediumFist", "LargeFist", "Meteor"} {
		*memmap.PtrUint32(0x5D4594, 2491792+4*uintptr(i)) = uint32(GetServer().S().Types.IndByID(name))
	}
	*memmap.PtrUint32(0x5D4594, 2491808) = 1
}

// monsterPathTraversalContainsObject_5485B0 looks up the candidate netcode
// in the monster's traversal list at PE32 +0x85C, with its count at +0x87C.
func monsterPathTraversalContainsObject_5485B0(monster, candidate *server.Object) int32 {
	if monster == nil || candidate == nil {
		return 0
	}
	ud := monster.UpdateDataMonster()
	for i := 0; i < int(ud.PathTraversalCount) && i < len(ud.PathTraversalNetCodes); i++ {
		if ud.PathTraversalNetCodes[i] == candidate.NetCode {
			return 1
		}
	}
	return 0
}
