package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	worldRayFrameWidth  = 96
	worldRayFrameHeight = 80
	worldRayInitialInk  = 0x77651234
	worldRayChangedInk  = 0x24567c1f
)

type originalWorldRayCase struct {
	Kind                           string
	Line, Clip, Tangents           [4]int
	Palette                        [3]uint32
	Stride, Steps                  int
	Clipping, Alpha, Thick, Mutate bool
	AlphaByte, Width               byte
	Trace                          [][7]int64
	LastColor                      uint32
	FinalAlpha, Result, Points     int32
	SHA                            string
}

type worldRayTraceRender struct {
	Render2
	r      *noxrender.NoxRender
	points []image.Point
	trace  [][7]int64
	mutate bool
}

func (r *worldRayTraceRender) Data() *noxrender.RenderData { return r.r.Data() }

func (r *worldRayTraceRender) AddPoint(point image.Point) {
	r.r.AddPoint(point)
	r.points = append(r.points, point)
}

func (r *worldRayTraceRender) AddPointRel(delta image.Point) {
	r.r.AddPointRel(delta)
	r.points = append(r.points, r.points[len(r.points)-1].Add(delta))
}

func (r *worldRayTraceRender) recordStroke(kind, value, enabledOrRadius int64) {
	n := len(r.points)
	start, end := r.points[n-2], r.points[n-1]
	r.points = r.points[:n-2]
	r.trace = append(r.trace, [7]int64{
		kind, int64(start.X), int64(start.Y), int64(end.X), int64(end.Y), value, enabledOrRadius,
	})
}

func (r *worldRayTraceRender) DrawLineFromPoints(ink color.Color, points ...image.Point) bool {
	for _, position := range points {
		r.AddPoint(position)
	}
	r.recordStroke(1, int64(r.Data().Color2Packed()), int64(bool2int(r.Data().IsAlphaEnabled())))
	return r.r.DrawLineFromPoints(ink)
}

func (r *worldRayTraceRender) DrawLineFromPointsPacked(word uint32, points ...image.Point) bool {
	for _, position := range points {
		r.AddPoint(position)
	}
	r.recordStroke(1, int64(r.Data().Color2Packed()), int64(bool2int(r.Data().IsAlphaEnabled())))
	return r.r.DrawLineFromPointsPacked(word)
}

func (r *worldRayTraceRender) DrawGlowLine_49ED80(brightness int) bool {
	r.recordStroke(2, int64(brightness), int64(r.Data().ParticleRadius()))
	r.r.LastPoint(false)
	r.r.LastPoint(false)
	if r.mutate {
		legacyWords.lightningLineColor_715C0C = worldRayChangedInk
	}
	return true
}

func (r *worldRayTraceRender) ClearPoints() {
	r.points = r.points[:0]
	r.r.ClearPoints()
	r.trace = append(r.trace, [7]int64{3})
}

