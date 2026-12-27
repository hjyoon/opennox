package legacy

/*
#include "common__binfile.h"
#include <stdint.h>
*/
import "C"

// Reference-only services use the same controlled service boundary while the
// private C bodies themselves are retained byte-for-byte apart from names.
//
//export head_settings_reference_flags_409470
func head_settings_reference_flags_409470(mask C.uint32_t) C.int {
	if hasServerSettingsGameFlags_40A5C0(uint32(mask)) {
		return 1
	}
	return 0
}

//export head_settings_reference_notify_409470
func head_settings_reference_notify_409470(v C.int) C.int {
	return C.int(sendServerUpdateRatePacketInWorld_4D7F10(nil, int32(v)))
}
