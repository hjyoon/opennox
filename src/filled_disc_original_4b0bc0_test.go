//go:build !server

package opennox

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
)

func TestFilledDiscOriginal4B0BC0(t *testing.T) {
	// GAME.EXE ran the disc and both of its 16-bit horizontal span
	// routines, including calls from the point and particle dispatchers and
	// the ally marker's color selection.
	var fixture struct {
		GameExeSHA256 string
		Width, Height int
		Cases         []struct {
			Name, Kind, FrameSHA256 string
			X, Y, Size, Stride      int
			ColorWord, ColorAfter   uint32
			AlphaEnabled            bool
			Alpha                   byte
			Clip                    []int
			CenterRow               []uint16
		}
	}
	raw, err := os.ReadFile("testdata/filled_disc_original_4b0bc0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const originalSHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != originalSHA256 || len(fixture.Cases) == 0 {
		t.Fatal("missing filled disc vectors for GAME.EXE")
	}

	pfx, _, _, _ := newParticleRegistrationHeadless4B01B0(t)
	r := pfx.r
	data := r.Data()
	client := Client{r: r}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			bounds := image.Rect(0, 0, fixture.Width, fixture.Height)
			frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*fixture.Height), Stride: tc.Stride, Rect: bounds}
			for i := range frame.Pix {
				frame.Pix[i] = uint16((i*41 + 0x81f) & 0x7fff)
			}
			r.SetPixBuffer(frame)
			data.SetClip(tc.Clip != nil)
			if c := tc.Clip; c != nil {
				data.SetPrimitiveClipBounds(image.Rect(c[0], c[1], c[2], c[3]))
				data.SetImageClipBounds(image.Rect(c[0], c[1], c[2]+1, c[3]+1))
			}
			data.SetAlphaEnabled(tc.AlphaEnabled)
			data.SetAlpha(tc.Alpha)
			data.SetColor2Packed(tc.ColorWord)
			center := image.Pt(tc.X, tc.Y)

			switch tc.Kind {
			case "disc":
				r.DrawPointRadPacked(center, tc.Size, tc.ColorWord)
			case "typed":
				r.DrawPointRad(center, tc.Size, noxcolor.RGBA5551(tc.ColorWord))
			case "point":
				r.DrawPointPacked(center, tc.Size, tc.ColorWord)
			case "marker":
				data.SetColor2Packed(0x001f001f)
				client.drawMonsterAllyMarker_4BC45D(center, noxcolor.RGBA5551(tc.ColorWord))
			case "marker_fallback":
				client.drawMonsterAllyMarker_4BC45D(center, nil)
			case "particle":
				data.SetColor2Packed(0x001f001f)
				world := center.Add(viewportWorldOffset_6E0080)
				drawDefaultParticle_4AFEB0(&particleFx{
					pfx: pfx, x16: world.X << 16, y16: (world.Y + 1) << 16, z16: 1 << 16,
					pointSize: tc.Size, colorWord: tc.ColorWord,
				})
			default:
				t.Fatalf("unknown filled disc entry %q", tc.Kind)
			}

			raster := make([]byte, len(frame.Pix)*2)
			for i, pixel := range frame.Pix {
				binary.LittleEndian.PutUint16(raster[2*i:], pixel)
			}
			sum := sha256.Sum256(raster)
			centerRow := frame.Row(tc.Y)[tc.X-2 : tc.X+3]
			if hex.EncodeToString(sum[:]) != tc.FrameSHA256 || !slices.Equal(centerRow, tc.CenterRow) {
				t.Errorf("disc raster %x center row=%04x, original=%s row=%04x", sum, centerRow, tc.FrameSHA256, tc.CenterRow)
			}
			if data.Color2Packed() != tc.ColorAfter || data.IsAlphaEnabled() != tc.AlphaEnabled || data.Alpha() != tc.Alpha {
				t.Errorf("disc render state changed: color=%08x, alpha=%d enabled=%t", data.Color2Packed(), data.Alpha(), data.IsAlphaEnabled())
			}
		})
	}
}
