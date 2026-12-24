package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func collideBoxWithWall(obj *server.Object, world *server.Server) {
	hits := collisionHitsInWorld(world)
	if world == nil {
		world = obj.Server()
	}
	if world == nil {
		world = GetServer().S()
	}
	world.BoxWallCollision5504B0(obj, collisionSpringNative5488B0, hits.AddWall, world.OpenSecretWallOnContact_548100)
}

func collideDoorWithBox(door, box *server.Object, moveBox int32, world *server.Server) {
	hits := collisionHitsInWorld(world)
	world, queue := doorSwingRuntime(world)
	world.DoorBoxCollision551250(door, box, moveBox, collisionSpringNative5488B0,
		hits.AddPair, QueueObjectCollision_537610, queue)
}

func collideDoorWithCircle(door, circle *server.Object, moveCircle int32, world *server.Server) {
	hits := collisionHitsInWorld(world)
	world, queue := doorSwingRuntime(world)
	world.DoorCircleCollision5488B0(door, circle, moveCircle, collisionSpringNative5488B0,
		hits.AddPair, QueueObjectCollision_537610, queue)
}

func collideBoxes(first, second *server.Object, world *server.Server) {
	hits := collisionHitsInWorld(world)
	if world == nil {
		world = GetServer().S()
	}
	world.BoxBoxCollision550F80(first, second, collisionPushScaleNative550F80, hits.AddPair, QueueObjectCollision_537610)
}

func collideElevator(elevator, candidate *server.Object, candidateMoves bool, world *server.Server) {
	mapWorld, typeIndex := elevatorCollisionRuntime(world)
	mapWorld.ElevatorCollision551AE0(elevator, candidate, candidateMoves, typeIndex,
		func(circle, box *server.Object, moveBox bool) {
			collideCircleWithBox(circle, box, int32(bool2int(moveBox)), world)
		},
		func(first, second *server.Object) {
			collideBoxes(first, second, world)
		},
	)
}

func collideElevatorShaft(shaft, candidate *server.Object, world *server.Server) {
	world, typeIndex := elevatorCollisionRuntime(world)
	world.ElevatorShaftCollision551C40(shaft, candidate, typeIndex)
}

func collideCircleWithBox(circle, box *server.Object, moveBox int32, world *server.Server) {
	server.CircleBoxCollision54AD50(circle, box, moveBox, circleCollisionRuntimeNative550D00(world))
}

func collideCircles(first, second *server.Object, world *server.Server) {
	server.CircleCircleCollision550D00(first, second, circleCollisionRuntimeNative550D00(world))
}

func collideCircleWithWall(obj *server.Object, world *server.Server) {
	hits := collisionHitsInWorld(world)
	if world == nil {
		world = obj.Server()
	}
	runtime := circleWallRuntimeNative54FEF0(world)
	runtime.AddCollision = hits.AddWall
	server.CircleWallCollision54FEF0(obj, runtime)
}

func circleCollisionDirection550D00(box bool, world *server.Server) types.Pointf {
	if world == nil {
		world = GetServer().S()
	}
	direction := uintptr(world.RandomInt415FA0(0, 3))
	offset := uintptr(292784)
	if box {
		offset = 289928
	}
	return types.Ptf(memmap.Float32(0x587000, offset+8*direction), memmap.Float32(0x587000, offset+8*direction+4))
}

func circleCollisionRuntimeNative550D00(world *server.Server) server.CircleCollisionRuntime550D00 {
	return server.CircleCollisionRuntime550D00{
		PushScale: collisionPushScaleNative550F80,
		RandomDirection: func(box bool) types.Pointf {
			return circleCollisionDirection550D00(box, world)
		},
		Trace: func(first, second types.Pointf) bool {
			mapWorld := world
			if mapWorld == nil {
				mapWorld = GetServer().S()
			}
			return mapWorld.MapTraceRay(first, second, 0)
		},
		AddCollision: collisionHitsInWorld(world).AddPair,
		Wake:         QueueObjectCollision_537610,
	}
}

const (
	circleWallDefinitionsOffset_5D37B8 = 0x5D37B8 - 0x587000
	circleWallEdgeMasksOffset_5CE690   = 0x5CE690 - 0x587000
	circleWallDefinitionStride         = 0x18
)

