package legacy

/*
#include "client__gui__tooltip.h"
#include "GAME1_1.h"
#include "GAME5_2.h"
#include "noxstring.h"
*/
import "C"
import "unsafe"

//export nox_xxx_clientAskInfoMb_4BF050
func nox_xxx_clientAskInfoMb_4BF050(dr *nox_drawable) *wchar2_t {
	return (*wchar2_t)(unsafe.Pointer(clientAskInfoNative4BF050(asDrawable(dr), clientAskInfoDepsFactory4BF050())))
}