// The comparator runs the stock draw entries and the RGB555 line raster.
// Lightning halo allocation and drawing are supplied as a point consumer.
func TestOriginalWorldRayDraw(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_WORLD_RAY_DRAW")
	if path == "" {
		path = "testdata/world_ray_draw.json"
	}
	input, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []originalWorldRayCase
	if err := json.Unmarshal(input, &cases); err != nil || len(cases) == 0 {
		t.Fatalf("unusable original world ray corpus %s: %v", path, err)
	}
	render := noxrender.NewRender(nil, nil)
	t.Cleanup(render.Part.Free)
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render.SetData(data)
	tracer := &worldRayTraceRender{r: render}
	savedClient := GetClient
	GetClient = func() Client { return lightningSegmentTestClient{render: tracer} }
	t.Cleanup(func() { GetClient = savedClient })

	sentry := [...]*uint32{
		memmap.PtrUint32(0x5D4594, sentryRayGroundColorOffset_716FD0),
		memmap.PtrUint32(0x5D4594, sentryRayBeamColorOffset_716FD4),
		memmap.PtrUint32(0x5D4594, sentryRayEdgeColorOffset_7170D8),
	}
	rope := [...]*uint32{
		memmap.PtrUint32(0x5D4594, harpoonRopeColorOffset_714C80),
		memmap.PtrUint32(0x5D4594, harpoonRopeOutlineOffset_714C84),
	}
	bolt := [...]*uint32{
		(*uint32)(&legacyWords.lightningLineColor_715C0C),
		memmap.PtrUint32(0x5D4594, lightningSegmentHaloColorOffset_715BEC),
		memmap.PtrUint32(0x5D4594, lightningDrawCoreLayerOffset_715C30),
		memmap.PtrUint32(0x5D4594, lightningCoreWidthOffset_715BD8),
		(*uint32)(&legacyWords.lightningSubdivisionDepth_715C20), (*uint32)(&legacyWords.lightningSubdivisionLimit_715BF4),
	}
	plasma := [...]*uint32{
		memmap.PtrUint32(0x5D4594, plasmaLineColorOffset_715E08),
		memmap.PtrUint32(0x5D4594, plasmaHaloColorOffset_715E0C),
		memmap.PtrUint32(0x5D4594, plasmaHaloEnabledOffset_715E10),
		memmap.PtrUint32(0x5D4594, plasmaHaloRadiusOffset_715E14),
		memmap.PtrUint32(0x5D4594, plasmaHaloBrightnessOffset_715E18),
	}
	for _, palette := range [][]*uint32{sentry[:], rope[:], bolt[:], plasma[:]} {
		for _, slot := range palette {
			previous := *slot
			t.Cleanup(func() { *slot = previous })
		}
	}
	basis := memmap.PtrT[[4][4]int32](0x581450, plasmaHermiteBasisOffset_583AE0)
	matrix := memmap.PtrT[[4][4]float32](0x587000, plasmaForwardDifferenceMatrixOffset_5B30EC)
	oldBasis, oldMatrix := *basis, *matrix
	oldSquared, oldCubed := legacyWords.plasmaSquaredStepBits_5B3100, legacyWords.plasmaCubicStepBits_5B30FC
	t.Cleanup(func() {
		*basis, *matrix = oldBasis, oldMatrix
		legacyWords.plasmaSquaredStepBits_5B3100, legacyWords.plasmaCubicStepBits_5B30FC = oldSquared, oldCubed
	})
	*basis = [4][4]int32{{2, -2, 1, 1}, {-3, 3, -2, -1}, {0, 0, 1, 0}, {1, 0, 0, 0}}
	*matrix = [4][4]float32{{0, 0, 0, 1}}

	var mismatches, rasterMismatches, strokes, pixelWords int
	for i, tc := range cases {
		for j, slot := range sentry {
			*slot = tc.Palette[j]
		}
		*rope[0], *rope[1] = tc.Palette[0], tc.Palette[1]
		*bolt[0], *bolt[1], *bolt[2], *bolt[3] = tc.Palette[0], tc.Palette[1], uint32(bool2int(tc.Thick)), uint32(tc.Width)
		*bolt[4], *bolt[5] = 0, 1
		*plasma[0], *plasma[1], *plasma[2], *plasma[3], *plasma[4] =
			tc.Palette[0], tc.Palette[1], uint32(bool2int(tc.Steps != 0 && tc.Width != 0)), 5, uint32(tc.Width)
		tracer.ClearPoints()
		tracer.trace = tracer.trace[:0]
		tracer.mutate = tc.Mutate
		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*worldRayFrameHeight), Stride: tc.Stride, Rect: image.Rect(0, 0, worldRayFrameWidth, worldRayFrameHeight)}
		for index := range frame.Pix {
			row, column := index/tc.Stride, index%tc.Stride
			frame.Pix[index] = 0x1400 | uint16((row*3+column*5)&255)
		}
		render.SetPixBuffer(frame)
		data.SetClip(tc.Clipping)
		data.SetImageClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2], tc.Clip[3]))
		data.SetPrimitiveClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2]-1, tc.Clip[3]-1))
		data.SetColor2Packed(worldRayInitialInk)
		data.SetAlpha(tc.AlphaByte)
		data.SetAlphaEnabled(tc.Alpha)
		start, end := image.Pt(tc.Line[0], tc.Line[1]), image.Pt(tc.Line[2], tc.Line[3])
		var result int32
		switch tc.Kind {
		case "sentry":
			result = drawSentryRaySegment4C51D0(start, end)
		case "rope":
			result = drawHarpoonLine_4B63B0(rayPoint{int32(start.X), int32(start.Y)}, rayPoint{int32(end.X), int32(end.Y)})
		case "lightning":
			result = drawLightningStep_4BB070(lightningPackPoint(rayPoint{int32(start.X), int32(start.Y)}), lightningPackPoint(rayPoint{int32(end.X), int32(end.Y)}))
		case "plasma":
			from, to := rayPoint{int32(start.X), int32(start.Y)}, rayPoint{int32(end.X), int32(end.Y)}
			fromTangent := rayPoint{int32(tc.Tangents[0]), int32(tc.Tangents[1])}
			toTangent := rayPoint{int32(tc.Tangents[2]), int32(tc.Tangents[3])}
			drawPlasmaCurve_4BEAD0(&from, &to, &fromTangent, &toTangent, int32(tc.Steps), int32(bool2int(tc.Thick)))
		default:
			t.Fatalf("unknown ray kind %q", tc.Kind)
		}
		pixels := make([]byte, 0, len(frame.Pix)*2)
		for _, pixel := range frame.Pix {
			pixels = binary.LittleEndian.AppendUint16(pixels, pixel)
		}
		hash := sha256.Sum256(pixels)
		rasterMatch := hex.EncodeToString(hash[:]) == tc.SHA
		if !rasterMatch {
			rasterMismatches++
		}
		if !rasterMatch || !slices.Equal(tracer.trace, tc.Trace) || result != tc.Result ||
			data.Color2Packed() != tc.LastColor || int32(bool2int(data.IsAlphaEnabled())) != tc.FinalAlpha || int32(len(tracer.points)) != tc.Points {
			mismatches++
			if mismatches <= 5 {
				t.Logf("case %d %s %v alpha %d raster %t result %d/%d, color %#x/%#x, trace %v want %v",
					i, tc.Kind, tc.Line, tc.AlphaByte, rasterMatch, result, tc.Result, data.Color2Packed(), tc.LastColor, tracer.trace, tc.Trace)
			}
		}
		strokes += len(tracer.trace)
		pixelWords += len(frame.Pix)
	}
	t.Logf("%d original ray calls, %d events and %d pixel words; %d mismatches (%d raster)", len(cases), strokes, pixelWords, mismatches, rasterMismatches)
	if mismatches != 0 {
		t.Fail()
	}
}
