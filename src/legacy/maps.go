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

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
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
