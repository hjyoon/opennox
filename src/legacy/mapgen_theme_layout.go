package legacy

/*
#include "GAME4_2.h"
*/
import "C"

type mapgenDecorChar = C.char
type mapgenDecorByte = C.uint8_t
type mapgenDecorInt = C.int32_t
type mapgenDecorFloat = C.float
type mapgenDecorAddress = C.uintptr_t

type mapgenDecorEntry = C.nox_mapgen_decor_entry_legacy
type mapgenDecorSet = C.nox_mapgen_decor_set_legacy
type mapgenDecorDefinition = C.nox_mapgen_decor_definition_legacy
type mapgenDecorFill = C.nox_mapgen_decor_fill_legacy
type mapgenWallFloor = C.nox_mapgen_wall_floor_legacy
type mapgenItemSetEntry = C.nox_mapgen_item_set_entry_legacy
