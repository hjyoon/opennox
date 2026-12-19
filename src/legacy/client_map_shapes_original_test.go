package legacy

import (
	"encoding/hex"
	"encoding/json"
	"image"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE runs both special object loaders, the shared drawable record reader,
// and the original box and wall-coordinate calculations. The fixture supplies
// stream and drawable storage, and records the wall registration.
// Its stack starts cleared for old records that omit the team or status fields.
func TestOriginalClientMapShapeTransfers(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_CLIENT_MAP_SHAPES")
	if path == "" {
		path = "testdata/client_map_shapes_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixtures struct {
		DoorDirections [16]int32
		Cases          []struct {
			Type          int32
			Class         uint32
			Kind, Input   string
			Version, Base int16
			Fail          bool
			Result        int32
			Consumed      int
			Trace         [][4]uint32
			State         [8]uint32
			Box           [10]uint32
		}
	}
	if err := json.Unmarshal(raw, &fixtures); err != nil || len(fixtures.Cases) < 15 {
		t.Fatalf("invalid original client map shape trace %s: %v", path, err)
	}

	// The legacy-only test binary does not initialize the game's data blobs.
	for i, value := range fixtures.DoorDirections {
		slot := memmap.PtrInt32(0x587000, client.DoorDirectionVectorsOffset_5B6E58+uintptr(4*i))
		previous := *slot
		*slot = value
		t.Cleanup(func() { *slot = previous })
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		noxflags.SetGame(noxflags.GameHost)
		t.Cleanup(func() { noxflags.UnsetGame(noxflags.GameHost) })
	}

	var differences, eventCount int
	for index, tc := range fixtures.Cases {
		input, err := hex.DecodeString(tc.Input)
		if err != nil {
			t.Fatalf("case %d has invalid stream data: %v", index, err)
		}
		dr := client.Drawable{
			TypeIDVal:              uint32(tc.Type),
			ObjClass:               object.Class(tc.Class),
			ObjFlags:               0x01020080,
			XStatusFlags:           0x876543AB,
			NetCode32:              0x64718293,
			LastNetworkUpdateFrame: 0xA1B2C3D4,
			AngleOrIdleState:       0x94,
		}
		dr.TeamVal.ID = 4
		colors := dr.UnionPlateColors()
		colors.PrimaryRGBAndSecondaryRed = 0xC4D3E2F1
		colors.SecondaryGreenBlue = 0x8798A9BA
		box := &dr.Shape.Box
		*box = server.ShapeBox{
			Width: 7.25, Height: 9.5,
			NorthX: 1, NorthY: 2, WestX: 3, WestY: 4,
			EastX: 5, EastY: 6, SouthX: 7, SouthY: 8,
		}

		consumed := 0
		var trace [][4]uint32
		services := clientMapObjectServices{
			transferBytes: func(dst []byte) {
				trace = append(trace, [4]uint32{1, uint32(len(dst)), math.Float32bits(box.Width), uint32(dr.ObjFlags)})
				consumed += copy(dst, input[consumed:])
			},
			skipBytes: func(size int32) {
				trace = append(trace, [4]uint32{2, uint32(size)})
				consumed += int(size)
				if consumed < 0 || consumed > len(input) {
					t.Fatalf("case %d skipped outside the fixture", index)
				}
			},
			loadDrawable: func(typeIndex int32, position image.Point) *client.Drawable {
				trace = append(trace, [4]uint32{3, uint32(typeIndex), uint32(position.X), uint32(position.Y)})
				if tc.Fail {
					return nil
				}
				dr.WorldPosition = position
				return &dr
			},
			attachToWall: func(d *client.Drawable, x, y int32) {
				if d != &dr {
					t.Fatalf("case %d registered the wrong door", index)
				}
				trace = append(trace, [4]uint32{4, uint32(x), uint32(y), dr.LastNetworkUpdateFrame})
			},
			markLoadError: func() {
				trace = append(trace, [4]uint32{5})
			},
			truncatePosition: func(position float32) int32 {
				trace = append(trace, [4]uint32{6, math.Float32bits(position)})
				return server.X87TruncateSignedDWORD419A70(position)
			},
		}
		kind := clientMapImmobileObject
		if tc.Kind == "plate" {
			kind = clientMapPressurePlate
		}
		result := readClientMapObjectPayload(tc.Type, kind, services)
		state := [8]uint32{
			uint32(dr.ObjFlags), dr.XStatusFlags, dr.NetCode32, dr.LastNetworkUpdateFrame,
			uint32(dr.TeamVal.ID), uint32(dr.AngleOrIdleState), colors.PrimaryRGBAndSecondaryRed, colors.SecondaryGreenBlue,
		}
		shape := [10]uint32{
			math.Float32bits(box.Width), math.Float32bits(box.Height),
			math.Float32bits(box.NorthX), math.Float32bits(box.NorthY),
			math.Float32bits(box.WestX), math.Float32bits(box.WestY),
			math.Float32bits(box.EastX), math.Float32bits(box.EastY),
			math.Float32bits(box.SouthX), math.Float32bits(box.SouthY),
		}
		eventCount += len(trace)
		if result != tc.Result || consumed != tc.Consumed || state != tc.State || shape != tc.Box ||
			!slices.Equal(trace, tc.Trace) {
			differences++
			if differences <= 10 {
				t.Logf("case %d %s version %d/%d: result %d/%d consumed %d/%d state %08x/%08x box %08x/%08x",
					index, tc.Kind, tc.Version, tc.Base, result, tc.Result, consumed, tc.Consumed, state, tc.State, shape, tc.Box)
				for i := 0; i < min(len(trace), len(tc.Trace)); i++ {
					if trace[i] != tc.Trace[i] {
						t.Logf("first different service event %d: %v versus %v", i, trace[i], tc.Trace[i])
						break
					}
				}
			}
		}
	}
	t.Logf("original client map shape cases=%d service events=%d differences=%d", len(fixtures.Cases), eventCount, differences)
	if differences != 0 {
		t.Fail()
	}
}
