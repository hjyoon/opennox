package legacy

/*
#include "GAME2_3.h"
*/
import "C"

//export sub_48D990
func sub_48D990(view *nox_draw_viewport_t) { drawClientChatBubbles_48D990(asViewport(view)) }
