package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
)

func TestRayFXReceiverMatchesGAMEEXE_492094(t *testing.T) {
	raw, err := os.ReadFile("testdata/transient_ray_receiver_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		SparksEntry, DrawOnlyEntry, GameExeSHA256 string
		Cases                                     []struct {
			Input struct {
				Name, Edit   string
				Op, EditedOp byte
				Route        [4]uint16
				Connected    bool
			}
			Consumed  int
			Draw      [][5]uint16
			Lightning [][5]int
			Plasma    [][4]int
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.SparksEntry != "0x00492094" || reference.DrawOnlyEntry != "0x00492124" ||
		reference.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(reference.Cases) != 16 {
		t.Fatal("unexpected original ray receiver reference")
	}

	for _, tc := range reference.Cases {
		t.Run(tc.Input.Name, func(t *testing.T) {
			input := tc.Input
			packet := [rayFXPacketSize48EA70 + 1]byte{}
			writeRay := func(op byte, points [4]uint16) {
				packet[0] = op
				for index, word := range points {
					binary.LittleEndian.PutUint16(packet[1+2*index:], word)
				}
			}
			writeRay(input.Op, input.Route)
			packet[rayFXPacketSize48EA70] = byte(netmsg.MSG_KEEP_ALIVE)

			var draws [][5]uint16
			var lightning [][5]int
			var plasma [][4]int
			hooks := rayFXHooks492094{
				connected: func() bool {
					if input.Edit == "connection" {
						writeRay(input.EditedOp, [4]uint16{60, 50, 400, 500})
					}
					return input.Connected
				},
				drawRay: func(data *[rayFXPacketSize48EA70]byte) {
					if data != (*[rayFXPacketSize48EA70]byte)(packet[:]) {
						t.Fatal("ray constructor received a copy of the packet")
					}
					drawing := [5]uint16{uint16(data[0])}
					for index := range 4 {
						drawing[index+1] = binary.LittleEndian.Uint16(data[1+2*index:])
					}
					draws = append(draws, drawing)
					if input.Edit == "draw" {
						writeRay(input.EditedOp, [4]uint16{55, 101, 600, 4000})
					}
				},
				lightningSparks: func(from, to image.Point) {
					lightning = append(lightning, [5]int{73, from.X, from.Y, to.X, to.Y})
				},
				plasmaEndSparks: func(to image.Point) {
					plasma = append(plasma, [4]int{73, to.X, to.Y, 10})
				},
			}
			if got := handleRayFX_492094(netmsg.Op(input.Op), packet[:], hooks); got != tc.Consumed {
				t.Fatalf("consumed %d bytes, want %d", got, tc.Consumed)
			}
			if !slices.Equal(draws, tc.Draw) {
				t.Errorf("draw calls = %v, want %v", draws, tc.Draw)
			}
			if !slices.Equal(lightning, tc.Lightning) || !slices.Equal(plasma, tc.Plasma) {
				t.Errorf("lightning = %v and plasma = %v, want %v/%v", lightning, plasma, tc.Lightning, tc.Plasma)
			}
			if packet[rayFXPacketSize48EA70] != byte(netmsg.MSG_KEEP_ALIVE) {
				t.Errorf("next opcode = %#x", packet[rayFXPacketSize48EA70])
			}
		})
	}
}
