package opennox

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const animationVectorFileDirections_44BC50 = 8

func init() {
	client.RegisterDraw("AnimateStateDraw", legacy.Get_nox_thing_animate_state_draw(), 8, parseAnimationStateDraw_44BD90)
	client.RegisterDraw("VectorAnimateDraw", legacy.Get_nox_thing_vector_animate_draw(), 5, parseAnimationVectorDraw_44BF60)
	client.RegisterDraw("ReleasedSoulDraw", legacy.Get_nox_thing_released_soul_draw(), 5, parseAnimationVectorDraw_44BF60)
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
	for fileDirection := 0; fileDirection < animationVectorFileDirections_44BC50; fileDirection++ {
		directionSlot := fileDirection
		if fileDirection >= drawableFacingCenterIndex {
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

// parseAnimationStateDraw_44BD90 reads the three-state draw record at PE32
// file offset 0x04BD90. The callback and data slots are +0x58 and +0x5C.
func parseAnimationStateDraw_44BD90(objectType *client.ObjectType, file *binfile.MemFile, _ string, _ []byte) error {
	high := objectType.UsesHighNativeMemory()
	drawData, free := newDrawParserRecord(high, client.AnimationStateDrawData{})
	parse := client.ParseAnimStateDrawData
	if high {
		parse = client.ParseAnimStateDrawDataHigh
	}
	if err := parse(drawData, file, func(imageID int, imageType byte, imageName string) noxrender.ImageHandle {
		return noxClient.r.Bag.ImageRef(imageID, imageType, imageName).C()
	}); err != nil {
		free()
		return err
	}
	objectType.DefaultXStatusFlags = client.AnimationStatePrimaryBit // GAME.EXE 0044BE6A.
	objectType.DrawFunc = legacy.Get_nox_thing_animate_state_draw()
	objectType.DrawData = unsafe.Pointer(drawData)
	return nil
}

// parseAnimationVectorDraw_44BF60 reads the stand-alone animation vector at
// GAME.EXE PE32 file offset 0x04BF60.
func parseAnimationVectorDraw_44BF60(objectType *client.ObjectType, file *binfile.MemFile, _ string, _ []byte) error {
	high := objectType.UsesHighNativeMemory()
	vector, _ := newDrawParserRecord(high, client.AnimationVector{})
	vector.Size = uint32(unsafe.Sizeof(client.AnimationVector{}))
	if err := loadAnimationVector_44BFA0(vector, file, high); err != nil {
		return err
	}
	objectType.DrawFunc = legacy.Get_nox_thing_vector_animate_draw()
	objectType.DrawData = unsafe.Pointer(vector)
	return nil
}

// DrawAnimVector reads the vector from Drawable +0x130 at GAME.EXE 004BC700.
func (c *Client) DrawAnimVector(viewport *noxrender.Viewport, drawable *client.Drawable) int {
	return c.drawAnimationVector_4BC6B0(viewport, drawable, (*client.AnimationVector)(drawable.DrawData))
}

// drawAnimationVector_4BC6B0 draws the selected frame in the current facing
// slot. GAME.EXE at PE32 file offset 0x0BC6B0 exits on a negative frame index.
func (c *Client) drawAnimationVector_4BC6B0(viewport *noxrender.Viewport, drawable *client.Drawable, vector *client.AnimationVector) int {
	frameIndex := c.selectAnimationFrame_4BC5D0(drawable, vector)
	if frameIndex < 0 {
		return 0
	}
	facingFrames := vector.FramesSlice(int(drawable.AnimationDirection))
	legacy.Nox_xxx_drawObject_4C4770_draw(viewport, drawable, facingFrames[frameIndex])
	return 1
}

// DrawAnimState chooses a vector from the status bits at Drawable +0x118.
// GAME.EXE at PE32 file offset 0x0BBF10 stamps the restart or loop frame
// before testing whether the chosen vector has any images.
func (c *Client) DrawAnimState(viewport *noxrender.Viewport, drawable *client.Drawable) int {
	status := drawable.XStatusFlags
	drawData := (*client.AnimationStateDrawData)(drawable.DrawData)
	if status&client.AnimationStatePrimaryBit != 0 {
		drawable.AnimationStartFrame = c.Server.Frame()
	}
	vectorIndex := client.AnimationStateVectorIndex_44BE05(status)
	vector := &drawData.Anim[vectorIndex]
	if vector.Kind == client.AnimLoop {
		drawable.AnimationStartFrame = c.Server.Frame()
	}
	if vector.FrameCount == 0 {
		return 1
	}
	return c.drawAnimationVector_4BC6B0(viewport, drawable, vector)
}

// selectAnimationFrame_4BC5D0 uses the frame clock at GAME.EXE PE32 file offset
// 0x0BC5D0. Unsigned DIV and the following signed tests share the original
// 32-bit quotient even when the caller uses a native-width int.
func (c *Client) selectAnimationFrame_4BC5D0(drawable *client.Drawable, vector *client.AnimationVector) int {
	switch vector.Kind {
	case client.AnimOneShot, client.AnimOneShotRemove:
		elapsedFrames := c.Server.Frame() - drawable.AnimationStartFrame
		frameDuration := uint32(vector.FrameDelay) + 1
		frameIndex := int(int32(elapsedFrames / frameDuration))
		if frameIndex < int(vector.FrameCount) {
			return frameIndex
		}
		if vector.Kind == client.AnimOneShotRemove {
			c.DeleteDrawable_45A4E0(drawable)
			return -1
		}
		return int(vector.FrameCount) - 1
	case client.AnimLoop:
		phaseFrames := c.Server.Frame() + drawable.NetCode32
		frameDuration := uint32(vector.FrameDelay) + 1
		frameIndex := int(int32(phaseFrames / frameDuration))
		if frameIndex >= int(vector.FrameCount) {
			frameIndex %= int(vector.FrameCount)
		}
		return frameIndex
	case client.AnimRandom:
		return c.Server.Rand.Other.Int(0, int(vector.FrameCount)-1)
	case client.AnimSlave:
		return int(int32(drawable.AnimationFrame))
	default:
		return 0
	}
}
