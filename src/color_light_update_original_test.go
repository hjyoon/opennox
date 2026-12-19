package opennox

import (
	"encoding/hex"
	"encoding/json"
	"image"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// The reference runs GAME.EXE 004CE390 through the original animation
// helpers and setters. It observes frame and tick-rate reads and simulates
// the editor flag, list removal and target lookup services.
func TestOriginalColorLightUpdate(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_COLOR_LIGHT_UPDATE")
	if path == "" {
		path = "testdata/color_light_update_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Position, World, Size, TargetOffset [2]int32
		Data, FinalData                     string
		Counts, FinalCounts, Mode           uint32
		CountsAtEditor, CountsAtFirstFrame  *uint32
		Frame, FrameStep, FPS               uint32
		Editor, HasTarget                   bool
		Result                              int
		Events                              [][2]uint32
		Light                               [9]uint32
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 34 {
		t.Fatalf("invalid original ColorLight trace %s: %v", path, err)
	}

	var differences, flagChecks, removals, frameReads, tickRateReads, targetLookups int
	for index, tc := range cases {
		dr := client.Drawable{
			WorldPosition:         image.Pt(int(tc.Position[0]), int(tc.Position[1])),
			LightFlags:            0x1234fedc,
			LightIntensity:        9,
			LightRadius:           37,
			LightIntensityFixed16: 0x918273,
			LightColor:            noxrender.RGB{R: -10, G: 67, B: 119},
			LightDir:              0xc246,
			LightPenumbra:         0xb135,
			LightDirectionMode:    tc.Mode,
		}
		counts, data := dr.ColorLightKeyframeCountsWord(), dr.ColorLightData()
		*counts = tc.Counts
		if n, err := hex.Decode(data[:], []byte(tc.Data)); err != nil || n != len(data) {
			t.Fatalf("case %d has invalid ColorLight animation data: %v", index, err)
		}
		target := client.Drawable{
			WorldPosition: image.Pt(int(tc.Position[0]+tc.TargetOffset[0]), int(tc.Position[1]+tc.TargetOffset[1])),
		}
		vp := noxrender.Viewport{
			World: image.Rectangle{Min: image.Pt(int(tc.World[0]), int(tc.World[1]))},
			Size:  image.Pt(int(tc.Size[0]), int(tc.Size[1])),
		}
		tick := uint32(0)
		var events [][2]uint32
		result := updateColorLightDrawable4CE390(&vp, &dr, colorLightDrawableHooks4CE390{
			mapEditor: func() bool {
				events = append(events, [2]uint32{1, 0x200000})
				flagChecks++
				if tc.CountsAtEditor != nil {
					*counts = *tc.CountsAtEditor
				}
				return tc.Editor
			},
			delete: func(d *client.Drawable) {
				if d != &dr {
					t.Fatalf("case %d unlinked another drawable", index)
				}
				events = append(events, [2]uint32{2, 0})
				removals++
			},
			frame: func() uint32 {
				frame := tc.Frame + tc.FrameStep*tick
				events = append(events, [2]uint32{3, frame})
				frameReads++
				if tick == 0 && tc.CountsAtFirstFrame != nil {
					*counts = *tc.CountsAtFirstFrame
				}
				tick++
				return frame
			},
			fps: func() uint32 {
				events = append(events, [2]uint32{4, tc.FPS})
				tickRateReads++
				return tc.FPS
			},
			byStaticCode: func(code int) *client.Drawable {
				events = append(events, [2]uint32{5, uint32(code)})
				targetLookups++
				if tc.HasTarget {
					return &target
				}
				return nil
			},
		})
		light := [9]uint32{
			dr.LightFlags, math.Float32bits(dr.LightIntensity), dr.LightRadius, dr.LightIntensityFixed16,
			uint32(dr.LightColor.R), uint32(dr.LightColor.G), uint32(dr.LightColor.B),
			uint32(dr.LightDir) | uint32(dr.LightPenumbra)<<16, dr.LightDirectionMode,
		}
		if !slices.Equal(events, tc.Events) || light != tc.Light || *counts != tc.FinalCounts ||
			result != tc.Result || hex.EncodeToString(data[:]) != tc.FinalData {
			differences++
			if differences <= 8 {
				t.Logf("case %d at %v, view %v/%v: events %v/%v, light %x/%x, counts %x/%x",
					index, tc.Position, tc.World, tc.Size, events, tc.Events, light, tc.Light, *counts, tc.FinalCounts)
			}
		}
	}
	t.Logf("original ColorLight cases=%d editor checks=%d unlinks=%d frame reads=%d tick-rate reads=%d target lookups=%d differences=%d",
		len(cases), flagChecks, removals, frameReads, tickRateReads, targetLookups, differences)
	if differences != 0 {
		t.Fail()
	}
}
