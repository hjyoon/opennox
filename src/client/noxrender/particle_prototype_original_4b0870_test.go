package noxrender

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"testing"
)

func TestParticlePrototypeOriginal4B0870(t *testing.T) {
	// GAME.EXE generated the full RGB565 run stream from the renderer state
	// and selected or reused each prototype before the stream was read.
	var capture struct {
		GameExeSHA256, Lookup, Generator string
		Rows                             []struct {
			Name, StreamSHA256    string
			Radius, Edge, Center  int
			RGB                   [3]int
			Prototype, StreamSize int
			CenterRowSamples      [4]uint16
		}
	}
	raw, err := os.ReadFile("testdata/particle_prototype_original_4b0870.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &capture); err != nil {
		t.Fatal(err)
	}
	if capture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		capture.Lookup != "0x004B0680" || capture.Generator != "0x004B0870" || len(capture.Rows) != 19 {
		t.Fatal("unexpected GAME.EXE particle prototype capture")
	}

	const side = 40
	renderer := NewRender(nil, nil)
	t.Cleanup(renderer.Part.Free)
	renderer.SetData(newRenderData(side, side))
	pix := newBlack16(side, side)
	renderer.SetPixBuffer(pix)
	seen := make(map[int]*Particle)
	for _, row := range capture.Rows {
		t.Run(row.Name, func(t *testing.T) {
			renderer.Data().SetParticleColor_433F10(RGB{row.RGB[0], row.RGB[1], row.RGB[2]})
			renderer.Data().SetParticleRadius_434080(row.Radius)
			particle := renderer.GetOrCreateParticle_4B0680(row.Edge, row.Center)
			wantColor := RGB{int(byte(row.RGB[0])), int(byte(row.RGB[1])), int(byte(row.RGB[2]))}
			if renderer.Data().ParticleColor() != wantColor ||
				int(particle.opt.edgeIntensity) != int(byte(row.Edge)) ||
				int(particle.opt.centerIntensity) != int(byte(row.Center)) {
				t.Errorf("prototype color=%+v edge=%d center=%d, want color=%+v edge=%d center=%d",
					renderer.Data().ParticleColor(), particle.opt.edgeIntensity, particle.opt.centerIntensity, wantColor, byte(row.Edge), byte(row.Center))
			}
			if first := seen[row.Prototype]; first == nil {
				seen[row.Prototype] = particle
			} else if particle != first {
				t.Errorf("did not reuse original prototype %d", row.Prototype)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(particle.data)); got != row.StreamSHA256 || len(particle.data) != row.StreamSize {
				t.Errorf("encoded sprite = %d bytes %s, want %d bytes %s", len(particle.data), got, row.StreamSize, row.StreamSHA256)
			}

			clear(pix.Pix)
			center := image.Pt(side/2, side/2)
			particle.DrawAt(center)
			offsets := [...]int{-row.Radius, -row.Radius / 2, 0, row.Radius / 2}
			for i, dx := range offsets {
				source := row.CenterRowSamples[i]
				want := (source&0xffc0)>>1 | source&0x001f
				if got := pix.Pix[pix.PixOffset(center.X+dx, center.Y)]; got != want {
					t.Errorf("raster pixel at x offset %d = %#04x, want %#04x", dx, got, want)
				}
			}
		})
	}
	if got := len(renderer.Part.byOpts); got != len(seen) {
		t.Errorf("cached prototypes = %d, want %d", got, len(seen))
	}
}
