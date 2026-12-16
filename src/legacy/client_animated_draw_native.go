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
	return C.bool(parseAnimateDraw((*client.ObjectType)(unsafe.Pointer(thing)), asMemfile(file), (*byte)(unsafe.Pointer(scratch)), false))
}

//export nox_thing_cond_animate_draw
func nox_thing_cond_animate_draw(viewport *C.uint32_t, drawable *C.nox_drawable) C.int {
	return C.int(drawConditionalAnimation_4BC930(asViewportP(unsafe.Pointer(viewport)), asDrawable(drawable)))
}

//export nox_things_cond_animate_draw_parse
func nox_things_cond_animate_draw_parse(thing *C.nox_thing, file *C.nox_memfile, scratch *C.char) C.bool {
	return C.bool(parseConditionalAnimateDraw((*client.ObjectType)(unsafe.Pointer(thing)), asMemfile(file), (*byte)(unsafe.Pointer(scratch)), false))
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
	memfile := asMemfile(file)
	vector.FrameCount = uint16(memfile.ReadU8())
	vector.FrameDelay = uint16(memfile.ReadU8())
	name, err := memfile.ReadString8()
	if err != nil {
		return 0
	}
	vector.Kind = client.ParseAnimKind(name)
	return 1
}

//export sub_44BE90
func sub_44BE90(vectorData unsafe.Pointer, file *C.nox_memfile) C.int {
	vector := (*client.AnimationVector)(vectorData)
	var scratch [256]byte
	images, ok := legacyDrawImageList(asMemfile(file), &scratch[0], int(vector.FrameCount), 830848, false)
	if !ok {
		return 0
	}
	vector.Frames[0] = images
	return 1
}

//export nox_xxx_loadVectorAnimated_44BC50
func nox_xxx_loadVectorAnimated_44BC50(vectorData unsafe.Pointer, file *C.nox_memfile) C.int {
	vector := (*client.AnimationVector)(vectorData)
	var frames [9]*noxrender.ImageHandle
	var scratch [256]byte
	for direction := range frames {
		if direction == 4 {
			continue
		}
		images, ok := legacyDrawImageList(asMemfile(file), &scratch[0], int(vector.FrameCount), 830844, false)
		if !ok {
			for _, frame := range frames[:direction] {
				freeDrawMemory(unsafe.Pointer(frame))
			}
			return 0
		}
		frames[direction] = images
	}
	frames[4] = vector.Frames[4]
	vector.Frames = frames
	return 1
}
