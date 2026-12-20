package server

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestTeleportWaypointAgainstGameEXE(t *testing.T) {
	// The original 00579F00 runs the list and team predicates, 00415FA0
	// logic RNG and 00535250 wall tracing on the supplied world.
	data, err := os.ReadFile("testdata/teleport_waypoint_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                                   string
		Control                                uint16
		CTF                                    bool
		Team, Cursor, CountBefore, OutputAlias int
		Return, CountAfter, CursorAfter        int
		Before, After                          []uint32
		Walls                                  [][4]int
		WaypointWordsAfter                     [][3]uint32
		RandomCalls                            [][3]int
		Rays                                   []struct {
			From, To [2]uint32
			Flags    MapTraceFlags
			Result   int
		}
		Waypoints []struct {
			Position [2]uint32
			Flags    uint32
			Mask     byte
		}
		World []struct {
			Class      object.Class
			Team       TeamID
			Home, Live [2]uint32
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	point := func(words [2]uint32) types.Pointf {
		return types.Ptf(math.Float32frombits(words[0]), math.Float32frombits(words[1]))
	}
	rayCount, drawCount := 0, 0
	for _, tc := range cases {
		rayCount += len(tc.Rays)
		drawCount += len(tc.RandomCalls)
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Control != 0x0e3f {
				t.Fatalf("native floating-point control word = %#x, want 0x0e3f", tc.Control)
			}
			beforeCTF := noxflags.HasGame(noxflags.GameModeCTF)
			setCTF := func(enabled bool) {
				if enabled {
					noxflags.SetGame(noxflags.GameModeCTF)
				} else {
					noxflags.UnsetGame(noxflags.GameModeCTF)
				}
			}
			setCTF(tc.CTF)
			t.Cleanup(func() { setCTF(beforeCTF) })

			world := newDirectedVisionMap(t)
			world.Rand.init(nil)
			world.Rand.Logic.Reset(tc.Cursor)
			world.WPs.teleportWaypointCount_83C804 = tc.CountBefore
			world.Walls.definitionCount_611C28 = 1
			world.Walls.definitions_865C20[0].Flags = WallDefBlocksSight
			for _, placement := range tc.Walls {
				position := image.Pt(placement[0], placement[1])
				bucket, valid := wallArrayInd(position)
				if !valid || world.Walls.byPos[bucket] != nil {
					t.Fatalf("unexpected wall fixture at %v", position)
				}
				world.Walls.byPos[bucket] = &Wall{GridX: byte(position.X), GridY: byte(position.Y), Direction: byte(placement[2]), WallFlags: wall.Flags(placement[3])}
			}

			waypoints := make([]Waypoint, len(tc.Waypoints))
			for i := len(waypoints) - 1; i >= 0; i-- {
				input := tc.Waypoints[i]
				waypoint := &waypoints[i]
				waypoint.WorldPosition = point(input.Position)
				waypoint.Flags, waypoint.LinkFlags = input.Flags, input.Mask
				binary.LittleEndian.PutUint32(waypoint.NameBuf[:], 0x31323334)
				waypoint.WpNext = world.WPs.List
				world.WPs.List = waypoint
			}
			objects := make([]Object, len(tc.World))
			updates := make([]FlagUpdateData4EA490, len(tc.World))
			for i := len(objects) - 1; i >= 0; i-- {
				input := tc.World[i]
				updates[i].Home = point(input.Home)
				objects[i] = Object{
					ObjClass:      input.Class,
					TeamVal:       ObjectTeam{ID: input.Team},
					WorldPosition: point(input.Live),
					UpdateData:    unsafe.Pointer(&updates[i]),
					ObjNext:       world.Objs.First(),
				}
				world.Objs.SetObjects(&objects[i])
			}
			var unit *Object
			if tc.Team >= 0 {
				unit = &Object{TeamVal: ObjectTeam{ID: TeamID(tc.Team)}}
			}
			var output types.Pointf
			out := &output
			switch {
			case tc.OutputAlias < 0:
				out = nil
			case tc.OutputAlias > 0:
				out = (*types.Pointf)(unsafe.Pointer(&waypoints[tc.OutputAlias-1].WorldPosition.Y))
			default:
				output = point([2]uint32(tc.Before))
			}

			if result := world.SelectTeleportWaypoint_579F00(out, unit); result != tc.Return {
				t.Errorf("teleport success = %d, want %d", result, tc.Return)
			}
			if out != nil {
				actual := []uint32{math.Float32bits(out.X), math.Float32bits(out.Y)}
				if !slices.Equal(actual, tc.After) {
					t.Errorf("output = %08x, want %08x", actual, tc.After)
				}
			}
			if count, cursor := world.WPs.teleportWaypointCount_83C804, world.Rand.Logic.Index(); count != tc.CountAfter || cursor != tc.CursorAfter {
				t.Errorf("candidate count/cursor = %d/%d, want %d/%d", count, cursor, tc.CountAfter, tc.CursorAfter)
			}
			for i, actual := range waypoints {
				words := [3]uint32{
					math.Float32bits(actual.WorldPosition.X), math.Float32bits(actual.WorldPosition.Y),
					binary.LittleEndian.Uint32(actual.NameBuf[:]),
				}
				if words != tc.WaypointWordsAfter[i] {
					t.Errorf("waypoint %d words = %08x, want %08x", i+1, words, tc.WaypointWordsAfter[i])
				}
			}
			for i, ray := range tc.Rays {
				if clear := world.MapTraceRayAt(point(ray.From), point(ray.To), nil, nil, ray.Flags); clear != (ray.Result == 1) {
					t.Errorf("native candidate ray %d = clear %t, want %t", i+1, clear, ray.Result == 1)
				}
			}
		})
	}
	if len(cases) != 13 || rayCount != 8 || drawCount != 11 {
		t.Fatalf("capture coverage = %d cases, %d rays, %d draws", len(cases), rayCount, drawCount)
	}
}
