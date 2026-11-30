package legacy

/*
#include "quest_preview_44e110.h"
#include "GAME2.h"
#include "client__drawable__drawable.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

//export nox_client_questPreview_native_44E110
func nox_client_questPreview_native_44E110() *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(questPreviewCall44E110()))
}

func questPreviewCEntry44E110() *client.Drawable {
	return (*client.Drawable)(unsafe.Pointer(C.sub_44E110()))
}
