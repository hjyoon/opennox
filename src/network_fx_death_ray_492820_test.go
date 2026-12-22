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

func TestDeathRayFXPacketWidth_492820(t *testing.T) {
	packet := [rayFXPacketSize48EA70]byte{byte(netmsg.MSG_FX_DEATH_RAY)}
	for size := range len(packet) {
		if got := handleDeathRayFX_492820(packet[:size], deathRayFXHooks492820{}); got != -1 {
			t.Errorf("packet with %d bytes returned %d, want -1", size, got)
		}
	}
}

func observeDeathRaySpark_492820(drawable *client.Drawable) [8]int64 {
	motion := drawable.UnionSpark()
	return [8]int64{
		int64(motion.PositionXFixed12), int64(motion.PositionYFixed12),
		int64(drawable.AngleOrIdleState), int64(motion.Speed),
		int64(motion.ExpireFrame), int64(motion.StartFrame),
		int64(drawable.Elevation), int64(drawable.VerticalSpeed),
	}
}

func TestDeathRayFXMatchesGAMEEXE_492820(t *testing.T) {
	raw, err := os.ReadFile("testdata/death_ray_packet_492820_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		OriginalSHA256 string
		Entry          string
		Cases          []struct {
			Name                  string
			Origin, Target        [2]uint16
			OriginChanged         *[2]uint16
			Type, TypeChanged     int
			Connected             bool
			FailEvery             int
			Frame, FrameStep      uint32
			Consumed              int
			Spawn                 [][3]int
			Random                [][2]int
			Clocks                []uint32
			Effects, BeforeRandom [][8]int64
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.Entry != "0x00492820" || len(reference.Cases) != 17 ||
		reference.OriginalSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" {
		t.Fatal("unexpected original Death Ray reference")
	}

	for _, tc := range reference.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			packet := [rayFXPacketSize48EA70 + 1]byte{byte(netmsg.MSG_FX_DEATH_RAY)}
			for index, value := range [4]uint16{tc.Origin[0], tc.Origin[1], tc.Target[0], tc.Target[1]} {
				binary.LittleEndian.PutUint16(packet[1+index*2:], value)
			}
			packet[len(packet)-1] = byte(netmsg.MSG_KEEP_ALIVE)

			var (
				spawns       [][3]int
				randomCalls  [][2]int
				clocks       []uint32
				effects      [][8]int64
				beforeRandom [][8]int64
				pending      *client.Drawable
			)
			sparkType := tc.Type
			hooks := deathRayFXHooks492820{
				connected: func() bool { return tc.Connected },
				sparkType: func() int { return sparkType },
				spawn: func(typ int, pos image.Point) *client.Drawable {
					spawns = append(spawns, [3]int{typ, pos.X, pos.Y})
					if len(spawns) > len(tc.Spawn) {
						t.Fatalf("unexpected spark at attempt %d: type=%d pos=%v", len(spawns), typ, pos)
					}
					if tc.OriginChanged != nil && len(spawns) == 1 {
						binary.LittleEndian.PutUint16(packet[1:3], tc.OriginChanged[0])
						binary.LittleEndian.PutUint16(packet[3:5], tc.OriginChanged[1])
						sparkType = tc.TypeChanged
					}
					if tc.FailEvery != 0 && len(spawns)%tc.FailEvery == 0 {
						return nil
					}
					pending = new(client.Drawable)
					return pending
				},
				random: func(low, high int) int {
					index := len(randomCalls)
					randomCalls = append(randomCalls, [2]int{low, high})
					if len(effects) == 0 {
						beforeRandom = append(beforeRandom, observeDeathRaySpark_492820(pending))
					}
					return low + (13+17*index)%(high-low+1)
				},
				frame: func() uint32 {
					frame := tc.Frame + uint32(len(clocks))*tc.FrameStep
					clocks = append(clocks, frame)
					return frame
				},
				activate: func(drawable *client.Drawable) {
					effects = append(effects, observeDeathRaySpark_492820(drawable))
				},
			}
			if got := handleDeathRayFX_492820(packet[:], hooks); got != tc.Consumed {
				t.Fatalf("consumed %d bytes, want %d", got, tc.Consumed)
			}
			if !slices.Equal(spawns, tc.Spawn) {
				t.Errorf("spark positions and types = %v, want %v", spawns, tc.Spawn)
			}
			if !slices.Equal(randomCalls, tc.Random) || !slices.Equal(clocks, tc.Clocks) {
				t.Errorf("random arguments %v or frame reads %v differ from the reference", randomCalls, clocks)
			}
			if !slices.Equal(beforeRandom, tc.BeforeRandom) {
				t.Errorf("spark writes before random calls = %v, want %v", beforeRandom, tc.BeforeRandom)
			}
			if !slices.Equal(effects, tc.Effects) {
				t.Errorf("spark states = %v, want %v", effects, tc.Effects)
			}
		})
	}
}
