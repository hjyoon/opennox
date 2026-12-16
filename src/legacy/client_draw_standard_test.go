package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

type conditionalAnimationTestServer struct {
	Server
	world *server.Server
}

func (s conditionalAnimationTestServer) S() *server.Server {
	return s.world
}

func TestConditionalAnimationOriginalFrameSelection(t *testing.T) {
	oldServer, oldFrame := GetServer, gameFrameHook
	t.Cleanup(func() { GetServer, gameFrameHook = oldServer, oldFrame })
	world := new(server.Server)
	GetServer = func() Server { return conditionalAnimationTestServer{world: world} }

	var images [8]noxrender.ImageHandle
	data := &conditionalDrawRecord{}
	data.images[1] = &images[0]
	drawable := &client.Drawable{DrawData: unsafe.Pointer(data)}
	viewport := new(noxrender.Viewport)

	t.Run("inclusive random range", func(t *testing.T) {
		data.animationKind[1] = uint32(client.AnimRandom)
		data.frameCount[1] = 3
		world.Rand.Other = prand.New(6)
		if got := drawConditionalAnimation_4BC930(viewport, drawable); got != 0 {
			t.Fatalf("unavailable frame produced draw result %d", got)
		}
		if got := world.Rand.Other.Index(); got != 7 {
			t.Fatalf("cosmetic random cursor = %d, want 7", got)
		}
	})

	t.Run("signed loop quotient", func(t *testing.T) {
		data.animationKind[1] = uint32(client.AnimLoop)
		data.frameCount[1] = byte(len(images))
		gameFrameHook = func() uint32 { return 0x80000000 }
		if got := drawConditionalAnimation_4BC930(viewport, drawable); got != 0 {
			t.Fatalf("negative frame produced draw result %d", got)
		}
	})
}
