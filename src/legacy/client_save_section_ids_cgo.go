package legacy

/*
#include "GAME1_1.h"
*/
import "C"

var clientSaveSectionIDs = clientSaveSectionIdentities{
	quickbar: C.sub_41C280,
	fileInfo: C.nox_xxx_parseFileInfoData_41C3B0,
	music:    C.sub_41C780,
}
