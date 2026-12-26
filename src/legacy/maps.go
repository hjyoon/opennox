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

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

//export nox_common_checkMapFile_4CFE10
func nox_common_checkMapFile_4CFE10(name *C.char) int32 {
	return int32(bool2int(checkNamedMapMetadata_4CFE10(GoString(name), CurrentMapMetadata_974880(), true)))
}

//export nox_xxx_mapReadSection_426EA0
func nox_xxx_mapReadSection_426EA0(region unsafe.Pointer, sectionName *C.char, sectionError *C.uint) int32 {
	if sectionError != nil {
		*sectionError = 0
	}
	if ReadMapSection_426EA0 == nil {
		if sectionError != nil {
			*sectionError = 1
		}
		_ = cryptfile.Close()
		return 0
	}
	ok, err := ReadMapSection_426EA0((*ntype.MapRegionCorners)(region), GoString(sectionName))
	if err != nil {
		mapLog.Println(err)
		if sectionError != nil {
			*sectionError = 1
		}
		_ = cryptfile.Close()
		return 0
	}
	return int32(bool2int(ok))
}

//export nox_xxx_mapWriteSectionsMB_426E20
func nox_xxx_mapWriteSectionsMB_426E20(region unsafe.Pointer) int32 {
	return int32(WriteMapSections_426E20(cryptfile.Global(), (*ntype.MapRegionCorners)(region), nil))
}

func Get_nox_xxx_mapWriteSectionsMB_426E20() unsafe.Pointer {
	return C.nox_xxx_mapWriteSectionsMB_426E20
}

//export nox_xxx_nxzCompressFile_57BDD0
func nox_xxx_nxzCompressFile_57BDD0(sourcePath, destinationPath *C.char) int32 {
	return int32(bool2int(compressMapArchive_57BDD0(GoString(sourcePath), GoString(destinationPath))))
}

//export nox_xxx_mapReset_5028E0
func nox_xxx_mapReset_5028E0() {
	GetServer().ResetMapStaging_5028E0()
}

//export nox_xxx_free_503F40
func nox_xxx_free_503F40() {
	GetServer().FreeMapStaging_503F40()
}

//export sub_51A100
func sub_51A100() {
	GetServer().S().MapSend.ClearMapTransferCache_51A100()
}

func Get_nox_client_mapSpecialRWObjectData_4AC610() unsafe.Pointer {
	return C.nox_client_mapSpecialRWObjectData_4AC610
}

//export sub_4DE410
func sub_4DE410(recipientIndex C.int) {
	MarkWorldObjectsForPlayerSync_4DE410(ntype.PlayerInd(recipientIndex))
}
