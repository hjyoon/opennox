package legacy

import (
	"errors"
	"io"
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
	if err := parseConditionalDraw_44B560(&thing, file, scratch[:], false); err != nil {
		t.Fatalf("conditional animation parser: %v", err)
	}
	defer FreeDrawDataByKind_44C650(thing.DrawData, 4)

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
	err := wrapDrawParse(parseConditionalDraw_44B560)(&thing, file, "DRAW", make([]byte, 256))
	if err == nil || thing.DrawData != nil || string(file.Data()) != "U" {
		t.Fatalf("rejected conditional DRAW error = %v, data = %p, suffix = %x", err, thing.DrawData, file.Data())
	}
}

func TestDrawParsersRejectTruncatedRecords(t *testing.T) {
	for _, test := range []struct {
		name  string
		parse client.ThingFieldFunc
		wire  []byte
	}{
		{"short bag index", wrapDrawParse(parseStaticDraw_44C160), []byte{47, 0}},
		{"short external image name", wrapDrawParse(parseStaticDraw_44C160), []byte{0xff, 0xff, 0xff, 0xff, 3, 4, 'a'}},
		{"missing random count", wrapDrawParse(parseStaticRandomDraw_44BFD0), nil},
		{"missing animation delay", wrapDrawParse(parseAnimatedDraw_44B390), []byte{0}},
		{"short playback name", wrapDrawParse(parseAnimatedDraw_44B390), []byte{0, 7, 4, 'L', 'o'}},
		{"short second state", wrapDrawParse(parseConditionalDraw_44B560), []byte{2, 0, 7, 4, 'L', 'o', 'o', 'p', 0}},
		{"short frame in second state", wrapDrawParse(parseConditionalDraw_44B560), []byte{2, 0, 7, 4, 'L', 'o', 'o', 'p', 1, 9, 4, 'L', 'o', 'o', 'p', 13, 0}},
	} {
		t.Run(test.name, func(t *testing.T) {
			raw, _ := alloc.CloneSlice(append([]byte{0x7f}, test.wire...))
			file := binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw))
			defer file.Free()
			file.Skip(1)

			var thing client.ObjectType
			err := test.parse(&thing, file, "DRAW", make([]byte, 256))
			if !errors.Is(err, io.ErrUnexpectedEOF) || thing.DrawData != nil {
				if thing.DrawData != nil {
					FreeDrawDataByKind_44C650(thing.DrawData, client.DrawableDataKind(thing.DrawFunc))
				}
				t.Errorf("error = %v, draw data = %p, want a truncated record error", err, thing.DrawData)
			}
		})
	}
}

func TestAnimatedDrawKeepsCountedPlaybackName_44B390(t *testing.T) {
	const playbackName = "Loop\x00note"
	wire := append([]byte{0, 7, byte(len(playbackName))}, playbackName...)
	raw, _ := alloc.CloneSlice(append(wire, 0x55))
	file := binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw))
	defer file.Free()
	thing := &client.ObjectType{}
	var scratch [drawParserScratchSize]byte
	if err := wrapDrawParse(parseAnimatedDraw_44B390)(thing, file, "DRAW", scratch[:]); err != nil {
		t.Fatal(err)
	}
	defer FreeDrawDataByKind_44C650(thing.DrawData, client.DrawDataAnimated)
	data := (*animatedDrawRecord)(thing.DrawData)
	if data.frameCount != 0 || data.frameDelay != 7 || data.animationKind != uint32(client.AnimLoop) || string(file.Data()) != "U" {
		t.Errorf("record = %+v, suffix = %x", data, file.Data())
	}
	if got := string(scratch[:len(playbackName)+1]); got != playbackName+"\x00" {
		t.Errorf("scratch = %q, want the counted name followed by NUL", got)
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
