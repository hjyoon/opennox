package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
)

func TestManaBombCancelLiveReadsOriginal492B09(t *testing.T) {
	type allocationRun [4]int // Count, type, X, Y.
	var fixture struct {
		GameExeSHA256, Dispatcher, SparkTypeAddress string
		Cases                                       []struct {
			Input struct {
				Name, Edit string
				Connected  bool
				X, Y, Cyan int
				SuccessAt  []int
			}
			Connections, Balance, Random int
			SpawnRuns                    []allocationRun
			Activation                   []int
		}
	}
	raw, err := os.ReadFile("testdata/mana_bomb_cancel_live_original_492b09.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		fixture.Dispatcher != "0x00492ADE" || fixture.SparkTypeAddress != "0x006F9824" || len(fixture.Cases) != 8 {
		t.Fatal("unexpected original Mana Bomb Cancel reference")
	}
	for _, ref := range fixture.Cases {
		t.Run(ref.Input.Name, func(t *testing.T) {
			in := ref.Input
			packet := []byte{0xa3, 0, 0, 0, 0, 0xcc}
			cyan := in.Cyan
			updateOrigin := func(x, y, sparkType int) {
				binary.LittleEndian.PutUint16(packet[1:3], uint16(x))
				binary.LittleEndian.PutUint16(packet[3:5], uint16(y))
				cyan = sparkType
			}
			updateOrigin(in.X, in.Y, cyan)

			var calls, reads, rolls, allocations int
			var runs []allocationRun
			var activation []int
			hooks := manaBombCancelHooks48EA70{
				connected: func() bool {
					calls++
					if in.Edit == "connected" {
						updateOrigin(112, -238, 40)
					}
					return in.Connected
				},
				radius: func() int32 {
					reads++
					if in.Edit == "balance" {
						updateOrigin(143, 293, 41)
					}
					return 64
				},
				typeID: func() int { return cyan },
				random: func(min, max int) int {
					rolls++
					if in.Edit == "rolls" && allocations == 0 {
						switch max {
						case 64:
							updateOrigin(-180, 410, 44)
						case 255:
							updateOrigin(-210, 460, 47)
						}
					}
					return min
				},
				frame: func() uint32 { return 400 },
				spawn: func(typ int, pos image.Point) *client.Drawable {
					allocations++
					run := allocationRun{1, typ, pos.X, pos.Y}
					last := len(runs) - 1
					if last >= 0 && slices.Equal(runs[last][1:], run[1:]) {
						runs[last][0]++
					} else {
						runs = append(runs, run)
					}
					if allocations == 1 {
						switch in.Edit {
						case "failed-allocation":
							updateOrigin(54, 109, 52)
						case "publish-cyan":
							updateOrigin(in.X, in.Y, 55)
						}
					}
					if typ == 0 || !slices.Contains(in.SuccessAt, allocations) {
						return nil
					}
					return &client.Drawable{WorldPosition: pos}
				},
				activate: func(*client.Drawable) {
					activation = append(activation, allocations)
					if allocations == 1 && in.Edit == "activation" {
						updateOrigin(67, 141, 63)
					}
				},
			}
			if n := handleManaBombCancelNative48EA70(packet, hooks); n != 5 || packet[5] != 0xcc {
				t.Fatalf("consumed bytes and trailing byte = %d/%#x, want 5/0xcc", n, packet[5])
			}
			if calls != ref.Connections || reads != ref.Balance || rolls != ref.Random {
				t.Errorf("service counts = %d/%d/%d, want %d/%d/%d", calls, reads, rolls, ref.Connections, ref.Balance, ref.Random)
			}
			if !slices.Equal(runs, ref.SpawnRuns) || !slices.Equal(activation, ref.Activation) {
				t.Errorf("allocations = %v, want %v; activations = %v, want %v", runs, ref.SpawnRuns, activation, ref.Activation)
			}
		})
	}
}
