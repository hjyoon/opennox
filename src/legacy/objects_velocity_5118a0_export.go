package legacy

// #include <stdint.h>
import "C"

import "math"

//export nox_update_objects_velocity_bits_5118a0
func nox_update_objects_velocity_bits_5118a0(step C.uint32_t) C.int32_t {
	return C.int32_t(updateObjectsVelocity5118A0(math.Float32frombits(uint32(step))))
}
