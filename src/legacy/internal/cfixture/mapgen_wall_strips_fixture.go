package cfixture

/*
#include "GAME4_2.h"
#include "world_native_storage.h"

*/
import "C"

import "unsafe"

func DisableMapgenWallFixtureModes() func() {
	editor := C.nox_mapgen_editor_words()
	merge, repeat := editor.merge_walls, editor.repeat_walls
	editor.merge_walls, editor.repeat_walls = 0, 0
	return func() {
		editor.merge_walls, editor.repeat_walls = merge, repeat
	}
}

func MapgenWallStripFixture(x, y float32, count int32, vertical bool) int32 {
	point := C.float2{field_0: C.float(x), field_4: C.float(y)}
	if vertical {
		return int32(C.sub_524550((*C.int)(unsafe.Pointer(&point)), C.int(count)))
	}
	return int32(C.sub_524500(&point, C.int(count)))
}

func MapgenWallJunctionFixture(x, y float32) int32 {
	point := C.float2{field_0: C.float(x), field_4: C.float(y)}
	return int32(C.sub_5253B0(&point.field_0))
}

func MapgenWallPlacementFixture(x, y float32) int32 {
	point := C.float2{field_0: C.float(x), field_4: C.float(y)}
	return int32(C.sub_526E60(&point.field_0))
}

func EnableMapgenWallFixtureRepeat() {
	C.nox_mapgen_editor_words().repeat_walls = 1
}
