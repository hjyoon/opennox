package server

import "math"

func (obj *Object) colliderKind4E7290() uint32 {
	return uint32(obj.Shape.Kind)
}

func (obj *Object) colliderCurrentXBits_4E7290() uint32 {
	return math.Float32bits(obj.WorldPosition.X)
}

func (obj *Object) colliderCurrentYBits_4E7290() uint32 {
	return math.Float32bits(obj.WorldPosition.Y)
}

func (obj *Object) colliderNextXBits_4E7350() uint32 {
	return math.Float32bits(obj.NextPosition.X)
}

func (obj *Object) colliderNextYBits_4E7350() uint32 {
	return math.Float32bits(obj.NextPosition.Y)
}

func (obj *Object) colliderRadiusBits4E7290() uint32 {
	return math.Float32bits(obj.Shape.Circle.Radius)
}

func (obj *Object) colliderBoxMinXBits4E7290() uint32 {
	return math.Float32bits(obj.Shape.Box.WestX)
}

func (obj *Object) colliderBoxMinYBits4E7290() uint32 {
	return math.Float32bits(obj.Shape.Box.NorthY)
}

func (obj *Object) colliderBoxMaxXBits4E7290() uint32 {
	return math.Float32bits(obj.Shape.Box.EastX)
}

func (obj *Object) colliderBoxMaxYBits4E7290() uint32 {
	return math.Float32bits(obj.Shape.Box.SouthY)
}

func (obj *Object) colliderStoreMinXBits4E7290(v uint32) {
	obj.CollisionBoundsMin.X = math.Float32frombits(v)
}

func (obj *Object) colliderStoreMinYBits4E7290(v uint32) {
	obj.CollisionBoundsMin.Y = math.Float32frombits(v)
}

func (obj *Object) colliderStoreMaxXBits4E7290(v uint32) {
	obj.CollisionBoundsMax.X = math.Float32frombits(v)
}

func (obj *Object) colliderStoreMaxYBits4E7290(v uint32) {
	obj.CollisionBoundsMax.Y = math.Float32frombits(v)
}

func (obj *Object) UpdateColliderAtCurrentPosition_4E7290() *Object {
	return updateColliderAtCurrentPosition_4E7290(obj)
}

func (obj *Object) UpdateColliderAtNextPosition_4E7350() *Object {
	return updateColliderAtNextPosition_4E7350(obj)
}
