package opennox

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func captureTestFrame(t *testing.T) image.Image {
	t.Helper()
	var img image.Image
	synctest.Test(t, func(t *testing.T) {
		c := new(Client)
		c.screenshots.Init(c)
		c.r = &NoxRender{NoxRender: new(noxrender.NoxRender)}
		pix := noximage.NewImage16(image.Rect(0, 0, 256, 256))
		for i := range pix.Pix {
			pix.Pix[i] = uint16(i)
		}
		c.r.SetPixBuffer(pix)
		var err error
		go func() { img, err = c.Screenshot(t.Context()) }()
		synctest.Wait()
		c.maybeScreenshot()
		synctest.Wait()
		if err != nil || img == nil {
			t.Fatalf("frame capture returned %v", err)
		}
		clear(pix.Pix)
	})
	return img
}

func TestScreenshotCaptureAndNumbering(t *testing.T) {
	img := captureTestFrame(t)
	base := filepath.Join(t.TempDir(), "nox")
	var seq atomic.Uint32
	if err := os.WriteFile(base+"1.png", []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := writeScreenshot(base, img, &seq); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(base + "1.png"); err != nil || string(b) != "existing" {
		t.Fatalf("existing screenshot changed: %v", err)
	}
	b, err := os.ReadFile(base + "2.png")
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds() != image.Rect(0, 0, 256, 256) {
		t.Fatalf("PNG bounds %v", decoded.Bounds())
	}
	var different, transparent int
	for i := range 65536 {
		x, y := i%256, i/256
		px := color.NRGBAModel.Convert(decoded.At(x, y)).(color.NRGBA)
		if px != img.At(x, y) {
			t.Fatalf("pixel %04x changed in PNG: %v / %v", i, px, img.At(x, y))
		}
		if px.A != 255 {
			transparent++
		}
		// game_exe_screenshot.py verifies this conversion for every input word.
		original := color.NRGBA{R: byte(i>>7) & 248, G: byte(i>>2) & 248, B: byte(i<<3) & 248, A: 255}
		if original != px {
			different++
		}
	}
	if different != 35745 || transparent != 32768 {
		t.Fatalf("differences from original BMP: %d, non-opaque: %d", different, transparent)
	}
	if err := writeScreenshot(filepath.Join(base, "invalid"), img, &seq); err == nil || seq.Load() != 3 {
		t.Fatalf("missing directory: err=%v sequence=%d", err, seq.Load())
	}
}
