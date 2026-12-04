package legacy

import "unsafe"

// Collision coefficients use the original float bits in the live Go words.
func collisionPushScalePtr550F80() *float32 {
	return (*float32)(unsafe.Pointer(&legacyAddressableWords.collisionPushScaleBits_5CE688))
}

func collisionSpringPtr5488B0() *float32 {
	return (*float32)(unsafe.Pointer(&legacyAddressableWords.collisionSpringBits_5CE68C))
}

func collisionPushScaleNative550F80() float32 { return *collisionPushScalePtr550F80() }
func collisionSpringNative5488B0() float32    { return *collisionSpringPtr5488B0() }
