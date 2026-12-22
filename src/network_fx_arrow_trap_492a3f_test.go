package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
)

func TestArrowTrapFXMatchesGAMEEXE_492A3F(t *testing.T) {
	raw, err := os.ReadFile("testdata/arrow_trap_packet_492a3f_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Entry, GameExeSHA256 string
		Cases                []struct {
			Input struct {
				Name, Edit         string
				Connected, Miss    bool
				X, Y               int16
				Variant            byte
				Cache, LookupTypes [2]int32
			}
			Lookups               [][2]int32
			FinalCache            [2]int32
			Spawn                 [][3]int
			Consumed, Activations int
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.Entry != "0x00492A3F" || len(reference.Cases) != 12 ||
		reference.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" {
		t.Fatal("unexpected original Arrow Trap reference")
	}

	for _, tc := range reference.Cases {
		t.Run(tc.Input.Name, func(t *testing.T) {
			input := tc.Input
			packet := [7]byte{byte(netmsg.MSG_FX_ARROW_TRAP)}
			writePosition := func(x, y int16, variant byte) {
				binary.LittleEndian.PutUint16(packet[1:3], uint16(x))
				binary.LittleEndian.PutUint16(packet[3:5], uint16(y))
				packet[5] = variant
			}
			writePosition(input.X, input.Y, input.Variant)
			packet[6] = byte(netmsg.MSG_KEEP_ALIVE)
			cache := input.Cache
			var lookups [][2]int32
			var spawns [][3]int
			var activations int
			drawable := new(client.Drawable)
			lookup := func(name string) int {
				index := len(lookups)
				names := [2]string{"ArrowTrap1Smoke", "ArrowTrap2Smoke"}
				if index >= len(names) || name != names[index] {
					t.Fatalf("lookup %d requested %q", index, name)
				}
				lookups = append(lookups, cache)
				if input.Edit == "types" && index == 1 {
					writePosition(170, -60, 2)
				}
				return int(input.LookupTypes[index])
			}
			hooks := arrowTrapFXHooks492A3F{
				connected: func() bool {
					if input.Edit == "connection" {
						writePosition(-150, 55, 2)
					}
					return input.Connected
				},
				smokeTypes: &cache,
				lookupType: lookup,
				spawn: func(typ int, pos image.Point) *client.Drawable {
					spawns = append(spawns, [3]int{typ, pos.X, pos.Y})
					if input.Miss {
						return nil
					}
					return drawable
				},
				activate: func(dr *client.Drawable) {
					if dr != drawable {
						t.Fatal("activated an unrelated drawable")
					}
					activations++
				},
			}
			if got := handleArrowTrapFX_492A3F(packet[:], hooks); got != tc.Consumed {
				t.Fatalf("consumed %d bytes, want %d", got, tc.Consumed)
			}
			if cache != tc.FinalCache || !slices.Equal(lookups, tc.Lookups) {
				t.Errorf("type lookups %v, cache %v, want %v/%v", lookups, cache, tc.Lookups, tc.FinalCache)
			}
			if !slices.Equal(spawns, tc.Spawn) || activations != tc.Activations {
				t.Errorf("spawns %v, activations %d, want %v/%d", spawns, activations, tc.Spawn, tc.Activations)
			}
			if packet[6] != byte(netmsg.MSG_KEEP_ALIVE) {
				t.Errorf("next opcode = %#x", packet[6])
			}
		})
	}
}
