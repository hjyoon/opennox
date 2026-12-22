package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

func TestTurnUndeadFXLiveOriginal499880(t *testing.T) {
	type allocationRun [4]int // Count, type, X, Y.
	type activationState [8]int64
	var fixture struct {
		GameExeSHA256, Dispatcher, Constructor string
		Rows                                   []struct {
			Input struct {
				Name, Edit         string
				Connected          bool
				X, Y, Typ, Resolve int
				FailAt             []int
			}
			Connections, TypeLookups int
			Runs                     []allocationRun
			Activation               []activationState
			Sight                    []int
		}
	}
	raw, err := os.ReadFile("testdata/turn_undead_fx_live_original_499880.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		fixture.Dispatcher != "0x004924E5" || fixture.Constructor != "0x00499880" || len(fixture.Rows) != 9 {
		t.Fatal("unexpected original Turn Undead reference")
	}
	for _, ref := range fixture.Rows {
		t.Run(ref.Input.Name, func(t *testing.T) {
			in := ref.Input
			packet := []byte{0xa0, 0, 0, 0, 0, 0xcc}
			typeCache := turnUndeadTypeCacheForTest(t)
			update := func(x, y, typ int) {
				binary.LittleEndian.PutUint16(packet[1:3], uint16(x))
				binary.LittleEndian.PutUint16(packet[3:5], uint16(y))
				*typeCache = uint32(typ)
			}
			update(in.X, in.Y, in.Typ)
			var connections, lookups, allocated int
			var runs []allocationRun
			var activation []activationState
			var sight []int
			connected := func() bool {
				connections++
				if in.Edit == "connect" {
					update(125, -300, 93)
				}
				return in.Connected
			}
			hooks := legacy.TurnUndeadEffectHooks499880{
				Lookup: func(name string) int {
					lookups++
					if name != "UndeadKiller" {
						t.Fatalf("Turn Undead type = %q", name)
					}
					if in.Edit == "lookup" {
						update(129, 215, 79)
					}
					return in.Resolve
				},
				Frame: func() uint32 {
					if allocated == 1 && in.Edit == "frame" {
						update(76, 310, 91)
					}
					return 1000
				},
				Spawn: func(typ int, pos image.Point) *client.Drawable {
					allocated++
					run := allocationRun{1, typ, pos.X, pos.Y}
					if last := len(runs) - 1; last >= 0 && slices.Equal(runs[last][1:], run[1:]) {
						runs[last][0]++
					} else {
						runs = append(runs, run)
					}
					if allocated == 1 {
						switch in.Edit {
						case "allocate":
							update(132, 220, 94)
						case "failure":
							update(-58, 410, 98)
						case "publish":
							update(in.X, in.Y, 99)
						}
					}
					if typ == 0 || slices.Contains(in.FailAt, allocated) {
						return nil
					}
					return &client.Drawable{WorldPosition: pos, EffectDirectionWord: 0xabcd9876, PredictionDampingBits: 0xffffffff}
				},
				Activate: func(dr *client.Drawable) {
					if dr.SecondaryClientUpdateFuncPtr != legacy.Get_nox_xxx_sprite_4CA540() {
						t.Error("Turn Undead drawable uses a different secondary callback")
					}
					activation = append(activation, activationState{
						int64(allocated), int64(dr.EffectDirectionWord), int64(dr.PredictionVelocityXBits),
						int64(dr.PredictionVelocityYBits), int64(dr.PredictionDampingBits), int64(dr.AnimationStartFrame),
						int64(int32(dr.EffectReferenceX)), int64(int32(dr.EffectReferenceY)),
					})
				},
				SightDestroy: func(*client.Drawable) {
					sight = append(sight, allocated)
					if allocated == 1 && in.Edit == "sight" {
						update(84, 375, 87)
					}
				},
			}
			if n := handleTurnUndeadFXNative48EA70(packet, connected, hooks); n != 5 || packet[5] != 0xcc {
				t.Fatalf("consumed bytes and trailing byte = %d/%#x, want 5/0xcc", n, packet[5])
			}
			if connections != ref.Connections || lookups != ref.TypeLookups || !slices.Equal(runs, ref.Runs) {
				t.Errorf("connections, lookups and allocations = %d/%d/%v, want %d/%d/%v",
					connections, lookups, runs, ref.Connections, ref.TypeLookups, ref.Runs)
			}
			if !slices.Equal(activation, ref.Activation) || !slices.Equal(sight, ref.Sight) {
				t.Errorf("activation state/sight registration differs, counted %d/%d, want %d/%d",
					len(activation), len(sight), len(ref.Activation), len(ref.Sight))
			}
		})
	}
}
