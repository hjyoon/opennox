package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

var objectsVelocityRuntime5118A0 = defaultObjectsVelocityRuntime5118A0

func defaultObjectsVelocityRuntime5118A0() server.ObjectsVelocityRuntime5118A0 {
	return server.ObjectsVelocityRuntime5118A0{
		Cache:  (*[10]uint32)(unsafe.Pointer(memmap.PtrUint32(0x5D4594, 2386580))),
		Lookup: func(name string) int32 { return int32(GetServer().S().Types.IndByID(name)) },
		First:  pendingCollisionQueue537580.Head,
		Next: func(o *server.Object) *server.Object {
			next, _ := pendingCollisionQueue537580.Next(o)
			return next
		},
		Prepare: prepareObjectCollision5481C0,
		Springs: func() { Nox_xxx_updateSprings_5113A0() },
		Action: func(o *server.Object, action int32) int32 {
			return int32(bool2int(o.UpdateDataMonster().HasAction(ai.ActionType(action))))
		},
		Buff: unitBuffTestLegacy4FF350,
		Trace: func(ray *types.Rectf, flags byte) int32 {
			return int32(bool2int(GetServer().S().MapTraceRay(ray.Min, ray.Max, server.MapTraceFlags(flags))))
		},
		Tile: tileFromPointNative411160,
		Collision: func(o *server.Object, kind uintptr, normal *types.Pointf) {
			addCollisionRecord_548630(o, nil, collisionContactKind(kind), normal)
		},
		Sync:   (*server.Object).NeedSync,
		Coords: func(o *server.Object) { o.UpdateColliderAtCurrentPosition_4E7290() },
		Move:   func(o *server.Object) { Nox_xxx_moveUpdateSpecial_517970(o) },
	}
}

func Nox_xxx_updateObjectsVelocity_5118A0(step float32) {
	updateObjectsVelocity5118A0(step)
}

func UpdateWorldObjectsVelocity_5118A0(world *server.Server, step float32) {
	runtime := objectsVelocityRuntime5118A0()
	runtime.Tile = func(point *types.Pointf) int32 {
		return tileFromPointInWorld411160(point, world)
	}
	server.UpdateObjectsVelocity5118A0(step, runtime)
}

func updateObjectsVelocity5118A0(step float32) int32 {
	return server.UpdateObjectsVelocity5118A0(step, objectsVelocityRuntime5118A0())
}
