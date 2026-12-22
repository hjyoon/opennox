//go:build !server

package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

func writeParticleSourcePCX(t *testing.T) string {
	t.Helper()
	previousData := datapath.Data()
	datapath.SetData(t.TempDir())
	t.Cleanup(func() { datapath.SetData(previousData) })
	if err := os.Mkdir(datapath.Data("auxdir"), 0700); err != nil {
		t.Fatal(err)
	}
	// The first pixel is the PCX transparency key. The six opaque pixels
	// produce the same (6,1) dimensions and (1,0) offset as the capture.
	const palette = 128 + 8
	pcx := make([]byte, palette+1+768)
	copy(pcx, []byte{10, 5, 1, 8})
	binary.LittleEndian.PutUint16(pcx[8:], 6)
	pcx[65] = 1
	binary.LittleEndian.PutUint16(pcx[66:], 8)
	copy(pcx[129:], []byte{1, 1, 1, 1, 1, 1})
	pcx[palette], pcx[palette+4] = 0x0c, 248
	const spriteName = "particle-color-source.pcx"
	if err := os.WriteFile(datapath.Data("auxdir", spriteName), pcx, 0600); err != nil {
		t.Fatal(err)
	}
	return spriteName
}

func TestParticleSecondaryColorOriginal4AF990(t *testing.T) {
	// GAME.EXE ran the constructors, RNG, slot allocator, and default draw
	// dispatcher. The capture supplied sprite pixels and observed plot calls.
	var cases []struct {
		Name, Kind           string
		Count, Size          int
		Image                bool
		After                uint32
		InitialParticleColor uint32
		Particles            [][4]int
		Pixels               [][3]int
	}
	raw, err := os.ReadFile("testdata/particle_secondary_color_original_4af990.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("missing GAME.EXE particle color cases")
	}
	spriteName := writeParticleSourcePCX(t)

	oldWhite, oldYellow := legacy.Get_nox_color_white_2523948(), legacy.Get_nox_color_yellow_2589772()
	legacy.Set_nox_color_white_2523948(0x7fff7fff)
	legacy.Set_nox_color_yellow_2589772(0x7fe07fe0)
	t.Cleanup(func() {
		legacy.Set_nox_color_white_2523948(oldWhite)
		legacy.Set_nox_color_yellow_2589772(oldYellow)
	})

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			pfx, pix, window, seat := newParticleRegistrationHeadless4B01B0(t)
			t.Cleanup(pfx.r.Bag.Free)
			oldClient := noxClient
			noxClient = &Client{Client: &client.Client{}, r: pfx.r}
			t.Cleanup(func() { noxClient = oldClient })

			data := pfx.r.Data()
			const priorColor = 0x001f001f
			data.SetColor2Packed(priorColor)
			drawable := &client.Drawable{WorldPosition: image.Pt(80, 71)}
			fx := &spriteParticleEffect{drawable: drawable, imageOrigin: drawable.Pos(), count: tc.Count, limit: 30}
			if tc.Image && (tc.Kind == "alternate" || tc.Kind == "sample") {
				sprite := pfx.r.Bag.LoadExternalImage(3, spriteName)
				if offset, size, ok := sprite.Meta(); !ok || offset != image.Pt(1, 0) || size != image.Pt(6, 1) {
					t.Fatalf("source sprite offset=%v size=%v ok=%t", offset, size, ok)
				}
				fx.sourceImage = sprite
				drawable.LastDrawnImage = unsafe.Pointer(sprite.C())
			}

			switch tc.Kind {
			case "once":
				pfx.spawnRisingWhiteParticles_4AEF80(fx)
			case "alternate":
				pfx.spawnWhiteAndYellowParticles_4AF0F0(fx)
			case "sample":
				pfx.spawnSampledWhiteParticles_4AF3D0(fx)
			case "trail":
				emitter := &particleEmitter{controller: &particleFx{followDrawable: drawable}}
				if !pfx.emitYellowTrailParticle_4AF4C0(emitter) {
					t.Fatal("trail emitter did not create a particle")
				}
			case "draw":
				data.SetColor2Packed(tc.InitialParticleColor)
				p := pfx.newParticleEffect_4AF990(drawable.Pos(), 1, 12, nil)
				if p.colorWord != tc.InitialParticleColor || p.colorOverride != nil {
					t.Fatalf("captured particle color = %#08x, want %#08x", p.colorWord, tc.InitialParticleColor)
				}
				data.SetColor2Packed(priorColor)
				p.pointSize = tc.Size
				p.drawFunc(p)
			default:
				t.Fatalf("unknown GAME.EXE capture kind %q", tc.Kind)
			}

			if got := data.Color2Packed(); got != tc.After {
				t.Errorf("secondary color = %#08x, want %#08x", got, tc.After)
			}
			if tc.Kind == "draw" {
				if tc.Size <= 3 {
					want := make([]uint16, len(pix.Pix))
					for _, pixel := range tc.Pixels {
						want[pix.PixOffset(pixel[0], pixel[1])] = uint16(pixel[2])
					}
					presentParticleRegistration4B01B0(t, pix, window, seat, want, 0)
				}
				return
			}

			keys := pfx.particleKeysAfter4AFD40(nil, nil)
			got := make([][4]int, 0, len(keys))
			for _, handle := range keys {
				p := pfx.particleForHandle(handle)
				if p.colorOverride != nil {
					t.Fatalf("emitted particle stored %T instead of the renderer's packed color", p.colorOverride)
				}
				got = append(got, [4]int{int(p.colorWord), p.pos.X, p.pos.Y, p.z})
			}
			if !slices.Equal(got, tc.Particles) {
				t.Errorf("particle colors and positions = %v, want %v", got, tc.Particles)
			}
		})
	}
}