type circleWallDiagonalDefinition struct {
	present   byte    // PE32 +0x00.
	minOffset float32 // PE32 +0x04.
	maxOffset float32 // PE32 +0x08.
}

type circleWallDefinition struct {
	positive circleWallDiagonalDefinition // PE32 +0x00, read by GAME.EXE 00550068.
	negative circleWallDiagonalDefinition // PE32 +0x0C, read by GAME.EXE 00550169.
}

var (
	_ [circleWallDefinitionStride]byte = [unsafe.Sizeof(circleWallDefinition{})]byte{}
	_ [0x0C]byte                       = [unsafe.Offsetof(circleWallDefinition{}.negative)]byte{}
)

func circleWallDefinitionNative54FFC0(index byte) server.CircleWallDefinition54FFC0 {
	definition := memmap.PtrT[circleWallDefinition](0x587000, circleWallDefinitionsOffset_5D37B8+circleWallDefinitionStride*uintptr(index))
	return server.CircleWallDefinition54FFC0{
		PositiveSlopePresent:   definition.positive.present,
		PositiveSlopeMinOffset: definition.positive.minOffset,
		PositiveSlopeMaxOffset: definition.positive.maxOffset,
		NegativeSlopePresent:   definition.negative.present,
		NegativeSlopeMinOffset: definition.negative.minOffset,
		NegativeSlopeMaxOffset: definition.negative.maxOffset,
	}
}

func circleWallRuntimeNative54FEF0(world *server.Server) server.CircleWallRuntime54FEF0 {
	runtime := server.CircleWallRuntime54FEF0{
		Spring: collisionSpringNative5488B0, Definition: circleWallDefinitionNative54FFC0,
		EdgeMask:     func(index byte) byte { return memmap.Uint8(0x587000, circleWallEdgeMasksOffset_5CE690+uintptr(index)) },
		WallType:     func(pos image.Point, flags byte) int8 { return GetServer().S().WallDirectionAt_57B500(pos, flags) },
		WallObject:   func(pos image.Point) *server.Wall { return GetServer().S().Walls.GetWallAtGrid(pos) },
		IsGameBall:   isGameBall_550480,
		AddCollision: abiCollisionHits548630.AddWall,
		OpenSecret:   touchSecretWall548100,
	}
	if world != nil {
		runtime.WallType = world.WallDirectionAt_57B500
		runtime.WallObject = world.Walls.GetWallAtGrid
		runtime.IsGameBall = world.Types.IsWallCollisionGameBall_550480
		runtime.OpenSecret = world.OpenSecretWallOnContact_548100
	}
	return runtime
}

func touchSecretWall548100(grid image.Point, obj *server.Object) {
	GetServer().S().OpenSecretWallOnContact_548100(grid, obj)
}

func prepareObjectCollision5481C0(obj *server.Object) {
	prepareObjectCollisionInWorld_5481C0(obj, nil)
}

func prepareObjectCollisionInWorld_5481C0(obj *server.Object, world *server.Server) {
	obj.ExternalAccel = types.Pointf{}
	if obj.Flags().HasAny(object.FlagDestroyed | object.FlagNoCollide) {
		return
	}
	mapWorld := world
	if mapWorld == nil {
		mapWorld = GetServer().S()
	}
	mapWorld.Map.VisitObjectsInBounds_517C10(&obj.CollisionBoundsMin, &obj.CollisionBoundsMax, func(candidate *server.Object) {
		dispatchObjectCollision548220(candidate, obj, world)
	})
	if !obj.Flags().Has(object.FlagAllowOverlap) {
		switch obj.Shape.Kind {
		case server.ShapeKindCircle:
			collideCircleWithWall(obj, world)
		case server.ShapeKindBox:
			collideBoxWithWall(obj, world)
		}
	}
}

