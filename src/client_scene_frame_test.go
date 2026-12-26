//go:build !server

package opennox

import (
	"testing"
	"time"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func sceneFrameTestClient(t *testing.T) (*Client, *frameLimitTestClock) {
	t.Helper()
	c, clock := frameLimitTestClient(t)
	lastTicks := memmap.PtrUint64(0x5D4594, lastSceneDrawTicksOffset_69B358)
	lastFrame := memmap.PtrUint32(0x5D4594, lastSceneDrawFrameOffset_69A920)
	resetInterval := memmap.PtrUint32(0x587000, sceneClockResetIntervalMSOffset_59BEF4)
	skip := memmap.PtrUint32(0x587000, hostSceneSkipEnabledOffset_59BEDC)
	previousTicks, previousFrame, previousInterval, previousSkip := *lastTicks, *lastFrame, *resetInterval, *skip
	previousClient, previousMenu := noxClient, menuShellActive_69B5B0
	t.Cleanup(func() {
		*lastTicks, *lastFrame, *resetInterval, *skip = previousTicks, previousFrame, previousInterval, previousSkip
		noxClient, menuShellActive_69B5B0 = previousClient, previousMenu
	})
	noxClient = c
	menuShellActive_69B5B0 = 0
	*lastTicks, *lastFrame, *resetInterval, *skip = platformTicks(), c.srv.Frame(), 100, 1
	return c, clock
}

func TestSceneResetUsesTheUnsignedLowClockWord(t *testing.T) {
	for _, tc := range []struct {
		name    string
		advance time.Duration
		draw    bool
	}{
		{"backwards by a millisecond", -time.Millisecond, true},
		{"advances by a full DWORD", (1 << 32) * time.Millisecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, clock := sceneFrameTestClient(t)
			clock.now += tc.advance
			if got := c.beginSceneDraw_436100(); got != tc.draw {
				t.Errorf("draw after %s = %v, want %v", tc.advance, got, tc.draw)
			}
		})
	}
}

func TestOffscreenCleanupUsesTheDrawingClientsFrame(t *testing.T) {
	active, clock := sceneFrameTestClient(t)
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Close)
	front := client.NewClient(nil, nil, world.Server)
	t.Cleanup(front.Close)
	front.Objs.Init(3)
	t.Cleanup(front.Objs.Free)
	other := &Client{Client: front, srv: world}
	other.srv.SetFrame(12)
	other.srv.ResetFrameClock_416D40()
	if !other.beginSceneDraw_436100() {
		t.Fatal("the other client's initial draw was skipped")
	}
	if got := active.lastSceneDrawFrame_435590(); got != active.srv.Frame() {
		t.Errorf("the other client's draw changed the active stamp to %d", got)
	}
	clock.now += 2 * time.Millisecond
	active.srv.ResetFrameClock_416D40()
	if !active.beginSceneDraw_436100() || noxflags.HasEngine(noxflags.EnginePause) {
		t.Fatal("the active client's draw was skipped")
	}
	var keep *client.Drawable
	for _, stamp := range []uint32{11, 12, 9} {
		object := front.Objs.New()
		if object == nil {
			t.Fatal("allocate offscreen drawable")
		}
		object.LastVisibleDrawFrame = stamp
		object.NextDrawable = front.Objs.DrawableHead_6D3DC0
		if object.NextDrawable != nil {
			object.NextDrawable.PreviousDrawable = object
		}
		front.Objs.DrawableHead_6D3DC0 = object
		front.Objs.Count++
		front.Objs.LinkOffscreenCleanupDrawable_49BAB0(object)
		if stamp == 12 {
			keep = object
		}
	}
	other.deleteOffscreenDrawables_49BB40()
	if front.Objs.Count != 1 || front.Objs.OffscreenCleanupHead_712944 != keep || front.Objs.DrawableHead_6D3DC0 != keep {
		t.Errorf("the other client kept %d drawables, want its sole current-frame drawable", front.Objs.Count)
	}
}
