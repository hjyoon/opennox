package client

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSightRayNormalizesSignedAnglesLikeGAMEEXE(t *testing.T) {
	var previous, indices noxrender.FixedSineTable
	for i := range indices {
		previous[i] = noxrender.FixedSine_85E3E0(i)
		indices[i] = int32(i)
	}
	t.Cleanup(func() { noxrender.SetFixedSineTable_85E3E0(previous) })
	noxrender.SetFixedSineTable_85E3E0(indices)
	// Indices read by GAME.EXE 00414C3B, including both signed DWORD limits.
	for _, tc := range []struct {
		angle int32
		index int
	}{
		{math.MinInt32, 859}, {math.MinInt32 + 1, 859},
		{-25737, 4095}, {-25736, 0}, {-6434, 3072}, {-1, 4095},
		{0, 0}, {6434, 1024}, {25736, 0}, {25737, 0}, {math.MaxInt32, 3236},
	} {
		if got := sightRayOffsetY_414BD0(tc.angle); got != tc.index {
			t.Errorf("angle %d: selected sample %d, want %d", tc.angle, got, tc.index)
		}
	}
}

func TestSightProjectionKeepsOriginalDWORDTangentProduct(t *testing.T) {
	var previous, sine noxrender.FixedSineTable
	for i := range previous {
		previous[i] = noxrender.FixedSine_85E3E0(i)
	}
	t.Cleanup(func() { noxrender.SetFixedSineTable_85E3E0(previous) })
	sine[1024], sine[3072] = 4095, -4095
	noxrender.SetFixedSineTable_85E3E0(sine)

	viewport := &noxrender.Viewport{Size: image.Pt(643, 483), World: image.Rect(2422, 1940, 3065, 2423)}
	var sight clientSight
	sight.sightViewCenter_6FD938 = image.Pt(2743, 2181)
	// GAME.EXE 004965A4–00496937. Each span tests a limiting tangent
	// at its start and the center of the same viewport edge at its end.
	for _, tc := range []struct {
		name               string
		kind               sightObjKind
		start, end         sightAngle
		wantStart, wantEnd types.Pointf
	}{
		{"top", sightKindViewportTop, 37500, 56250, types.Pointf{X: -521545, Y: 1940}, types.Pointf{X: 2743, Y: 1940}},
		{"bottom", sightKindViewportBottom, 0, 18750, types.Pointf{X: 527031, Y: 2422}, types.Pointf{X: 2743, Y: 2422}},
		{"left", sightKindViewportLeft, 18750, 37500, types.Pointf{X: 2422, Y: 526469}, types.Pointf{X: 2422, Y: 2181}},
		{"right", sightKindViewportRight, 56250, 0, types.Pointf{X: 3064, Y: -522107}, types.Pointf{X: 3064, Y: 2181}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			span := &SightObject{Kind: tc.kind, StartAngle: tc.start, EndAngle: tc.end}
			start, end := sight.projectSightSpan_49642C(viewport, span)
			if start != tc.wantStart || end != tc.wantEnd {
				t.Fatalf("projection = %v to %v, want %v to %v", start, end, tc.wantStart, tc.wantEnd)
			}
		})
	}
}

func TestSightWallIntersectionKeepsOriginalRounding(t *testing.T) {
	// GAME.EXE 004CA960 with the startup x87 control word. Keep the bit
	// patterns for inputs and outputs near rounding boundaries.
	for _, tc := range []struct {
		name string
		grid ntype.Point32
		mask byte
		ray  [4]uint32
		want [2]uint32
	}{
		{"positive slope near half pixel", ntype.Point32{X: 182, Y: 35}, 6, [4]uint32{0x458e3800, 0x42c00000, 0x452da000, 0x456cb000}, [2]uint32{0x45835000, 0x444d4000}},
		{"negative slope near half pixel", ntype.Point32{X: 224, Y: 110}, 1, [4]uint32{0x45976800, 0x4856c340, 0x45973800, 0x485ac300}, [2]uint32{0x45a15800, 0x451ed000}},
		{"horizontal fractional ray", ntype.Point32{X: 1, Y: -1}, 2, [4]uint32{0x4205ffff, 0xc1580001, 0x42a33fff, 0xc1580001}, [2]uint32{0x4201ffff, 0xc1580001}},
		{"vertical ray with wide coordinates", ntype.Point32{X: 2000000, Y: 2500000}, 1, [4]uint32{0x4c2f79e2, 0x4c5b585c, 0x4c2f79e2, 0x4c5b57fa}, [2]uint32{0x4c2f79e2, 0x4c5b585a}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ray := types.Rectf{
				Min: types.Pointf{X: math.Float32frombits(tc.ray[0]), Y: math.Float32frombits(tc.ray[1])},
				Max: types.Pointf{X: math.Float32frombits(tc.ray[2]), Y: math.Float32frombits(tc.ray[3])},
			}
			point := intersectSightRayWithWall_4CA960(tc.grid, tc.mask, ray)
			if got := [2]uint32{math.Float32bits(point.X), math.Float32bits(point.Y)}; got != tc.want {
				t.Errorf("intersection bits = %08x, want %08x", got, tc.want)
			}
		})
	}
}

