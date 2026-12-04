package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// The existing C parser allocates this native-aligned conditional animation
// record; it is not a packed PE32 record or a collection of uint32 pointers.
type monsterGeneratorDrawDataNative4BC750 struct {
	size   uint32
	images [5]*noxrender.ImageHandle
	count  [5]uint8
	delay  [5]uint8
	kind   [5]uint32
}

// PrepareMonsterGeneratorStatus4BC720 uses the same native conditional data
// as the registered C parser and generator drawer. The original byte32/27
// reads are delay/count for state3, not offsets into widened image pointers.
func PrepareMonsterGeneratorStatus4BC720(dr *client.Drawable) {
	if dr == nil || dr.DrawData == nil {
		return
	}
	data := (*monsterGeneratorDrawDataNative4BC750)(dr.DrawData)
	delay := uint32(data.delay[3])
	count := uint32(data.count[3])
	*dr.GeneratorTransitionFramesWord() = count * (delay + 1)
}

func monsterGeneratorDrawNativeHooks4BC750(vp *noxrender.Viewport, dr *client.Drawable) monsterGeneratorDrawHooks4BC750[*monsterGeneratorDrawDataNative4BC750, *noxrender.ImageHandle, noxrender.ImageHandle] {
	return monsterGeneratorDrawHooks4BC750[*monsterGeneratorDrawDataNative4BC750, *noxrender.ImageHandle, noxrender.ImageHandle]{
		flags: func() uint32 { return dr.XStatusFlags },
		data: func() *monsterGeneratorDrawDataNative4BC750 {
			return (*monsterGeneratorDrawDataNative4BC750)(dr.DrawData)
		},
		images: func(d *monsterGeneratorDrawDataNative4BC750, state int) *noxrender.ImageHandle {
			return d.images[state]
		},
		count: func(d *monsterGeneratorDrawDataNative4BC750, state int) uint8 { return d.count[state] },
		kind:  func(d *monsterGeneratorDrawDataNative4BC750, state int) uint32 { return d.kind[state] },
		delay: func(d *monsterGeneratorDrawDataNative4BC750, state int) uint8 { return d.delay[state] },
		delayIndex: func(d *monsterGeneratorDrawDataNative4BC750, state int) int32 {
			return int32(uint32(uintptr(unsafe.Pointer(&d.delay[state]))))
		},
		netcode: func() uint32 { return dr.NetCode32 },
		frame:   gameFrame,
		slave:   func() uint32 { return dr.AnimationFrame },
		random: func(min, max int32, _ string, _ int32) int32 {
			return commonRandomIntMinMax(min, max)
		},
		class:    func() uint32 { return uint32(dr.ObjClass) },
		setClass: func(v uint32) { dr.ObjClass = object.Class(v) },
		objFlags: func() uint32 { return uint32(dr.ObjFlags) },
		setFlags: func(v uint32) { dr.ObjFlags = object.Flags(v) },
		timer:    func() uint32 { return *dr.GeneratorTransitionFramesWord() },
		setTimer: func(v uint32) { *dr.GeneratorTransitionFramesWord() = v },
		setState: func(v uint32) { dr.XStatusFlags = v },
		image: func(table *noxrender.ImageHandle, frame int32) noxrender.ImageHandle {
			// Keep the actual indexed load and nil-image propagation. A new
			// metadata bound would suppress original random/slave accesses.
			return *(*noxrender.ImageHandle)(unsafe.Add(unsafe.Pointer(table), int(frame)*int(unsafe.Sizeof(noxrender.ImageHandle(nil)))))
		},
		draw: func(img noxrender.ImageHandle) { Nox_xxx_drawObject_4C4770_draw(vp, dr, img) },
	}
}

var monsterGeneratorDrawCall4BC750 = func(vp *noxrender.Viewport, dr *client.Drawable) int32 {
	return monsterGeneratorDraw4BC750(monsterGeneratorDrawNativeHooks4BC750(vp, dr))
}

// DrawMonsterGenerator4BC750 shares the complete body with the public C
// callback, including callers which bypass the normal world-draw dispatch.
func DrawMonsterGenerator4BC750(vp *noxrender.Viewport, dr *client.Drawable) int32 {
	return monsterGeneratorDrawCall4BC750(vp, dr)
}
