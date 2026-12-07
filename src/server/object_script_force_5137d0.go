package server

import (
	"image"

	"github.com/opennox/libs/types"
)

// AddScriptForce_5137F7 accumulates each component at object +0x58/+0x5C
// with the gameplay x87 store rounding. GAME.EXE PE32 offset 0x1137F7.
func (obj *Object) AddScriptForce_5137F7(force types.Pointf) {
	obj.MovementForce.X = experienceSpill32TowardZero(
		objectForceAdd53_52DF80(float64(force.X), objectForceMemory32_52DF80(obj.MovementForce.X)))
	obj.MovementForce.Y = experienceSpill32TowardZero(
		objectForceAdd53_52DF80(float64(force.Y), objectForceMemory32_52DF80(obj.MovementForce.Y)))
}

// PushFromScriptPoint_513850 starts at PE32 offset 0x113850. The signed map
// offsets enter the already-subtracted X/Y deltas as integers at 00513857
// and 00513864. The X delta stays on the x87 stack, while the Y delta and
// length are also saved in binary32 stack slots.
func (obj *Object) PushFromScriptPoint_513850(origin types.Pointf, magnitude float32, mapOffset image.Point) {
	deltaX := objectForceSub53_52DF80(float64(obj.WorldPosition.X), objectForceMemory32_52DF80(origin.X))
	deltaX = objectForceAdd53_52DF80(deltaX, float64(int32(mapOffset.X)))
	deltaY := objectForceSub53_52DF80(float64(obj.WorldPosition.Y), objectForceMemory32_52DF80(origin.Y))
	deltaY = objectForceAdd53_52DF80(deltaY, float64(int32(mapOffset.Y)))

	storedY := objectForceMemory32_52DF80(experienceSpill32TowardZero(deltaY))
	squaredY := objectForceMul53_52DF80(deltaY, storedY)
	squaredX := objectForceMul53_52DF80(deltaX, deltaX)
	squaredLength := objectForceAdd53_52DF80(squaredX, squaredY)
	length := objectForceMemory32_52DF80(experienceSpill32TowardZero(monsterMoveForceSqrtChop53_50D50C(squaredLength)))

	forceX := objectForceDiv53_52DF80(objectForceMul53_52DF80(float64(magnitude), deltaX), length)
	obj.MovementForce.X = experienceSpill32TowardZero(
		objectForceAdd53_52DF80(forceX, objectForceMemory32_52DF80(obj.MovementForce.X)))
	forceY := objectForceDiv53_52DF80(objectForceMul53_52DF80(float64(magnitude), storedY), length)
	obj.MovementForce.Y = experienceSpill32TowardZero(
		objectForceAdd53_52DF80(forceY, objectForceMemory32_52DF80(obj.MovementForce.Y)))
}
