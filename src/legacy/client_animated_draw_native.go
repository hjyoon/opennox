package legacy

/*
#include "client__draw__animdraw.h"
#include "client__draw__canidraw.h"
#include "client__draw__parse__parse.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

//export nox_thing_animate_draw
func nox_thing_animate_draw(viewport *C.uint32_t, drawable *C.nox_drawable) C.int {
	return C.int(drawAnimatedSprite_4BBD60(asViewportP(unsafe.Pointer(viewport)), asDrawable(drawable)))
}

//export nox_things_animate_draw_parse
func nox_things_animate_draw_parse(thing *C.nox_thing, file *C.nox_memfile, scratch *C.char) C.bool {
	return C.bool(parseAnimatedDraw_44B390((*client.ObjectType)(unsafe.Pointer(thing)), asMemfile(file), drawParserScratchC(scratch), false) == nil)
}

//export nox_thing_cond_animate_draw
func nox_thing_cond_animate_draw(viewport *C.uint32_t, drawable *C.nox_drawable) C.int {
	return C.int(drawConditionalAnimation_4BC930(asViewportP(unsafe.Pointer(viewport)), asDrawable(drawable)))
}

//export nox_things_cond_animate_draw_parse
func nox_things_cond_animate_draw_parse(thing *C.nox_thing, file *C.nox_memfile, scratch *C.char) C.bool {
	return C.bool(parseConditionalDraw_44B560((*client.ObjectType)(unsafe.Pointer(thing)), asMemfile(file), drawParserScratchC(scratch), false) == nil)
}

//export nox_things_animate_state_draw_parse
func nox_things_animate_state_draw_parse(thing *C.nox_thing, file *C.nox_memfile, _ *C.char) C.bool {
	size := unsafe.Sizeof(client.AnimationStateDrawData{})
	data := (*client.AnimationStateDrawData)(allocateDrawMemory(1, size, false))
	if data == nil {
		return false
	}
	resolve := func(id int, kind byte, name string) noxrender.ImageHandle {
		return GetClient().R2().GetBag().ImageRef(id, kind, name).C()
	}
	if err := client.ParseAnimStateDrawDataWithAllocator(data, asMemfile(file), resolve, legacyAllocateAnimationFrames); err != nil {
		freeDrawMemory(unsafe.Pointer(data))
		return false
	}
	thing.field_54 = 2
	thing.draw_func = (*[0]byte)(C.nox_thing_animate_state_draw)
	thing.field_5c = unsafe.Pointer(data)
	return true
}

//export nox_xxx_loadVectorAnimated_44B8B0
func nox_xxx_loadVectorAnimated_44B8B0(vectorData unsafe.Pointer, file *C.nox_memfile) C.int {
	vector := (*client.AnimationVector)(vectorData)
	if err := vector.ReadHeader_44B8B0(asMemfile(file)); err != nil {
		return 0
	}
	return 1
}

//export sub_44BE90
func sub_44BE90(vectorData unsafe.Pointer, file *C.nox_memfile) C.int {
	vector := (*client.AnimationVector)(vectorData)
	var scratch [drawParserScratchSize]byte
	images, err := readDrawImageList(asMemfile(file), scratch[:], int(vector.FrameCount), 830848, false)
	if err != nil {
		return 0
	}
	vector.Frames[0] = images
	return 1
}

//export nox_xxx_loadVectorAnimated_44BC50
func nox_xxx_loadVectorAnimated_44BC50(vectorData unsafe.Pointer, file *C.nox_memfile) C.int {
	vector := (*client.AnimationVector)(vectorData)
	resolve := func(id int, kind byte, name string) noxrender.ImageHandle {
		return GetClient().R2().GetBag().ImageRef(id, kind, name).C()
	}
	if err := client.ReadFacingFrames_44BC50(asMemfile(file), &vector.Frames, int(vector.FrameCount), resolve, legacyAllocateAnimationFrames); err != nil {
		return 0
	}
	return 1
}
