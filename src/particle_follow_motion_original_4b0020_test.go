//go:build !server

package opennox

import (
	"encoding/json"
	"image"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestParticleFollowMotionOriginal4B0020(t *testing.T) {
	// GAME.EXE ran the regular and alternating particle updates and drew
	// each live slot first. The captured pixels are clipped to the test view.
	const stateWords = 13
	var fixture struct {
		GameExeSHA256 string
		StateOffsets  [stateWords]string
		Rows          []struct {
			Input struct {
				Name, Mode          string
				Start               [2]int
				Height, Life, Delay int
				Velocity            [3]int
				Gravity             int
				Follow              bool
				Frames              [][4]int
			}
			Frames []struct {
				Active bool
				State  [stateWords]int
				Pixels [][3]int
			}
		}
	}
	raw, err := os.ReadFile("testdata/particle_follow_motion_original_4b0020.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(fixture.Rows) != 9 {
		t.Fatal("unexpected GAME.EXE particle movement capture")
	}

	spriteName := writeParticleSourcePCX(t)
	connected := memmap.PtrUint32(0x5D4594, clientConnectedFlagOffset_69B828)
	oldConnection, oldYellow := *connected, legacy.Get_nox_color_yellow_2589772()
	*connected = 1
	legacy.Set_nox_color_yellow_2589772(0x7fe07fe0)
	t.Cleanup(func() {
		*connected = oldConnection
		legacy.Set_nox_color_yellow_2589772(oldYellow)
	})

	for _, row := range fixture.Rows {
		t.Run(row.Input.Name, func(t *testing.T) {
			in := row.Input
			owner, pix, window, seat := newParticleRegistrationHeadless4B01B0(t)
			t.Cleanup(owner.r.Bag.Free)
			origin := image.Pt(in.Start[0], in.Start[1])
			follower := &client.Drawable{NetCode32: 0x1234, WorldPosition: origin}
			owner.r.Data().SetColor2Packed(0x7fff7fff)
			var p *particleFx
			switch in.Mode {
			case "default":
				p = owner.newParticleEffect_4AF990(origin, in.Height, in.Life, nil)
				p.pointSize, p.delayTicks = 2, in.Delay
				p.velocityX16, p.velocityY16, p.velocityZ16 = in.Velocity[0], in.Velocity[1], in.Velocity[2]
				p.verticalAcceleration16 = in.Gravity
				if in.Follow {
					p.setFollowDrawable_4AFB10(follower)
				}
			case "oscillating":
				sprite := owner.r.Bag.LoadExternalImage(3, spriteName)
				if sprite == nil {
					t.Fatal("particle source sprite was not loaded")
				}
				follower.LastDrawnImage = unsafe.Pointer(sprite.C())
				c := &Client{Client: &client.Client{}, r: owner.r}
				c.Objs.DrawableHead_6D3DC0 = follower
				packet := spriteParticleFXPacket49251C(2, uint16(follower.NetCode32), 1, 0, uint16(in.Life))
				if got := c.receiveSpriteParticleFX_49251C(packet); got != 14 || len(owner.byHandle) != 1 {
					t.Fatalf("sprite effect consumed %d bytes and created %d particles", got, len(owner.byHandle))
				}
				for _, slot := range owner.byHandle {
					p = slot
				}
			default:
				t.Fatalf("unknown particle update %q", in.Mode)
			}
			if len(in.Frames) != len(row.Frames) {
				t.Fatal("particle capture input and output lengths differ")
			}
			wantPixels := make([]uint16, len(pix.Pix))
			for i, frame := range row.Frames {
				motion := in.Frames[i]
				follower.PreviousPositionX, follower.PreviousPositionY = uint32(motion[0]), uint32(motion[1])
				follower.WorldPosition = image.Pt(motion[2], motion[3])
				clear(pix.Pix)
				clear(wantPixels)
				for _, point := range frame.Pixels {
					wantPixels[pix.PixOffset(point[0], point[1])] = uint16(point[2])
				}
				owner.Draw()
				state := [stateWords]int{
					p.pos.X, p.pos.Y, p.ageTicks, p.delayTicks, p.ticksLeft, p.horizontalOffset, p.horizontalVelocity,
					p.x16, p.y16, p.z16, p.velocityX16, p.velocityY16, p.velocityZ16,
				}
				active := owner.particleForHandle(p.handle) == p
				if state != frame.State || active != frame.Active {
					t.Errorf("frame %d state=%v live=%t, want state=%v live=%t", i, state, active, frame.State, frame.Active)
				}
				presentParticleRegistration4B01B0(t, pix, window, seat, wantPixels, i)
			}
		})
	}
}
