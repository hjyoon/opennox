//go:build !server

package opennox

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"math"
	"os"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

// The original fixture executes the two DRAW callbacks, RNG, glow setup,
// center rectangle and light setters. It observes the glow sprite submission
// so exact framebuffer comparison covers the center and surrounding pixels
// when glow is disabled. The glow-enabled cases also check particle state.
func TestOriginalMagicGlobes(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_MAGIC_GLOBES")
	if path == "" {
		path = "testdata/magic_globes_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind                             int
		Origin, World, Screen, ScreenEnd [2]int
		Elevation, SpriteZ               int16
		Palette, FinalPalette            [3]uint32
		White, LastColor                 uint32
		RNG, FinalRNG                    int
		Alpha, FinalAlpha, Glow          bool
		Opacity, FinalOpacity            uint8
		Clip                             [4]int
		Stride, Result                   int
		Light                            [7]uint32
		Particle                         [4]uint32
		Core                             [][3]int
		SHA                              string
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 20 {
		t.Fatalf("invalid original magic globe trace %s: %v", path, err)
	}

	c, dr, view, _ := magicOrbFixture416090(t, false)
	data := c.r.Data()
	palette := memmap.PtrT[[3]uint32](0x5D4594, 0x7151A0-0x5D4594)
	oldPalette := *palette
	oldWhite, oldClient := legacy.Get_nox_color_white_2523948(), noxClient
	noxClient = c
	t.Cleanup(func() {
		*palette = oldPalette
		legacy.Set_nox_color_white_2523948(oldWhite)
		noxClient = oldClient
	})

	var differences, rngDifferences, pixelDifferences, paletteDifferences, inkDifferences, pixelWords int
	for index, tc := range cases {
		c.r.Part.RenderGlow = tc.Glow
		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*80), Stride: tc.Stride, Rect: image.Rect(0, 0, 96, 80)}
		c.r.SetPixBuffer(frame)
		for _, direct := range []bool{false, true} {
			*dr = client.Drawable{
				WorldPosition: image.Pt(tc.Origin[0], tc.Origin[1]), Elevation: uint16(tc.Elevation), SpriteZOffset: uint16(tc.SpriteZ),
				LightFlags: 0x80, LightIntensity: -3.25, LightIntensityFixed16: 0x4567, LightRadius: 0x53,
				LightColor: noxrender.RGB{R: 11, G: 22, B: 33}, DrawFuncPtr: magicOrbCallback416090(tc.Kind == 1),
			}
			*view = noxrender.Viewport{
				Screen: image.Rect(tc.Screen[0], tc.Screen[1], tc.ScreenEnd[0], tc.ScreenEnd[1]),
				World:  image.Rectangle{Min: image.Pt(tc.World[0], tc.World[1])},
			}
			*palette = tc.Palette
			legacy.Set_nox_color_white_2523948(tc.White)
			c.srv.Rand.Other.Reset(tc.RNG)
			*data = noxrender.RenderData{}
			data.SetClip(true)
			data.SetImageClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2], tc.Clip[3]))
			data.SetPrimitiveClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2]-1, tc.Clip[3]-1))
			data.SetRenderBounds(frame.Rect)
			data.SetColor2Packed(0x77651234)
			data.SetAlpha(tc.Opacity)
			data.SetAlphaEnabled(tc.Alpha)
			data.SetParticleColor_433F10(noxrender.RGB{R: 11, G: 33, B: 55})
			data.SetParticleRadius_434080(4)
			for j := range frame.Pix {
				frame.Pix[j] = 0x1400 | uint16((j/tc.Stride*3+j%tc.Stride*5)&255)
			}

			var result int
			handled := true
			if direct {
				result = dr.CallDraw(view)
			} else {
				result, handled = c.callMagicDrawableDraw4B98A0(dr, view)
			}

			rasterOK := true
			if !tc.Glow {
				pixels := make([]byte, 0, len(frame.Pix)*2)
				for _, value := range frame.Pix {
					pixels = binary.LittleEndian.AppendUint16(pixels, value)
				}
				hash := sha256.Sum256(pixels)
				rasterOK = hex.EncodeToString(hash[:]) == tc.SHA
			} else if !tc.Alpha {
				for _, core := range tc.Core {
					if frame.Pix[frame.PixOffset(core[0], core[1])] != uint16(core[2]) {
						rasterOK = false
					}
				}
			}
			light := [7]uint32{
				dr.LightFlags, math.Float32bits(dr.LightIntensity), dr.LightRadius, dr.LightIntensityFixed16,
				uint32(dr.LightColor.R), uint32(dr.LightColor.G), uint32(dr.LightColor.B),
			}
			rgb := data.ParticleColor()
			particle := [4]uint32{uint32(rgb.R), uint32(rgb.G), uint32(rgb.B), data.ParticleRadius()}
			paletteOK, rngOK := *palette == tc.FinalPalette, c.srv.Rand.Other.Index() == tc.FinalRNG
			inkOK := data.Color2Packed() == tc.LastColor
			if !paletteOK {
				paletteDifferences++
			}
			if !rngOK {
				rngDifferences++
			}
			if !rasterOK {
				pixelDifferences++
			}
			if !inkOK {
				inkDifferences++
			}
			if !paletteOK || !rasterOK || !inkOK || !rngOK || light != tc.Light || particle != tc.Particle ||
				data.IsAlphaEnabled() != tc.FinalAlpha || data.Alpha() != tc.FinalOpacity || !handled || result != tc.Result {
				differences++
				if differences <= 6 {
					t.Logf("case %d kind=%d direct=%t palette=%t pixels=%t ink=%08x/%08x RNG=%d/%d light=%v/%v particle=%v/%v",
						index, tc.Kind, direct, paletteOK, rasterOK, data.Color2Packed(), tc.LastColor,
						c.srv.Rand.Other.Index(), tc.FinalRNG, light, tc.Light, particle, tc.Particle)
				}
			}
		}
		if !tc.Glow {
			pixelWords += len(frame.Pix)
		}
	}
	t.Logf("magic globes cases=%d, RGB555 words=%d per entry with glow off, differences=%d (%d raster, %d cached palette, %d center ink, %d RNG)",
		len(cases), pixelWords, differences, pixelDifferences, paletteDifferences, inkDifferences, rngDifferences)
	if differences != 0 {
		t.Fail()
	}
}
