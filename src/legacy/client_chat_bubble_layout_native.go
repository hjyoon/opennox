package legacy

/*
#include "GAME2_3.h"
*/
import "C"

//export sub_48DCF0
func sub_48DCF0(view *nox_draw_viewport_t) { layoutChatBubbles_48DCF0(asViewport(view)) }
