package noxrender

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"testing"
)

func TestLineClip49F990RejectedEndpoints(t *testing.T) {
	r := &NoxRender{p: new(RenderData)}
	r.p.SetPrimitiveClipBounds(image.Rect(0, 0, 9, 9))
	// The first intersection makes the segment vertical before X clipping.
	// There is no write when the remaining divisor is zero.
	start, end := image.Pt(0, -1), image.Pt(-1, 0)
	a, b := start, end
	if r.clipLineToPrimitiveBounds_49F990(&a, &b) || a != start || b != end {
		t.Fatalf("early rejection left %v -> %v", a, b)
	}
	// Both intersections succeeded, but their common point is outside.
	a, b = image.Pt(-20, -1), image.Pt(1, 20)
	if r.clipLineToPrimitiveBounds_49F990(&a, &b) || a != image.Pt(0, 19) || b != a {
		t.Fatalf("final rejection left %v -> %v", a, b)
	}
}

func TestLineClip49F990QuotientOverflow(t *testing.T) {
	r := &NoxRender{p: new(RenderData)}
	r.p.SetPrimitiveClipBounds(image.Rect(0, 0, 9, 9))
	// The original IDIV at 0049FAAB faults on this input.
	start, end := image.Pt(-1<<30, 10), image.Pt(1<<30, 9)
	a, b := start, end
	if r.clipLineToPrimitiveBounds_49F990(&a, &b) || a != start || b != end {
		t.Fatalf("overflowing clip changed the line to %v -> %v", a, b)
	}
}

// toolchain/oracle/game_exe_line_clip.py hashes the four input coordinates
// followed by the four words left in memory by GAME.EXE, grouped by result.
func TestLineClip49F990(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		bounds                      image.Rectangle
		coordinates                 []int
		visible, changedOnRejection int
		acceptedHash, rejectedHash  string
	}{
		{
			"edges", image.Rect(0, 0, 9, 9), []int{-20, -1, 0, 1, 4, 5, 8, 9, 10, 20},
			7733, 475,
			"36493281ab7cb34e42b6290c2876a67b1a3db59eeaf0d5626564d9add0f4f9a0",
			"830dff6a925100e2c8c4dace4c4e36f227a128c97db96d4dae332aca607788e4",
		},
		{
			"translated", image.Rect(-6, -8, 17, 13), []int{-19, -7, -6, 0, 12, 13, 14, 16, 17, 23},
			7468, 218,
			"1d783de54b6b0cfc06acd2c4ecb443b4f75fa1b66bf36f25ba0b41e05c8b38fa",
			"bf1a92ffd5e6514489053b5e229ba43ca03dd8cdbfaf516325fb7e9d44e95c86",
		},
		{
			"wide products", image.Rect(0, 0, 639, 479), []int{-65535, -1, 0, 478, 479, 639, 640, 65535},
			2418, 260,
			"616cbdeb9751f35eaa211f1feb0b94fa27bd640cd52cf2194026694673a93e52",
			"0f2f9d8261f63b272b4a7095276683dcedbf8e682b454a70edc656f97e569152",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &NoxRender{p: new(RenderData)}
			r.p.SetPrimitiveClipBounds(tc.bounds)
			var points []image.Point
			for _, x := range tc.coordinates {
				for _, y := range tc.coordinates {
					points = append(points, image.Pt(x, y))
				}
			}
			accepted, rejected := sha256.New(), sha256.New()
			visible, changed := 0, 0
			for _, start := range points {
				for _, end := range points {
					a, b := start, end
					h := rejected
					if r.clipLineToPrimitiveBounds_49F990(&a, &b) {
						visible++
						h = accepted
					} else if a != start || b != end {
						changed++
					}
					var buf [32]byte
					for i, v := range [...]int{start.X, start.Y, end.X, end.Y, a.X, a.Y, b.X, b.Y} {
						binary.LittleEndian.PutUint32(buf[4*i:], uint32(v))
					}
					h.Write(buf[:])
				}
			}
			if visible != tc.visible || changed != tc.changedOnRejection ||
				fmt.Sprintf("%x", accepted.Sum(nil)) != tc.acceptedHash || fmt.Sprintf("%x", rejected.Sum(nil)) != tc.rejectedHash {
				t.Fatalf("visible %d, changed on rejection %d, digests %x / %x", visible, changed, accepted.Sum(nil), rejected.Sum(nil))
			}
		})
	}
}
