package legacy

/*
#include <stdbool.h>
*/
import "C"

//export nox_platform_rand
func nox_platform_rand() int32 { return legacyCRTNextRand() }

//export nox_platform_srand
func nox_platform_srand(seed C.uint) { legacyCRTSeedRand(uint32(seed)) }

//export nox_platform_get_ticks
func nox_platform_get_ticks() C.uint { return C.uint(PlatformTicks()) }

//export nox_ticks_reset_416D40
func nox_ticks_reset_416D40() { GetServer().ResetFrameClock_416D40() }
