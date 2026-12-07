package opennox

import (
	"image"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicWideScreenRequiresSelectorOne(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	handType := memmap.PtrUint32(cinemaCacheBase, cinemaHandTypeOffset_81B14C)
	oldHandType, oldClient := *handType, noxClient
	t.Cleanup(func() {
		*handType, noxClient = oldHandType, oldClient
		world.Objs.List = nil
	})
	const typeIndex = 19
	*handType = typeIndex
	hand := server.Object{TypeInd: typeIndex, ObjFlags: object.FlagNoCollide | object.FlagEnabled}
	world.Objs.List = &hand
	renderer := new(noxrender.NoxRender)
	renderer.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 16, 480)))
	noxClient = &Client{r: &NoxRender{NoxRender: renderer}}
	// Fill the renderer so the test exercises the world branch even when
	// the fade allocator cannot schedule another transition.
	for i := 0; i < 4; i++ {
		renderer.FadeOutCinema(.16, 30, nil)
	}

	runClassicMapTargetBuiltin(t, world, "Cinema", "", asm.BuiltinWideScreen, 0, 2)
	if hand.ObjFlags != object.FlagEnabled {
		t.Fatalf("WideScreen(2) left hand flags %#x", uint32(hand.ObjFlags))
	}
}
