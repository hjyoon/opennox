package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME5_2.h"
#include "server__script__script.h"
#include "client__gui__guicon.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_common_checkMapFile_4CFE10
func nox_common_checkMapFile_4CFE10(name *C.char) int32 {
	return int32(bool2int(checkMapFile4CFE10(GoString(name))))
}

//export nox_xxx_mapReadSection_426EA0
func nox_xxx_mapReadSection_426EA0(a1 unsafe.Pointer, cname *C.char, cerr *C.uint) int32 {
	if cerr != nil {
		*cerr = 0
	}
	if Nox_xxx_mapReadSection_426EA0 == nil {
		if cerr != nil {
			*cerr = 1
		}
		_ = cryptfile.Close()
		return 0
	}
	ok, err := Nox_xxx_mapReadSection_426EA0(a1, GoString(cname))
	if err != nil {
		mapLog.Println(err)
		if cerr != nil {
			*cerr = 1
		}
		_ = cryptfile.Close()
		return 0
	}
	return int32(bool2int(ok))
}

//export nox_xxx_mapWriteSectionsMB_426E20
func nox_xxx_mapWriteSectionsMB_426E20(a1 unsafe.Pointer) int32 {
	return int32(Nox_xxx_mapWriteSectionsMB_426E20(a1))
}

func Get_nox_xxx_mapWriteSectionsMB_426E20() unsafe.Pointer {
	return C.nox_xxx_mapWriteSectionsMB_426E20
}

//export nox_xxx_nxzCompressFile_57BDD0
func nox_xxx_nxzCompressFile_57BDD0(a1, a2 *C.char) int32 {
	return int32(bool2int(compressGeneratedMap(GoString(a1), GoString(a2))))
}

//export nox_xxx_mapReset_5028E0
func nox_xxx_mapReset_5028E0() {
	GetServer().Nox_xxx_mapReset5028E0()
}

//export nox_xxx_free_503F40
func nox_xxx_free_503F40() {
	GetServer().Nox_xxx_free503F40()
}

//export sub_51A100
func sub_51A100() {
	GetServer().S().MapSend.Sub_51A100()
}

func Nox_server_mapRWWallMap_429B20(cf *cryptfile.CryptFile, region unsafe.Pointer) error {
	return mapRWWallGrid(cf, (*[8]int32)(region))
}
func Nox_server_mapRWFloorMap_422230(cf *cryptfile.CryptFile, region unsafe.Pointer) error {
	return mapRWFloorGrid(cf, (*[8]int32)(region))
}
func Nox_server_mapRWSecretWalls_4297C0(cf *cryptfile.CryptFile, region unsafe.Pointer) error {
	return mapRWTaggedWalls(cf, region, mapSecretWalls)
}
func Nox_server_mapRWDestructableWalls_429530(cf *cryptfile.CryptFile, region unsafe.Pointer) error {
	return mapRWTaggedWalls(cf, region, mapBreakableWalls)
}

func FreeMapgenTileList503F40() {
	C.nox_mapgen_free_tile_list_503F40()
}

func Nox_server_mapRWWindowWalls_4292C0(cf *cryptfile.CryptFile, region unsafe.Pointer) error {
	return mapRWTaggedWalls(cf, region, mapWindowWalls)
}
func Nox_server_mapRWPolygons_428CD0(cf *cryptfile.CryptFile, region unsafe.Pointer) error {
	return mapRWPolygons(cf, region != nil)
}

func Nox_xxx_prepareLightningEffects_4BAB30() {
	nox_xxx_prepareLightningEffects_4BAB30()
}

func Sub_4B64C0() {
	C.sub_4B64C0()
}

func Nox_xxx_bookSetColor_45AC40() {
	C.nox_xxx_bookSetColor_45AC40()
}

func Nox_xxx_colorInit_4C4FD0() {
	C.nox_xxx_colorInit_4C4FD0()
}

func Sub_445FF0() {
	C.sub_445FF0()
}

func Sub_470680() {
	sub_470680()
}

func Sub_461520() {
	C.sub_461520()
}

func Nox_xxx_tile_486060() {
	nox_xxx_tile_486060()
}

func Sub_461400() {
	C.sub_461400()
}

func Sub_461450() int {
	return int(C.sub_461450())
}

func Nox_xxx_cliShowHideTubes_470AA0(v int) {
	C.nox_xxx_cliShowHideTubes_470AA0(C.int(v))
}

func Nox_xxx_tileNFromPoint_411160(p types.Pointf) int {
	cp, free := alloc.New(types.Pointf{})
	defer free()
	*cp = p
	return int(C.nox_xxx_tileNFromPoint_411160((*C.float2)(unsafe.Pointer(cp))))
}

func Nox_xxx_tileFreeTileOne_4221E0(p unsafe.Pointer) {
	C.nox_xxx_tileFreeTileOne_4221E0(p)
}

func Get_nox_client_mapSpecialRWObjectData_4AC610() unsafe.Pointer {
	return C.nox_client_mapSpecialRWObjectData_4AC610
}

func Sub_4DE410(pli ntype.PlayerInd) {
	const syncedClasses = object.ClassImmobile | object.ClassClientPersist
	mask := uint32(1) << pli
	for obj := GetServer().S().Objs.First(); obj != nil; obj = obj.Next() {
		obj.Field38 |= mask
		requiresSync := obj.Class().HasAny(syncedClasses)
		if !requiresSync {
			obj.Field37 &^= mask
		}
		obj.Field140[pli] &= 0xfff
		if requiresSync {
			for key := uint32(1); key < 1<<16; key <<= 1 {
				if objectHasSyncData(obj, key) {
					obj.Field140[pli] |= key << 16
				}
			}
		}
	}
}

//export sub_4DE410
func sub_4DE410(index C.int) {
	Sub_4DE410(ntype.PlayerInd(index))
}
