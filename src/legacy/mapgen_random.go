package legacy

/*
#include "GAME4_2.h"
*/
import "C"

//export nox_xxx_mapGenSetRngSeed_526AB0
func nox_xxx_mapGenSetRngSeed_526AB0(seed C.uint) { seedMapgenRandom(uint32(seed)) }

//export nox_xxx_mapGenRandFunc_526AC0
func nox_xxx_mapGenRandFunc_526AC0(low, high C.int) C.int {
	return C.int(mapgenRandomRange_526AC0(int32(low), int32(high)))
}

//export nox_xxx_mapGenRandFunc2_526B00
func nox_xxx_mapGenRandFunc2_526B00(center, spread C.int) C.int {
	return C.int(mapgenRandomCentered_526B00(int32(center), int32(spread)))
}
