package opennox

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
)

func TestDeltaZFXMatchesGAMEEXE_493998(t *testing.T) {
	raw, err := os.ReadFile("testdata/delta_z_packet_493998_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Entry, GameExeSHA256 string
		Cases                []struct {
			Input struct {
				Name, Edit      string
				Connected, Miss bool
				Code            uint16
				Height, Bounce  byte
				Velocity        int8
				Frame           uint32
			}
			Consumed, FrameReads int
			Lookups              [][2]int
			Motion               [4]uint32
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.Entry != "0x00493998" || len(reference.Cases) != 12 ||
		reference.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" {
		t.Fatal("unexpected original Delta-Z reference")
	}

	for _, tc := range reference.Cases {
		t.Run(tc.Input.Name, func(t *testing.T) {
			input := tc.Input
			packet := [7]byte{byte(netmsg.MSG_FX_DELTAZ_SPELL_START)}
			writeMotion := func(code uint16, height byte, velocity int8, bounceScale byte) {
				binary.LittleEndian.PutUint16(packet[1:3], code)
				packet[3], packet[4], packet[5] = height, byte(velocity), bounceScale
			}
			writeMotion(input.Code, input.Height, input.Velocity, input.Bounce)
			packet[6] = byte(netmsg.MSG_KEEP_ALIVE)

			drawable := new(client.Drawable)
			motion := drawable.UnionVerticalMotion()
			motion.LastUpdateFrame = 0x11223344
			motion.HeightBits = 0x55667788
			motion.VerticalSpeedBits = 0x99aabbcc
			motion.BounceScaleBits = 0xddeeff00
			var lookups [][2]int
			var frameReads int
			hooks := deltaZFXHooks493998{
				connected: func() bool {
					if input.Edit == "connection" {
						writeMotion(0x9456, 16, -15, 14)
					}
					return input.Connected
				},
				byCode: func(code uint16) *client.Drawable {
					lookups = append(lookups, [2]int{int(code >> 15), int(code & 0x7fff)})
					if input.Edit == "lookup" {
						writeMotion(0x200, 8, -127, 255)
					}
					if input.Miss {
						return nil
					}
					return drawable
				},
				frame: func() uint32 {
					frameReads++
					if input.Edit == "frame" {
						writeMotion(0x300, 254, -128, 125)
					}
					return input.Frame
				},
			}
			if got := handleDeltaZFX_493998(packet[:], hooks); got != tc.Consumed {
				t.Fatalf("consumed %d bytes, want %d", got, tc.Consumed)
			}
			if !slices.Equal(lookups, tc.Lookups) || frameReads != tc.FrameReads {
				t.Errorf("lookups %v, frame reads %d, want %v/%d", lookups, frameReads, tc.Lookups, tc.FrameReads)
			}
			got := [4]uint32{motion.LastUpdateFrame, motion.HeightBits, motion.VerticalSpeedBits, motion.BounceScaleBits}
			if got != tc.Motion {
				t.Errorf("motion = %08x, want %08x", got, tc.Motion)
			}
			if packet[6] != byte(netmsg.MSG_KEEP_ALIVE) {
				t.Errorf("next opcode = %#x", packet[6])
			}
		})
	}
}