func dispatchObjectCollision548220(candidate, moving *server.Object, world *server.Server) {
	if canObjectsCollide_548360(moving, candidate, world) == 0 {
		return
	}
	switch {
	case moving.ObjClass&0x4000 != 0:
		collideElevator(moving, candidate, false, world)
	case candidate.ObjClass&0x4000 != 0:
		collideElevator(candidate, moving, true, world)
	case moving.ObjClass&0x8000 != 0:
		collideElevatorShaft(moving, candidate, world)
	case candidate.ObjClass&0x8000 != 0:
		collideElevatorShaft(candidate, moving, world)
	case moving.ObjClass&0x80 != 0:
		if candidate.Shape.Kind == 2 {
			collideDoorWithCircle(moving, candidate, 0, world)
		} else if candidate.Shape.Kind == 3 {
			collideDoorWithBox(moving, candidate, 0, world)
		}
	case moving.Shape.Kind == 2:
		if candidate.ObjClass&0x80 != 0 {
			collideDoorWithCircle(candidate, moving, 1, world)
		} else if candidate.Shape.Kind == 2 {
			collideCircles(moving, candidate, world)
		} else if candidate.Shape.Kind == 3 {
			collideCircleWithBox(moving, candidate, 0, world)
		}
	case moving.Shape.Kind == 3:
		if candidate.ObjClass&0x80 != 0 {
			collideDoorWithBox(candidate, moving, 1, world)
		} else if candidate.Shape.Kind == 2 {
			collideCircleWithBox(candidate, moving, 1, world)
		} else if candidate.Shape.Kind == 3 {
			collideBoxes(moving, candidate, world)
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

func collisionFilterTypes_548360(world *server.Server) server.CollisionFilterTypes548360 {
	if world != nil {
		return world.Types.CollisionFilterTypes_548360()
	}
	if legacyWords.collisionTriggerType_834620 == 0 {
		legacyWords.collisionTriggerType_834620 = legacyUint32(GetServer().S().Types.IndByID("Trigger"))
		*memmap.PtrUint32(0x5D4594, collisionBlackPowderTypeOffset_834624) = uint32(GetServer().S().Types.IndByID("BlackPowder"))
		*memmap.PtrUint32(0x5D4594, collisionTelekinesisHandTypeOffset_834628) = uint32(GetServer().S().Types.IndByID("TelekinesisHand"))
	}
	return server.CollisionFilterTypes548360{
		Trigger:         uint32(legacyWords.collisionTriggerType_834620),
		BlackPowder:     memmap.Uint32(0x5D4594, collisionBlackPowderTypeOffset_834624),
		TelekinesisHand: memmap.Uint32(0x5D4594, collisionTelekinesisHandTypeOffset_834628),
	}
}

func canObjectsCollide_548360(first, second *server.Object, world *server.Server) int32 {
	const (
		doorPassThroughFlags     = object.FlagBelow | object.FlagAllowOverlap
		collisionDisabledFlags   = object.FlagDestroyed | object.FlagNoCollide
		pathTraversalClasses     = object.ClassTransporter | object.ClassHole | object.ClassElevator | object.ClassElevatorShaft
		lowObjectFlags           = object.FlagBelow | object.FlagShort
		aboveGroundFlags         = object.FlagAirborne | object.FlagFalling
		sameClassCollisionExempt = object.ClassDoor | object.ClassElevator | object.ClassElevatorShaft
	)
	ids := collisionFilterTypes_548360(world)
	firstCollide, secondCollide := first.Collide, second.Collide
	pentagramCollide := objectCollideIDs.Pentagram
	if firstCollide == pentagramCollide && uint32(second.TypeInd) == ids.TelekinesisHand ||
		secondCollide == pentagramCollide && uint32(first.TypeInd) == ids.TelekinesisHand {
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
	if firstClass.Has(object.ClassFire) && uint32(second.TypeInd) == ids.BlackPowder ||
		secondClass.Has(object.ClassFire) && uint32(first.TypeInd) == ids.BlackPowder {
		return 1
	}
	if firstFlags.Has(object.FlagAllowOverlap) && secondFlags.Has(object.FlagAllowOverlap) ||
		firstClass.Has(object.ClassDoor) && secondFlags.Has(object.FlagAllowOverlap) ||
		secondClass.Has(object.ClassDoor) && firstFlags.Has(object.FlagAllowOverlap) {
		return 0
	}
	if uint32(first.TypeInd) != ids.Trigger && uint32(second.TypeInd) != ids.Trigger &&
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
