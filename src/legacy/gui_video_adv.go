package legacy

/*
#include "client__gui__window.h"
int nox_xxx_tileSetDrawFn_481420();
*/
import "C"

//export nox_client_advVideoOpts_New_4CB590
func nox_client_advVideoOpts_New_4CB590(par *nox_window) int32 {
	GetClient().NewGUIAdvOptsOn(asWindow(par))
	return int32(1)
}

//export nox_client_advVideoOptsLoad_4CB330
func nox_client_advVideoOptsLoad_4CB330() {
	GetClient().GUIAdvVideoOptsLoad()
}
