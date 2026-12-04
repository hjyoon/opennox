package opennox

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func init() {
	client.RegisterDraw("AnimateStateDraw", legacy.Get_nox_thing_animate_state_draw(), 8, parseAnimStateDraw)
	client.RegisterDraw("VectorAnimateDraw", legacy.Get_nox_thing_vector_animate_draw(), 5, parseAnimVectorDraw)
	client.RegisterDraw("ReleasedSoulDraw", legacy.Get_nox_thing_released_soul_draw(), 5, parseAnimVectorDraw)
}

func loadAnimationVector_44BFA0(vector *client.AnimationVector, file *binfile.MemFile, high bool) error {
	if err := readAnimationVectorHeader_44B8B0(vector, file); err != nil {
		return err
	}
	return loadAnimationVectorFrames_44BC50(vector, file, high)
}

func newDrawParserRecord[T comparable](high bool, value T) (*T, func()) {
	if high {
		return alloc.NewHigh(value)
	}
	return alloc.New(value)
}

func makeDrawParserFrames(high bool, count int) ([]noxrender.ImageHandle, func()) {
	if high {
		return alloc.MakeHigh([]noxrender.ImageHandle{}, count)
	}
	return alloc.Make([]noxrender.ImageHandle{}, count)
}

func readAnimationVectorHeader_44B8B0(vector *client.AnimationVector, file *binfile.MemFile) error {
	vector.FrameCount = uint16(file.ReadU8())
	vector.FrameDelay = uint16(file.ReadU8())
	kindName, _ := file.ReadString8()
	vector.Kind = client.ParseAnimKind(kindName)
	return nil
}

func loadAnimationVectorFrames_44BC50(vector *client.AnimationVector, file *binfile.MemFile, high bool) error {
	for fileDirection := 0; fileDirection < 8; fileDirection++ {
		directionSlot := fileDirection
		if fileDirection >= 4 {
			directionSlot = fileDirection + 1
		}
		frames, _ := makeDrawParserFrames(high, int(vector.FrameCount))
		vector.Frames[directionSlot] = &frames[0]
		for frameIndex := 0; frameIndex < int(vector.FrameCount); frameIndex++ {
			imageID := file.ReadI32()
			var (
				imageType byte
				imageName string
			)
			if imageID == -1 {
				imageType = file.ReadU8()
				imageName, _ = file.ReadString8()
			}
			frames[frameIndex] = noxClient.r.Bag.ImageRef(int(imageID), imageType, imageName).C()
		}
	}
	return nil
}

func parseAnimStateDraw(obj *client.ObjectType, f *binfile.MemFile, _ string, _ []byte) error {
	high := obj.UsesHighNativeMemory()
	dd, free := newDrawParserRecord(high, client.AnimationStateDrawData{})
	parse := client.ParseAnimStateDrawData
	if high {
		parse = client.ParseAnimStateDrawDataHigh
	}
	if err := parse(dd, f, func(id int, typ byte, name string) noxrender.ImageHandle {
		return noxClient.r.Bag.ImageRef(id, typ, name).C()
	}); err != nil {
		free()
		return err
	}
	obj.DefaultXStatusFlags = 2
	obj.DrawFunc = legacy.Get_nox_thing_animate_state_draw()
	obj.DrawData = unsafe.Pointer(dd)
	return nil
}

func parseAnimVectorDraw(obj *client.ObjectType, f *binfile.MemFile, _ string, _ []byte) error {
	high := obj.UsesHighNativeMemory()
	dd, _ := newDrawParserRecord(high, client.AnimationVector{})
	dd.Size = uint32(unsafe.Sizeof(client.AnimationVector{}))
	if err := loadAnimationVector_44BFA0(dd, f, high); err != nil {
		return err
	}
	obj.DrawFunc = legacy.Get_nox_thing_vector_animate_draw()
	obj.DrawData = unsafe.Pointer(dd)
	return nil
}

func (c *Client) DrawAnimVector(vp *noxrender.Viewport, dr *client.Drawable) int {
	return c.drawAnimVector(vp, dr, (*client.AnimationVector)(dr.DrawData))
}

func (c *Client) drawAnimVector(vp *noxrender.Viewport, dr *client.Drawable, ani *client.AnimationVector) int {
	fi := c.selectAnimationFrame_4BC5D0(dr, ani)
	if fi < 0 {
		return 0
	}
	frames := ani.FramesSlice(int(dr.AnimationDirection))
	legacy.Nox_xxx_drawObject_4C4770_draw(vp, dr, frames[fi])
	return 1
}

func (c *Client) DrawAnimState(vp *noxrender.Viewport, dr *client.Drawable) int {
	flags := dr.XStatus()
	dd := (*client.AnimationStateDrawData)(dr.DrawData)
	var ind int32
	if flags&2 != 0 {
		dr.AnimationStartFrame = c.Server.Frame()
		ind = 0
	} else if flags&4 != 0 {
		ind = 1
	} else {
		ind = int32((flags&0xff)>>2) & 2
	}
	ani := &dd.Anim[ind]
	if ani.Kind == client.AnimLoop {
		dr.AnimationStartFrame = c.Server.Frame()
	}
	if ani.FrameCount == 0 {
		return 1
	}
	return c.drawAnimVector(vp, dr, ani)
}

func (c *Client) selectAnimationFrame_4BC5D0(dr *client.Drawable, ani *client.AnimationVector) int {
	// The original unsigned DIV is followed by signed 32-bit comparisons.
	// Preserve EAX's sign before widening to a native int on 64-bit hosts.
	switch ani.Kind {
	case client.AnimOneShot:
		ind := int(int32((c.Server.Frame() - dr.AnimationStartFrame) / (uint32(ani.FrameDelay) + 1)))
		if ind >= int(ani.FrameCount) {
			ind = int(ani.FrameCount) - 1
		}
		return ind
	case client.AnimOneShotRemove:
		ind := int(int32((c.Server.Frame() - dr.AnimationStartFrame) / (uint32(ani.FrameDelay) + 1)))
		if ind >= int(ani.FrameCount) {
			c.DeleteDrawable_45A4E0(dr)
			return -1
		}
		return ind
	case client.AnimLoop:
		ind := int(int32((c.Server.Frame() + dr.NetCode32) / (uint32(ani.FrameDelay) + 1)))
		if ind >= int(ani.FrameCount) {
			ind %= int(ani.FrameCount)
		}
		return ind
	case client.AnimRandom:
		return c.Server.Rand.Other.Int(0, int(ani.FrameCount)-1)
	case client.AnimSlave:
		return int(int32(dr.AnimationFrame))
	default:
		return 0
	}
}
