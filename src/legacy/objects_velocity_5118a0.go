package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

const velocityFlameTypesOffset_81B028 = 0x81B028 - 0x5D4594

var objectsVelocityRuntime5118A0 = defaultObjectsVelocityRuntime5118A0

func defaultObjectsVelocityRuntime5118A0(world *server.Server) server.ObjectsVelocityRuntime5118A0 {
	queue := pendingCollisionQueueInWorld(world)
	hits := collisionHitsInWorld(world)
	var cache *[10]uint32
	if world == nil {
		cache = memmap.PtrT[[10]uint32](0x5D4594, velocityFlameTypesOffset_81B028)
	} else {
		cache = world.Types.VelocityFlameTypes_81B028()
	}
	currentWorld := func() *server.Server {
		if world == nil {
			return GetServer().S()
		}
		return world
	}
	return server.ObjectsVelocityRuntime5118A0{
		Cache:  cache,
		Lookup: func(name string) int32 { return int32(currentWorld().Types.IndByID(name)) },
		First:  queue.Head,
		Next: func(o *server.Object) *server.Object {
			next, _ := queue.Next(o)
			return next
		},
		Prepare: func(o *server.Object) { prepareObjectCollisionInWorld_5481C0(o, world) },
		Springs: func() { Nox_xxx_updateSprings_5113A0() },
		Action: func(o *server.Object, action int32) int32 {
			return int32(bool2int(o.UpdateDataMonster().HasAction(ai.ActionType(action))))
		},
		Buff: unitBuffTestLegacy4FF350,
		Trace: func(ray *types.Rectf, flags byte) int32 {
			return int32(bool2int(currentWorld().MapTraceRay(ray.Min, ray.Max, server.MapTraceFlags(flags))))
		},
		Tile: func(point *types.Pointf) int32 { return tileFromPointInWorld411160(point, world) },
		Collision: func(o *server.Object, kind uintptr, normal *types.Pointf) {
			hits.Add_548630(o, nil, server.CollisionContactKind(kind), normal)
		},
		Sync:   (*server.Object).NeedSync,
		Coords: func(o *server.Object) { o.UpdateColliderAtCurrentPosition_4E7290() },
		Move:   func(o *server.Object) { Nox_xxx_moveUpdateSpecial_517970(o) },
	}
}

func Nox_xxx_updateObjectsVelocity_5118A0(step float32) {
	updateObjectsVelocity5118A0(step)
}

func UpdateWorldObjectsVelocity_5118A0(world *server.Server, step float32, updateSprings func(), reindex func(*server.Object)) {
	runtime := objectsVelocityRuntime5118A0(world)
	runtime.Springs, runtime.Move = updateSprings, reindex
	server.UpdateObjectsVelocity5118A0(step, runtime)
}

func updateObjectsVelocity5118A0(step float32) int32 {
	return server.UpdateObjectsVelocity5118A0(step, objectsVelocityRuntime5118A0(nil))
}
