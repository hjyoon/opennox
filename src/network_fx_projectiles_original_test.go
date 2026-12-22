package opennox

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/sound"
)

func TestProjectileFXOriginalPacketOrder(t *testing.T) {
	var reference struct {
		GameExeSHA256 string
		Entries       map[string]string
		Cases         []struct {
			Input struct {
				Name, Kind, Edit                  string
				Cold, Connected, Paused, NoPlayer bool
				Points                            [4]int
				Player                            [2]int
				Roll, AdvanceFrame, OffsetX       int
				OffsetY, FailMask, Lifetime       int
			}
			Events                  []string
			Sparks                  [][8]int64
			RayPayload              []uint32
			Spawns, Consumed, Cache int
		}
	}
	raw, err := os.ReadFile("testdata/projectile_fx_live_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		reference.Entries["sentry"] != "0x004921F3" || reference.Entries["ricochet"] != "0x0049271C" ||
		reference.Entries["green"] != "0x0049200C" || reference.Entries["quest"] != "0x00493D68" ||
		len(reference.Cases) != 28 {
		t.Fatal("unexpected reference for projectile effects")
	}
	for _, tc := range reference.Cases {
		t.Run(tc.Input.Name, func(t *testing.T) {
			in := tc.Input
			op := map[string]byte{"sentry": 0x95, "ricochet": 0x96, "green": 0x98, "quest": 0xf0}[in.Kind]
			spriteType := map[string]int{"sentry": 77, "ricochet": 88, "green": 99, "quest": 103}[in.Kind]
			packet := make([]byte, tc.Consumed+1)
			packet[0], packet[tc.Consumed] = op, 0xcc
			words := packet[1:tc.Consumed]
			if in.Kind == "quest" {
				packet[1] = 16
				words = packet[2:tc.Consumed]
			}
			setPacket := func(points [4]int, lifetime int) {
				for i, coord := range points[:min(len(words)/2, 4)] {
					binary.LittleEndian.PutUint16(words[i*2:], uint16(coord))
				}
				if len(words) == 10 {
					binary.LittleEndian.PutUint16(words[8:], uint16(lifetime))
				}
			}
			setPacket(in.Points, in.Lifetime)
			cache := spriteType
			if in.Cold {
				cache = 0
			}
			var events []string
			var sparks [][8]int64
			var spawned []*client.Drawable
			var frame uint32 = 100
			record := func(format string, args ...any) {
				events = append(events, fmt.Sprintf(format, args...))
			}
			connected := func() bool {
				record("connected")
				if in.Edit == "connected" {
					setPacket([4]int{150, 250, 180, 290}, 51)
					cache = spriteType + 1
				}
				return in.Connected
			}
			lookup := func(name string) int {
				record("lookup %s", name)
				if in.Edit == "lookup" {
					if in.Kind == "ricochet" {
						setPacket([4]int{-35, 62, 0, 0}, 52)
					} else {
						setPacket([4]int{110, 220, 170, 270}, 52)
					}
				}
				return spriteType
			}
			spawn := func(typ int, at image.Point) *client.Drawable {
				record("spawn %d %d %d", typ, at.X, at.Y)
				index := len(spawned)
				if index == 0 && in.Edit == "spawn" {
					if in.Kind == "ricochet" {
						setPacket([4]int{-37, 71, 0, 0}, 53)
						cache = spriteType + 1
					} else {
						setPacket([4]int{140, 210, 175, 276}, 53)
					}
				}
				var drawable *client.Drawable
				if in.FailMask&(1<<index) == 0 {
					drawable = &client.Drawable{WorldPosition: at.Add(image.Pt(in.OffsetX, in.OffsetY))}
				}
				spawned = append(spawned, drawable)
				return drawable
			}
			random := func(low, high int) int {
				record("random %d %d", low, high)
				if low == 5 && high == 20 {
					frame += uint32(in.AdvanceFrame)
				}
				if low == 0 && high == 100 {
					return in.Roll
				}
				return low
			}
			loadFrame := func() uint32 {
				record("frame %d", frame)
				return frame
			}
			activate := func(drawable *client.Drawable) {
				record("activate %d", slices.Index(spawned, drawable))
				effect := drawable.UnionSpark()
				sparks = append(sparks, [8]int64{int64(effect.PositionXFixed12), int64(effect.PositionYFixed12),
					int64(effect.Speed), int64(effect.StartFrame), int64(effect.ExpireFrame),
					int64(drawable.AngleOrIdleState), int64(drawable.Elevation), int64(drawable.VerticalSpeed)})
			}
			var consumed int
			switch in.Kind {
			case "sentry":
				consumed = handleSentryRayFXNative48EA70(packet, sentryRayFXHooks48EA70{
					connected: connected,
					queueRay: func(from, to image.Point) {
						record("queue %d %d %d %d", from.X, from.Y, to.X, to.Y)
						if in.Edit == "queue" {
							setPacket([4]int{110, 210, 150, 250}, 41)
						}
					},
					playerPos: func() (image.Point, bool) {
						record("player")
						if in.Edit == "player" {
							setPacket([4]int{130, 240, 150, 950}, 41)
						}
						return image.Pt(in.Player[0], in.Player[1]), !in.NoPlayer
					},
					playSound: func(id sound.ID, volume int) {
						record("sound %d %d", id, volume)
						if in.Edit == "sound" {
							setPacket([4]int{130, 310, 160, 350}, 41)
						}
					},
					paused: func() bool {
						record("paused")
						if in.Edit == "paused" {
							setPacket([4]int{150, 250, 190, 310}, 41)
						}
						return in.Paused
					},
					typeID: func() int { return cache },
					random: random, frame: loadFrame, spawn: spawn, activate: activate,
				})
			case "ricochet":
				consumed = handleRicochetFXNative48EA70(packet, &cache, ricochetFXHooks48EA70{
					connected: connected, lookup: lookup, random: random, frame: loadFrame, spawn: spawn, activate: activate,
				})
			case "green":
				consumed = handleGreenBoltFXNative48EA70(packet, &cache, greenBoltFXHooks48EA70{
					connected: connected, lookup: lookup, spawn: spawn,
				})
			case "quest":
				var handled bool
				consumed, handled = handleGauntletPacketNative48EA70(packet, gauntletPacketHooks48EA70{
					connected: connected, greenZapType: &cache, lookupType: lookup, spawn: spawn,
					decay: func(_ *client.Drawable, life int) { record("decay %d", life) },
				})
				if !handled {
					t.Fatal("Quest GreenZap was not handled")
				}
			default:
				t.Fatalf("unknown reference kind %q", in.Kind)
			}
			var rayPayload []uint32
			if len(tc.RayPayload) != 0 && len(spawned) != 0 && spawned[0] != nil {
				ray := spawned[0].UnionRay()
				rayPayload = []uint32{uint32(ray.UsesNetCodes), binary.LittleEndian.Uint32(ray.EffectParameter[:]),
					binary.LittleEndian.Uint32(ray.SourceEndpoint[:]), binary.LittleEndian.Uint32(ray.TargetEndpoint[:])}
			}
			if consumed != tc.Consumed || packet[tc.Consumed] != 0xcc || cache != tc.Cache || len(spawned) != tc.Spawns {
				t.Errorf("consumed=%d cache=%d spawns=%d; want %d/%d/%d and untouched trailing byte",
					consumed, cache, len(spawned), tc.Consumed, tc.Cache, tc.Spawns)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("callbacks:\n got %v\nwant %v", events, tc.Events)
			}
			if !slices.Equal(sparks, tc.Sparks) || !slices.Equal(rayPayload, tc.RayPayload) {
				t.Errorf("spark/ray payloads:\n got %v/%v\nwant %v/%v", sparks, rayPayload, tc.Sparks, tc.RayPayload)
			}
		})
	}
}
