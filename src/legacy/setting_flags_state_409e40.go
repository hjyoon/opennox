package legacy

/*
#include "world_native_storage.h"
#define dword_5d4594_3484 (nox_world_word_storage()->server_subflags)
#include <stddef.h>
#include <stdint.h>

_Static_assert(sizeof(uint32_t) == 4, "settings flags DWORD ABI");
_Static_assert(sizeof(int) == 4, "settings dirty int ABI");
_Static_assert(sizeof(dword_5d4594_3484) == 4, "actual subflags global width");
_Static_assert(_Generic(&dword_5d4594_3484, uint32_t*: 1, default: 0), "actual subflags pointer type");

static size_t setting_flags_subflags_width_409e40(void) { return sizeof(dword_5d4594_3484); }
static size_t setting_flags_subflags_align_409e40(void) { return _Alignof(uint32_t); }
*/
import "C"

import "unsafe"

//export nox_settings_dirty_cell_409E40
func nox_settings_dirty_cell_409E40() *C.int {
	return (*C.int)(settingFlagsNativeCell409E40(serverRuleDirtyCell_5D5360))
}

//export nox_settings_rule_flags_cell_409E40
func nox_settings_rule_flags_cell_409E40() *C.uint32_t {
	return (*C.uint32_t)(settingFlagsNativeCell409E40(serverRuleFlagsCell_5D5330))
}

func settingFlagsNativeCellWidth409E40(field int) uintptr {
	switch field {
	case serverRuleFlagsCell_5D5330:
		return uintptr(C.setting_flags_subflags_width_409e40())
	case serverRuleDirtyCell_5D5360:
		return unsafe.Sizeof(*serverRuleFlagsDirty_5D5360)
	default:
		panic("unknown setting flags field")
	}
}

func settingFlagsNativeCellAlign409E40(field int) uintptr {
	switch field {
	case serverRuleFlagsCell_5D5330:
		return uintptr(C.setting_flags_subflags_align_409e40())
	case serverRuleDirtyCell_5D5360:
		return unsafe.Alignof(*serverRuleFlagsDirty_5D5360)
	default:
		panic("unknown setting flags field")
	}
}