func TestSightSlopeTableMatchesGAMEEXE4CA860(t *testing.T) {
	c := new(clientSight)
	c.initSightAnglesBySlope_4CA860()
	var table [2 * sightSlopeTableSize]byte
	for index, angle := range c.sightAngleBySlope_7173EC {
		binary.LittleEndian.PutUint16(table[2*index:], uint16(angle))
	}
	// The 100,000 PE32 words written to 007173EC by GAME.EXE 004CA860.
	const nativeSHA256 = "6b3f9df66464213c484d79d9105080c8cd6f4e48b5fabe330151286da4145e10"
	if got := fmt.Sprintf("%x", sha256.Sum256(table[:])); got != nativeSHA256 {
		t.Fatalf("slope table SHA-256 = %s, want %s", got, nativeSHA256)
	}
}

func TestSightMergePreservesDWORDProductsAndSourceIDs_4989A0(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind sightObjKind
		size int
	}{
		{"same edge kind", sightKindViewportRight, 2},
		{"different edge kind", sightKindDoor, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sight clientSight
			sight.appendSightVertex_496F64(image.Point{}, 11, sightKindWall)
			sight.appendSightVertex_496F64(image.Pt(65536, 0), 22, sightKindViewportRight)
			end := image.Pt(65536, 65536)
			sight.appendSightVertex_496F64(end, 33, tc.kind)

			got := sight.SightMaskPolygon_496150()
			if len(got) != tc.size {
				t.Fatalf("retained %d points, want %d", len(got), tc.size)
			}
			last := tc.size - 1
			if got[last] != end || sight.sightPointKinds_6FC538[last] != tc.kind || sight.sightPointSourceIDs_6FC938[last] != 33 {
				t.Fatalf("last point %v, kind %d, source %d", got[last], sight.sightPointKinds_6FC538[last], sight.sightPointSourceIDs_6FC938[last])
			}
		})
	}
}

func TestSightClipPreservesSignedDWORDProducts(t *testing.T) {
	// GAME.EXE 0057BA30 sees these endpoints after projecting a box edge.
	// The product on the right boundary wraps before the signed division.
	start, end := image.Pt(393582, -206009), image.Pt(1521, 338)
	accepted := clipLineToRect_57BA30(&start, &end, image.Rect(0, 0, 1919, 1079))
	if accepted != 1 || start != image.Pt(1919, 337) || end != image.Pt(1521, 338) {
		t.Fatalf("clip returned %d, %v to %v, want 1, (1919,337) to (1521,338)", accepted, start, end)
	}
}

func TestSightCrossingsStoreOriginalSlopePrecision(t *testing.T) {
	sight := new(clientSight)
	for _, vertex := range []image.Point{image.Pt(12, 8), image.Pt(54, 8), image.Pt(54, 40), image.Pt(12, 40)} {
		sight.appendSightVertex_496F64(vertex, 0, sightKindWall)
	}
	start, end := image.Pt(-5, -2), image.Pt(16, 10)
	count := sight.FindSightCrossings_498C20(&start, &end, 1)
	if got := sight.SightCrossingAt_499290(0); count != 1 || got != image.Pt(14, 8) {
		t.Fatalf("crossings = %d, first = %v, want 1 at (14,8)", count, got)
	}
}

func TestSightCrossingsRetainPreviousRayCoefficients(t *testing.T) {
	sight := new(clientSight)
	for _, vertex := range []image.Point{
		image.Pt(-20, -15), image.Pt(6, 0), image.Pt(18, -21),
		image.Pt(27, 4), image.Pt(40, 16), image.Pt(7, 19),
		image.Pt(5, 29), image.Pt(-14, 10),
	} {
		sight.appendSightVertex_496F64(vertex, 0, sightKindWall)
	}
	var sequence SightCrossingSequence
	start, end := image.Pt(-92, -129), image.Pt(185, 476)
	sight.FindSightCrossingsInSequence_498C20(&sequence, &start, &end, 1)
	start, end = image.Pt(25, -41), image.Pt(25, 49)
	count := sight.FindSightCrossingsInSequence_498C20(&sequence, &start, &end, 1)
	if count != 2 || sight.SightCrossingAt_499290(0) != image.Pt(25, -1) || sight.SightCrossingAt_499290(1) != image.Pt(25, 17) {
		t.Fatalf("crossings = %v, want [(25,-1) (25,17)]", sight.sightCrossings_6FC438[:count])
	}
}

