package opennox

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
)

func TestPointSpriteAndSmokeOriginalPacketOrder(t *testing.T) {
	var reference struct {
		GameExeSHA256, Dispatcher string
		Cases                     []struct {
			Input struct {
				Name, Edit      string
				Op              byte
				Pos             [2]int
				Cold, Connected bool
				FailureAt       []int
			}
			Events     []string
			Spawn      [][3]int
			Activation [][2]int
		}
	}
	data, err := os.ReadFile("testdata/point_sprite_smoke_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		reference.Dispatcher != "0x00492ADE" || len(reference.Cases) != 21 {
		t.Fatal("unexpected original point sprite and Smoke Blast reference")
	}
	for _, testCase := range reference.Cases {
		t.Run(testCase.Input.Name, func(t *testing.T) {
			input := testCase.Input
			op := netmsg.Op(input.Op)
			packet := [6]byte{input.Op, 0, 0, 0, 0, 0xcc}
			writePosition := func(x, y int) {
				binary.LittleEndian.PutUint16(packet[1:3], uint16(x))
				binary.LittleEndian.PutUint16(packet[3:5], uint16(y))
			}
			writePosition(input.Pos[0], input.Pos[1])
			originalPointType := 70 + int(op-netmsg.MSG_FX_EXPLOSION)
			pointType := originalPointType
			smokeTypes := smokeBlastFXTypes{smokeType_6F9898: 60, puffType_6F9894: 61}
			if input.Cold {
				pointType = 0
				smokeTypes = smokeBlastFXTypes{}
			}
			var events []string
			var spawns [][3]int
			var activations [][2]int
			drawables := make(map[*client.Drawable]int)
			connected := func() bool {
				events = append(events, "connected")
				if input.Edit == "connected" {
					writePosition(39, 189)
					pointType = 98
					smokeTypes = smokeBlastFXTypes{smokeType_6F9898: 93, puffType_6F9894: 94}
				}
				return input.Connected
			}
			lookup := func(name string) int {
				events = append(events, "lookup "+name)
				if input.Edit == "lookup" && name != "Smoke" {
					writePosition(33, 177)
				}
				switch name {
				case "Smoke":
					return 60
				case "Puff":
					return 61
				default:
					return originalPointType
				}
			}
			spawn := func(typ int, at image.Point) *client.Drawable {
				spawns = append(spawns, [3]int{typ, at.X, at.Y})
				index := len(spawns)
				if input.Edit == "first-sprite" && index == 1 {
					writePosition(-25, 278)
					smokeTypes.puffType_6F9894 = 77
				}
				if slices.Contains(input.FailureAt, index) {
					return nil
				}
				drawable := new(client.Drawable)
				drawables[drawable] = index
				return drawable
			}
			positionRolls := 0
			random := func(low, high int) int {
				events = append(events, fmt.Sprintf("random %d %d", low, high))
				if low != -15 {
					return 9
				}
				positionRolls++
				if input.Edit == "random-live" {
					switch positionRolls {
					case 1:
						writePosition(90, 320)
					case 2:
						writePosition(121, 342)
						smokeTypes.puffType_6F9894 = 82
					}
				}
				if positionRolls%2 != 0 {
					return -3
				}
				return 8
			}
			activate := func(drawable *client.Drawable) {
				index := drawables[drawable]
				activations = append(activations, [2]int{index, int(drawable.Elevation)})
				if input.Edit == "between-puffs" && index == 2 {
					writePosition(56, 299)
					smokeTypes.puffType_6F9894 = 90
				}
			}

			var consumed int
			if op == netmsg.MSG_FX_SMOKE_BLAST {
				consumed = handleSmokeBlastNative48EA70(packet[:], &smokeTypes, smokeBlastHooks48EA70{
					connected: connected,
					lookup:    lookup,
					spawn:     spawn,
					random:    random,
					activate:  activate,
				})
			} else {
				consumed = handlePointSpriteFXNative48EA70(op, packet[:], pointSpriteFXHooks48EA70{
					connected: connected,
					typeID: func(spec pointSpriteFXSpec48EA70) int {
						return resolvePointSpriteFXTypeNative48EA70(&pointType, spec.name, lookup)
					},
					spawn:    spawn,
					activate: activate,
				})
			}
			if consumed != 5 || packet[5] != 0xcc {
				t.Errorf("consumed %d bytes, trailing byte %#x, want 5/0xcc", consumed, packet[5])
			}
			if !slices.Equal(events, testCase.Events) || !slices.Equal(spawns, testCase.Spawn) || !slices.Equal(activations, testCase.Activation) {
				t.Errorf("events = %v, want %v\nspawns = %v, want %v\nregistrations = %v, want %v",
					events, testCase.Events, spawns, testCase.Spawn, activations, testCase.Activation)
			}
		})
	}
}
