package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

const mapGenMonsterSpread522810 float32 = 0.95

func mapGenPointOccupied5227B0(head uint32, point *types.Pointf, resolve func(uint32) *mapGenOccupiedRect5227B0) bool {
	for head != 0 {
		rect := resolve(head)
		if rect == nil {
			return false
		}
		b := rect.bounds
		// The original upper-bound branch accepts an unordered comparison.
		if point.X >= b.min.x && !(point.X > b.max.x) && point.Y >= b.min.y && !(point.Y > b.max.y) {
			return true
		}
		head = rect.next
	}
	return false
}

func mapGenPointOffset5226D0(offset float64, scale, center float32) float32 {
	scaled := mulX87Float32Memory(offset, scale)
	return storeFloat32TowardZero(addX87Float32Memory(scaled, center))
}

func mapGenRoomHalfSum5226D0(a, b float32) float32 {
	value := addX87Float32Memory(loadX87Float32(a), b)
	return storeFloat32TowardZero(mulX87Float32Memory(value, 0.5))
}

func mapGenRoomHalfDifference5226D0(a, b float32) float32 {
	value := subX87Float32Memory(loadX87Float32(a), b)
	return storeFloat32TowardZero(mulX87Float32Memory(value, 0.5))
}

func mapGenFindFreePoint5226D0(bounds mapgenRectBounds, scale float32, point *types.Pointf,
	random func(float32, float32) float64, occupied func(*types.Pointf) bool) bool {
	centerX := mapGenRoomHalfSum5226D0(bounds.min.x, bounds.max.x)
	centerY := mapGenRoomHalfSum5226D0(bounds.min.y, bounds.max.y)
	halfWidth := mapGenRoomHalfDifference5226D0(bounds.max.x, bounds.min.x)
	halfHeight := mapGenRoomHalfDifference5226D0(bounds.max.y, bounds.min.y)
	for i := 0; i < 10; i++ {
		point.X = mapGenPointOffset5226D0(random(-halfWidth, halfWidth), scale, centerX)
		point.Y = mapGenPointOffset5226D0(random(-halfHeight, halfHeight), scale, centerY)
		if !occupied(point) {
			return true
		}
	}
	return false
}

type mapGenRoomMonsterRuntime522810 struct {
	find           func(float32, *types.Pointf) bool
	selectType     func()
	place          func(*types.Pointf) *server.Object
	angle          func(*types.Pointf) int
	directionIndex func(int) int
	orient         func(*server.Object, int)
}

func mapGenSpawnRoomMonster522810(bounds mapgenRectBounds, rt mapGenRoomMonsterRuntime522810) *server.Object {
	centerX := mapGenRoomHalfSum5226D0(bounds.max.x, bounds.min.x)
	centerY := mapGenRoomHalfSum5226D0(bounds.max.y, bounds.min.y)
	var point types.Pointf
	if !rt.find(mapGenMonsterSpread522810, &point) {
		return nil
	}
	rt.selectType()
	spawned := rt.place(&point)
	if spawned != nil && spawned.Class().Has(object.ClassMonster) {
		// GAME.EXE 00522876–0052288F subtracts the final point and stores both axes.
		direction := types.Pointf{
			X: subX87Float32MemoryAndStore(centerX, point.X),
			Y: subX87Float32MemoryAndStore(centerY, point.Y),
		}
		rt.orient(spawned, rt.directionIndex(rt.angle(&direction)))
	}
	return spawned
}

func mapGenOrientObject527C60(unit *server.Object, direction int32,
	reduce func(int32) int32, angle func(int32) int32) bool {
	if unit == nil || unit.UpdateData == nil {
		return false
	}
	if unit.Class().Has(object.ClassMonster) {
		update := unit.UpdateDataMonster()
		facing := angle(reduce(direction))
		update.HomeDirection = uint32(facing)
		unit.FacingDirection = server.Dir16(facing)
		return true
	}
	if !unit.Class().Has(object.ClassDoor) {
		return false
	}
	var facing int32
	switch direction {
	case 1:
		facing = 0
	case 3:
		facing = 24
	case 5:
		facing = 8
	case 7:
		facing = 16
	default:
		return false
	}
	update := unit.UpdateDataDoor()
	update.CurrentDirection = facing
	update.TargetDirection = facing
	update.SyncedDirection = facing
	return true
}

func mapGenRoomBounds5226D0(room *mapgenRoomGeometry) mapgenRectBounds {
	raw := room.bounds
	return mapgenRectBounds{
		min: mapgenWorldPoint{x: math.Float32frombits(uint32(raw[0])), y: math.Float32frombits(uint32(raw[1]))},
		max: mapgenWorldPoint{x: math.Float32frombits(uint32(raw[2])), y: math.Float32frombits(uint32(raw[3]))},
	}
}

func mapGenRoomOccupied5227B0(room *mapgenRoomRecord, point *types.Pointf) bool {
	return mapGenPointOccupied5227B0(room.occupiedRects, point, mapGenResolveOccupiedRect)
}

func mapgenFindRoomPoint(room *mapgenRoomRecord, scale float32, point *types.Pointf) bool {
	if room == nil || point == nil {
		return false
	}
	return mapGenFindFreePoint5226D0(mapGenRoomBounds5226D0(&room.mapgenRoomGeometry), scale, point, mapgenRandomFloat_526BC0,
		func(point *types.Pointf) bool { return mapGenRoomOccupied5227B0(room, point) })
}

func spawnMapgenRoomMonster(room *mapgenRoomRecord, name string, world *server.Server) *server.Object {
	return mapGenSpawnRoomMonster522810(mapGenRoomBounds5226D0(&room.mapgenRoomGeometry), mapGenRoomMonsterRuntime522810{
		find: func(scale float32, point *types.Pointf) bool {
			return mapgenFindRoomPoint(room, scale, point)
		},
		selectType: func() { selectMapgenObjectTypeByName_527940(name, world) },
		place: func(point *types.Pointf) *server.Object {
			return spawnMapgenObject((*mapgenWorldPoint)(unsafe.Pointer(point)), world)
		},
		angle:          func(direction *types.Pointf) int { return int(server.DirFromVec(*direction)) },
		directionIndex: func(angle int) int { return int(server.DirectionOctant509EA0(int32(angle))) },
		orient:         func(unit *server.Object, direction int) { orientMapgenObject(unit, int32(direction)) },
	})
}

func orientMapgenObject(unit *server.Object, direction int32) bool {
	return mapGenOrientObject527C60(unit, direction, mapgenOrientationDirection_4D3FF0, func(index int32) int32 {
		return int32(server.DirectionIndexToAngle509E90(index))
	})
}

func mapgenOrientationDirection_4D3FF0(direction int32) int32 {
	directions := [...]int32{3, 0, 1, 6, -1, 2, 7, 8, 5}
	if direction < 0 || int(direction) >= len(directions) {
		return -1
	}
	return directions[direction]
}
