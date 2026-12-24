package legacy

/*
#include <stdint.h>

#include "GAME4.h"
#include "GAME4_2.h"
#include "map_object_list_5048a0.h"

*/
import "C"

import "unsafe"

//export sub_5262F0
func sub_5262F0(theme, prefab *C.uint8_t) C.int {
	if theme == nil || prefab == nil {
		return 0
	}
	themeRecord := (*mapgenThemeAlgorithm)(unsafe.Pointer(theme))
	prefabRecord := (*mapgenThemePrefabRecord)(unsafe.Pointer(prefab))
	return C.int(bool2int(mapgenPrefabAnalyzeEntry5262F0(themeRecord, prefabRecord, nil)))
}