func TestDrawableSightBoundsSignExtendElevation(t *testing.T) {
	drawable := Drawable{Elevation: 0xffdd, ZSizeMin: 5.875, ZSizeMax: 22.25}
	drawable.Shape.Kind = server.ShapeKindCircle
	drawable.Shape.Circle.Radius = 18.75
	got := drawableSightBounds_498645(&drawable, ntype.Point32{X: -13, Y: 240}, false)
	want := image.Rect(-31, 200, 5, 218)
	if got != want {
		t.Fatalf("bounds = %v, want %v", got, want)
	}
}

func TestSightBoxOccluderRetainsOriginalMidpointPrecision(t *testing.T) {
	c := new(clientSight)
	c.sightViewCenter_6FD938 = image.Pt(3669, 2467)
	drawable := Drawable{WorldPosition: image.Pt(2943, 1696)}
	box := &drawable.Shape.Box
	box.NorthX, box.NorthY = 1.75, -43.57
	box.WestX, box.WestY = -43.57, 1.75
	box.EastX, box.EastY = 43.57, -1.75
	box.SouthX, box.SouthY = -1.75, 43.57
	c.initSightAnglesBySlope_4CA860()
	t.Cleanup(func() {
		for span := c.allocatedSightObjects_748134; span != nil; {
			next := span.NextAllocated
			alloc.Free(span)
			span = next
		}
	})

	c.addBoxOccluder_4977C0(&drawable)
	span := c.pendingSightObjects_748138
	if span == nil {
		t.Fatal("expected a box occluder")
	}
	if span.NextPending != nil || span.Kind != sightKindBoxSouthEast ||
		span.StartAngle != 46875 || span.EndAngle != 47608 || span.DistanceSquared != 1059787 {
		t.Fatalf("box span kind=%d, angles=[%d,%d], distance=%d",
			span.Kind, span.StartAngle, span.EndAngle, span.DistanceSquared)
	}
}

func TestSightUnregisteredWallMasks_497C40(t *testing.T) {
	c := &clientSight{sightViewCenter_6FD938: image.Pt(1000, 1000)}
	c.initSightAnglesBySlope_4CA860()
	t.Cleanup(func() {
		for span := c.allocatedSightObjects_748134; span != nil; {
			next := span.NextAllocated
			alloc.Free(span)
			span = next
		}
	})
	// Grid (2,2) has center Y 57. Only that coordinate is initialized in
	// the fallback. Run after a real wall so the recycled span has data.
	from := c.sightAngleFromOffset_4CA8B0(57-1000, -1000).Normalize()
	to := c.sightAngleFromOffset_4CA8B0(-1000, -1000).Normalize()
	for mask := range 256 {
		switch mask {
		case 1, 2, 4, 6, 8, 9:
			continue
		}
		for _, m := range []byte{1, byte(mask)} {
			c.addWallOccluder_497C40(2, 2, m)
			span := c.popPendingSightObject_4CAEB0()
			if span == nil || c.pendingSightObjects_748138 != nil || span.WallSegmentMask != m {
				t.Fatalf("unexpected segments for mask %d", m)
			}
			if m != 1 && (span.DistanceSquared != 0 || span.StartAngle != min(from, to) || span.EndAngle != max(from, to)) {
				t.Fatalf("mask %d: distance %d angles %d/%d", m, span.DistanceSquared, span.StartAngle, span.EndAngle)
			}
			c.recycleSightObject_4CAE40(span)
		}
	}
}

func TestSightVisibleSpanArrayGrowsPreservingOrder(t *testing.T) {
	c := new(clientSight)
	c.Init(640, 480)
	t.Cleanup(c.Free)
	const nativeSlots = 1080
	if slots := len(c.visibleSightSpans_6FD944); slots != nativeSlots {
		t.Fatalf("initial visible span slots = %d, want %d", slots, nativeSlots)
	}
	spans := make([]SightObject, nativeSlots)
	for index := range spans {
		angle := sightAngle(2 * index)
		spans[index] = SightObject{StartAngle: angle, EndAngle: angle, SpanVisible: 1}
		c.resolveSightSpan_498130(&spans[index])
	}
	additional := SightObject{StartAngle: 999, EndAngle: 999, SpanVisible: 1}
	c.resolveSightSpan_498130(&additional)
	visible := c.getSightObjs()
	const insertedAt = 500
	if len(visible) != nativeSlots+1 || visible[insertedAt] != &additional {
		t.Fatal("additional span was not inserted into the full array")
	}
	for index := range spans {
		visibleIndex := index
		if index >= insertedAt {
			visibleIndex++
		}
		if visible[visibleIndex] != &spans[index] {
			t.Fatalf("span %d moved out of order", index)
		}
	}
}
