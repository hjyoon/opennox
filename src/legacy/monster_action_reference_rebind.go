package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_52BAF0
func sub_52BAF0(objC *nox_object_t) unsafe.Pointer {
	obj := asObjectS(objC)
	if obj == nil || obj.UpdateData == nil {
		return nil
	}
	resolveMonsterActionRefs52BAF0(obj, nil)
	return obj.UpdateData
}
