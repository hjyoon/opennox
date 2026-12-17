package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestConditionalDrawParserOriginalMetadata_44B560(t *testing.T) {
	// Two states with no frames, distinct delays and distinct playback names.
	wire := []byte{
		2,
		0, 7, 4, 'L', 'o', 'o', 'p',
		0, 9, 5, 'S', 'l', 'a', 'v', 'e',
	}
	raw, _ := alloc.CloneSlice(wire)
	file := binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw))
	defer file.Free()
	var scratch [256]byte
	thing := client.ObjectType{InitialAnimationFrame: 5}
	if !parseConditionalAnimateDraw(&thing, file, &scratch[0], false) {
		t.Fatal("conditional animation parser failed")
	}
	defer Nox_xxx_draw_44C650_free_kind(thing.DrawData, 4)

	data := (*conditionalDrawRecord)(thing.DrawData)
	if marker := *(*uint32)(thing.DrawData); marker != 0x10 {
		t.Errorf("record size marker = %#x, want 0x10", marker)
	}
	if data.frameDelay != [5]byte{7, 9} || data.frameCount != [5]byte{} {
		t.Errorf("frame count %v and delay %v, want zero counts and delays 7 and 9", data.frameCount, data.frameDelay)
	}
	if want := [5]uint32{uint32(client.AnimLoop), uint32(client.AnimSlave)}; data.animationKind != want {
		t.Errorf("playback kinds = %v, want %v", data.animationKind, want)
	}
	if thing.InitialAnimationFrame != 0 || len(file.Data()) != 0 {
		t.Errorf("initial frame = %d, unread bytes = %d", thing.InitialAnimationFrame, len(file.Data()))
	}
}

func TestConditionalDrawParserReportsRejectedRecord(t *testing.T) {
	raw, _ := alloc.CloneSlice([]byte{6, 0x55}) // One state beyond the native record's capacity.
	file := binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw))
	defer file.Free()

	var thing client.ObjectType
	err := wrapDrawParse(parseConditionalAnimateDraw)(&thing, file, "DRAW", make([]byte, 256))
	if err == nil || thing.DrawData != nil || string(file.Data()) != "U" {
		t.Fatalf("rejected conditional DRAW error = %v, data = %p, suffix = %x", err, thing.DrawData, file.Data())
	}
}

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
