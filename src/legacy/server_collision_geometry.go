package legacy

import (
	"image"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func addPairCollision(first, second *server.Object, normal types.Pointf) {
	addCollisionRecord_548630(first, second, collisionWallContact, &normal)
}

func addWallCollision(first *server.Object, impulse types.Pointf) {
	addCollisionRecord_548630(first, nil, collisionWallContact, &impulse)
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
		AddCollision: addPairCollision,
		Wake:         QueueObjectCollision_537610,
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
		IsGameBall:   isGameBall_550480,
		AddCollision: addWallCollision,
		OpenSecret:   touchSecretWall548100,
	}
}

func touchSecretWall548100(grid image.Point, obj *server.Object) {
	w := GetServer().S().Walls.GetWallAtGrid(grid)
	if w == nil || !w.WallFlags.Has(wall.FlagSecret) || !obj.ObjClass.HasAny(object.MaskUnits) {
		return
	}
	secret := w.Secret()
	if secret == nil || secret.State != server.SecretWallClosed || secret.Flags&server.SecretWallFlagOpensOnTouch == 0 {
		return
	}
	secret.State = server.SecretWallOpening
	secret.SlideProgress = 0
	GetServer().S().PlaySecretWallMotionSound(w, true, secret.MotionSoundCenter_548170())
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
	if canObjectsCollide_548360(moving, candidate) == 0 {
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

const (
	collisionBlackPowderTypeOffset_834624     = 0x834624 - 0x5D4594
	collisionTelekinesisHandTypeOffset_834628 = 0x834628 - 0x5D4594
	gameBallTypeOffset_834B20                 = 0x834B20 - 0x5D4594
	elevatorCollisionTypesOffset_834B24       = 0x834B24 - 0x5D4594
	elevatorCollisionTypesReadyOffset_834B34  = 0x834B34 - 0x5D4594
)

func canObjectsCollide_548360(first, second *server.Object) int32 {
	const (
		doorPassThroughFlags     = object.FlagBelow | object.FlagAllowOverlap
		collisionDisabledFlags   = object.FlagDestroyed | object.FlagNoCollide
		pathTraversalClasses     = object.ClassTransporter | object.ClassHole | object.ClassElevator | object.ClassElevatorShaft
		lowObjectFlags           = object.FlagBelow | object.FlagShort
		aboveGroundFlags         = object.FlagAirborne | object.FlagFalling
		sameClassCollisionExempt = object.ClassDoor | object.ClassElevator | object.ClassElevatorShaft
	)
	if legacyWords.collisionTriggerType_834620 == 0 {
		legacyWords.collisionTriggerType_834620 = legacyUint32(GetServer().S().Types.IndByID("Trigger"))
		*memmap.PtrUint32(0x5D4594, collisionBlackPowderTypeOffset_834624) = uint32(GetServer().S().Types.IndByID("BlackPowder"))
		*memmap.PtrUint32(0x5D4594, collisionTelekinesisHandTypeOffset_834628) = uint32(GetServer().S().Types.IndByID("TelekinesisHand"))
	}
	telekinesisHandType := memmap.Uint32(0x5D4594, collisionTelekinesisHandTypeOffset_834628)
	firstCollide, secondCollide := first.Collide, second.Collide
	pentagramCollide := objectCollideIDs.Pentagram
	if firstCollide == pentagramCollide && uint32(second.TypeInd) == telekinesisHandType ||
		secondCollide == pentagramCollide && uint32(first.TypeInd) == telekinesisHandType {
		return 0
	}
	firstClass, secondClass := first.ObjClass, second.ObjClass
	if firstClass.Has(object.ClassDoor) && second.Flags().HasAny(doorPassThroughFlags) ||
		secondClass.Has(object.ClassDoor) && first.Flags().HasAny(doorPassThroughFlags) {
		return 0
	}
	firstFlags, secondFlags := first.Flags(), second.Flags()
	if firstFlags.HasAny(collisionDisabledFlags) || secondFlags.HasAny(collisionDisabledFlags) || first == second || firstCollide == nil || secondCollide == nil {
		return 0
	}
	if firstClass.Has(object.ClassMonster) && firstFlags.Has(object.FlagAirborne) && secondClass.HasAny(pathTraversalClasses) {
		return monsterPathTraversalContainsObject_5485B0(first, second)
	}
	if secondClass.Has(object.ClassMonster) && secondFlags.Has(object.FlagAirborne) && firstClass.HasAny(pathTraversalClasses) {
		return monsterPathTraversalContainsObject_5485B0(second, first)
	}
	blackPowderType := memmap.Uint32(0x5D4594, collisionBlackPowderTypeOffset_834624)
	if firstClass.Has(object.ClassFire) && uint32(second.TypeInd) == blackPowderType ||
		secondClass.Has(object.ClassFire) && uint32(first.TypeInd) == blackPowderType {
		return 1
	}
	if firstFlags.Has(object.FlagAllowOverlap) && secondFlags.Has(object.FlagAllowOverlap) ||
		firstClass.Has(object.ClassDoor) && secondFlags.Has(object.FlagAllowOverlap) ||
		secondClass.Has(object.ClassDoor) && firstFlags.Has(object.FlagAllowOverlap) {
		return 0
	}
	triggerType := uint32(legacyWords.collisionTriggerType_834620)
	if uint32(first.TypeInd) != triggerType && uint32(second.TypeInd) != triggerType &&
		(firstFlags.HasAny(lowObjectFlags) && secondFlags.HasAny(aboveGroundFlags) ||
			secondFlags.HasAny(lowObjectFlags) && firstFlags.HasAny(aboveGroundFlags)) {
		return 0
	}
	if (firstClass & secondClass).HasAny(sameClassCollisionExempt) ||
		firstFlags.Has(object.FlagNoCollideOwner) && server.UnitsHaveSameTeam4EC520(first, second) {
		return 0
	}
	return 1
}

func isGameBall_550480(obj *server.Object) bool {
	gameBallType := memmap.PtrUint32(0x5D4594, gameBallTypeOffset_834B20)
	if *gameBallType == 0 {
		*gameBallType = uint32(GetServer().S().Types.IndByID("GameBall"))
	}
	return uint32(obj.TypeInd) == *gameBallType
}

func initElevatorCollisionTypes_551BF0() {
	for index, typeName := range [...]string{"SmallFist", "MediumFist", "LargeFist", "Meteor"} {
		*memmap.PtrUint32(0x5D4594, elevatorCollisionTypesOffset_834B24+4*uintptr(index)) = uint32(GetServer().S().Types.IndByID(typeName))
	}
	*memmap.PtrUint32(0x5D4594, elevatorCollisionTypesReadyOffset_834B34) = 1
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
