package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
)

func TestVampirismFXMatchesGAMEEXE_49213E(t *testing.T) {
	raw, err := os.ReadFile("testdata/vampirism_packet_49213e_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		GameExeSHA256, Entry, Constructor string
		Cases                             []struct {
			Input struct {
				Name, Edit             string
				Connected              bool
				Amount                 uint16
				Route                  [4]uint16
				CachedType, LookupType int32
				FailEvery              int
			}
			Lookups, Consumed     int
			FinalType             int32
			Spawn, Random         [][3]int
			BeforeRadius, Effects [][5]uint32
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.Entry != "0x0049213E" || reference.Constructor != "0x00499490" ||
		reference.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(reference.Cases) != 18 {
		t.Fatal("unexpected original Vampirism reference")
	}

	for _, tc := range reference.Cases {
		t.Run(tc.Input.Name, func(t *testing.T) {
			input := tc.Input
			packet := [12]byte{byte(netmsg.MSG_FX_VAMPIRISM)}
			writeRoute := func(route [4]uint16) {
				for index, word := range route {
					binary.LittleEndian.PutUint16(packet[1+2*index:], word)
				}
			}
			writeRoute(input.Route)
			binary.LittleEndian.PutUint16(packet[9:], input.Amount)
			packet[11] = byte(netmsg.MSG_KEEP_ALIVE)

			cache := input.CachedType
			var (
				lookups               int
				spawns, random        [][3]int
				beforeRadius, effects [][5]uint32
				pending               *client.Drawable
			)
			payload := func(drawable *client.Drawable) *[5]uint32 {
				return (*[5]uint32)(unsafe.Pointer(&drawable.Union))
			}
			hooks := vampirismFXHooks49213E{
				connected: func() bool { return input.Connected },
				orbType:   &cache,
				lookupType: func() int32 {
					lookups++
					if input.Edit == "lookup" {
						writeRoute([4]uint16{40280, 180, 1000, 2000})
						binary.LittleEndian.PutUint16(packet[9:], 8)
					}
					return input.LookupType
				},
				random: func(low, high int) int {
					index := len(random)
					value := low + (13+17*index)%(high-low+1)
					random = append(random, [3]int{low, high, value})
					if low == 3 && high == 10 {
						if pending == nil {
							t.Fatal("rolled a glow radius without a drawable")
						}
						beforeRadius = append(beforeRadius, *payload(pending))
					}
					if input.Edit == "jitter" && index == 2 {
						writeRoute([4]uint16{3133, 4141, 23, 115})
						cache = 88
					}
					return value
				},
				spawn: func(typ int, point image.Point) *client.Drawable {
					spawns = append(spawns, [3]int{typ, point.X, point.Y})
					if input.Edit == "allocation" && len(spawns) == 1 {
						writeRoute([4]uint16{55, 32768, 240, 217})
						binary.LittleEndian.PutUint16(packet[9:], 65535)
						cache = 99
					}
					if input.FailEvery != 0 && len(spawns)%input.FailEvery == 0 {
						return nil
					}
					pending = new(client.Drawable)
					*payload(pending) = [5]uint32{0x11223344, 0x55667788, 0x99aabbcc, 0xddeeff00, 0x13572468}
					return pending
				},
				activate: func(drawable *client.Drawable) {
					if drawable != pending {
						t.Fatal("activated an unrelated drawable")
					}
					effects = append(effects, *payload(drawable))
				},
			}
			if got := handleVampirismFX_49213E(packet[:], hooks); got != tc.Consumed {
				t.Fatalf("consumed %d bytes, want %d", got, tc.Consumed)
			}
			if lookups != tc.Lookups || cache != tc.FinalType || packet[11] != byte(netmsg.MSG_KEEP_ALIVE) {
				t.Errorf("lookups=%d cache=%d next opcode=%#x, want %d/%d/%#x",
					lookups, cache, packet[11], tc.Lookups, tc.FinalType, netmsg.MSG_KEEP_ALIVE)
			}
			if !slices.Equal(spawns, tc.Spawn) {
				t.Errorf("allocated %v, want %v", spawns, tc.Spawn)
			}
			if !slices.Equal(random, tc.Random) {
				t.Errorf("random calls %v, want %v", random, tc.Random)
			}
			if !slices.Equal(beforeRadius, tc.BeforeRadius) {
				t.Errorf("payload before radius roll = %x, want %x", beforeRadius, tc.BeforeRadius)
			}
			if !slices.Equal(effects, tc.Effects) {
				t.Errorf("linked payloads = %x, want %x", effects, tc.Effects)
			}
		})
	}
}
