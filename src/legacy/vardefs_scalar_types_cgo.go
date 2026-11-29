package legacy

/*
#include <stdint.h>
*/
import "C"

// The linked exports address the same scalar cells through C types.
type legacyInt32 = C.int
type legacyUint32 = C.uint32_t
type legacyUint64 = C.uint64_t
