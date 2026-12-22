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

func TestPointAndBurstSparksOriginalPacketOrder(t *testing.T) {
	var reference struct {
		GameExeSHA256, PointEmitter, ExplosionEmitter string
		Cases                                         []struct {
			Input struct {
				Name, Edit                                    string
				Op                                            byte
				Connected, Cold, SuccessBoom, UnresolvedSpark bool
				Frame, Advance                                uint32
				Pos                                           [2]int
				Strength                                      byte
				SuccessAt                                     []int
			}
			Events             []string
			Sparks             [][9]int64
			Spawn              [][4]int
			Attempts, Consumed int
		}
	}
	data, err := os.ReadFile("testdata/point_burst_fx_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		reference.PointEmitter != "0x00499610" || reference.ExplosionEmitter != "0x0049A150" || len(reference.Cases) != 18 {
		t.Fatal("unexpected original spark reference")
	}
	for _, tc := range reference.Cases {
		t.Run(tc.Input.Name, func(t *testing.T) {
			in := tc.Input
			isBurst := in.Op == byte(netmsg.MSG_FX_SPARK_EXPLOSION)
			packet := make([]byte, tc.Consumed+1)
			packet[0], packet[tc.Consumed] = in.Op, 0xcc
			writePacket := func(pos [2]int, strength byte) {
				binary.LittleEndian.PutUint16(packet[1:3], uint16(pos[0]))
				binary.LittleEndian.PutUint16(packet[3:5], uint16(pos[1]))
				if isBurst {
					packet[5] = strength
				}
			}
			writePacket(in.Pos, in.Strength)
			baseBurstTypes := sparkExplosionFXTypes{41, 42, 43}
			cache := baseBurstTypes
			if in.Cold {
				cache = sparkExplosionFXTypes{}
			}
			pointType := 71 + int(in.Op) - int(netmsg.MSG_FX_BLUE_SPARKS)
			frame := in.Frame
			attempts := 0
			var boom *client.Drawable
			var events []string
			var sparks [][9]int64
			var spawns [][4]int
			record := func(format string, args ...any) {
				events = append(events, fmt.Sprintf(format, args...))
			}
			connected := func() bool {
				record("connected")
				if in.Edit == "connected" {
					writePacket([2]int{-9, 385}, 171)
					pointType = 99
					cache.spark_6F9868 = 81
				}
				return in.Connected
			}
			lookup := func(name string) int {
				record("lookup %s", name)
				switch name {
				case "Spark":
					if in.UnresolvedSpark {
						return 0
					}
					return baseBurstTypes.spark_6F9868
				case "MediumFireBoom":
					return baseBurstTypes.mediumFireBoom_6F986C
				case "FireBoom":
					if in.Edit == "lookup" {
						writePacket([2]int{-35, 272}, 170)
					}
					return baseBurstTypes.fireBoom_6F8AD8
				default:
					t.Fatalf("unexpected sprite lookup %q", name)
					return 0
				}
			}
			spawn := func(typ int, pos image.Point) *client.Drawable {
				attempts++
				last := len(spawns) - 1
				if last >= 0 && spawns[last][0] == typ && spawns[last][1] == pos.X && spawns[last][2] == pos.Y {
					spawns[last][3]++
				} else {
					spawns = append(spawns, [4]int{typ, pos.X, pos.Y, 1})
				}
				boomSpawn := isBurst && (typ == 42 || typ == 43 || typ == 82 || typ == 83)
				if boomSpawn && !in.SuccessBoom || !boomSpawn && !slices.Contains(in.SuccessAt, attempts) {
					return nil
				}
				dr := &client.Drawable{WorldPosition: pos.Add(image.Pt(4, -3)), Elevation: 99, SpriteZOffset: 0xffef}
				if boomSpawn {
					boom = dr
				}
				return dr
			}
			random := func(low, high int) int {
				record("random %d %d", low, high)
				if high == 64 || high == 96 {
					frame += in.Advance
				}
				return low
			}
			loadFrame := func() uint32 {
				record("frame %d", frame)
				return frame
			}
			activate := func(dr *client.Drawable) {
				if dr == boom {
					record("boom")
					return
				}
				record("activate %d", attempts)
				fx := dr.UnionSpark()
				sparks = append(sparks, [9]int64{int64(fx.PositionXFixed12), int64(fx.PositionYFixed12),
					int64(fx.Speed), int64(fx.StartFrame), int64(fx.ExpireFrame), int64(dr.AngleOrIdleState),
					int64(dr.Elevation), int64(int16(dr.SpriteZOffset)), int64(dr.VerticalSpeed)})
				if len(sparks) == 1 && (in.Edit == "burst-up" || in.Edit == "burst-down") {
					strength := byte(170)
					if in.Edit == "burst-up" {
						strength = 171
					}
					writePacket([2]int{-22, 372}, strength)
					cache = sparkExplosionFXTypes{81, 82, 83}
				}
			}

			var consumed int
			if isBurst {
				consumed = handleSparkExplosionFXNative48EA70(packet, &cache, sparkExplosionFXHooks48EA70{
					lookup:    lookup,
					connected: connected, spawn: spawn, random: random, frame: loadFrame, activate: activate,
				})
			} else {
				consumed = handlePointSparkFXNative48EA70(netmsg.Op(in.Op), packet, pointSparkFXHooks48EA70{
					typeID:    func(pointSparkFXSpec48EA70) int { return pointType },
					connected: connected, spawn: spawn, random: random, frame: loadFrame, activate: activate,
				})
			}
			if consumed != tc.Consumed || packet[tc.Consumed] != 0xcc || attempts != tc.Attempts {
				t.Errorf("consumed/attempts = %d/%d, want %d/%d and untouched trailing byte",
					consumed, attempts, tc.Consumed, tc.Attempts)
			}
			if !slices.Equal(events, tc.Events) || !slices.Equal(spawns, tc.Spawn) || !slices.Equal(sparks, tc.Sparks) {
				t.Errorf("callbacks:\n got %v\nwant %v\nspawns:\n got %v\nwant %v\nsparks:\n got %v\nwant %v",
					events, tc.Events, spawns, tc.Spawn, sparks, tc.Sparks)
			}
		})
	}
}
