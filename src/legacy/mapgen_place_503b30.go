package legacy

/*
#include <stdint.h>

#include "GAME4.h"
#include "GAME4_3.h"
#include "common/fs/nox_fs.h"
#include "map_object_list_5048a0.h"
#include "map_temp_lists_503f40.h"
#include "server__script__file.h"


int32_t nox_script_readWriteZzz_541670(char* path, char* path2, char* dst);
*/
import "C"

var mapgenPlaceEntry503B30 = func(x, y float32) bool {
	return placeMapgenArea_503B30(x, y, nil)
}

//export nox_mapgenPlaceNative_503B30
func nox_mapgenPlaceNative_503B30(x, y C.float) C.int {
	return C.int(bool2int(mapgenPlaceEntry503B30(float32(x), float32(y))))
}
