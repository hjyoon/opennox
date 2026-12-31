package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"golang.org/x/image/bmp"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func captureTestFrame(t *testing.T, console bool) image.Image {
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
		go func() {
			if console {
				img, err = c.captureFrame(t.Context(), captureConsoleBitmap_46D9D0)
			} else {
				img, err = c.Screenshot(t.Context())
			}
		}()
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
	img := captureTestFrame(t, true)
	base := filepath.Join(t.TempDir(), "nox")
	var seq atomic.Uint32
	if err := os.WriteFile(base+"1.bmp", []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := writeScreenshot(base, img, &seq); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(base + "1.bmp"); err != nil || string(b) != "existing" {
		t.Fatalf("existing screenshot changed: %v", err)
	}
	b, err := os.ReadFile(base + "2.bmp")
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 54+256*256*3 || string(b[:2]) != "BM" || binary.LittleEndian.Uint16(b[28:]) != 24 {
		t.Fatal("expected a 24-bit BMP")
	}
	decoded, err := bmp.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds() != image.Rect(0, 0, 256, 256) {
		t.Fatalf("BMP bounds %v", decoded.Bounds())
	}
	for i := range 65536 {
		x, y := i%256, i/256
		px := color.NRGBAModel.Convert(decoded.At(x, y)).(color.NRGBA)
		// game_exe_screenshot.py verifies this conversion for every input word.
		original := color.NRGBA{R: byte(i>>10&31) * 8, G: byte(i>>5&31) * 8, B: byte(i&31) * 8, A: 255}
		if original != px {
			t.Fatalf("pixel %04x: BMP %v, GAME.EXE %v", i, px, original)
		}
	}
	if err := writeScreenshot(filepath.Join(base, "invalid"), img, &seq); err == nil || seq.Load() != 3 {
		t.Fatalf("missing directory: err=%v sequence=%d", err, seq.Load())
	}
}

func TestScreenshotAPIKeepsAlpha(t *testing.T) {
	img := captureTestFrame(t, false)
	if _, _, _, a := img.At(255, 255).RGBA(); a != 0 {
		t.Fatal("console BMP capture changed the public screenshot alpha")
	}
	if got := img.At(255, 127); got != (color.NRGBA{255, 255, 255, 255}) {
		t.Fatalf("normal screenshot white = %v", got)
	}
}

func TestScreenshotConsoleUsesVisibleRows(t *testing.T) {
	r := &NoxRender{NoxRender: new(noxrender.NoxRender)}
	pix := noximage.NewImage16(image.Rect(0, 0, 5, 4))
	pix.Row(1)[2] = 0xfc00
	pix.Row(2)[2] = 0x001f
	r.SetPixBuffer(pix.SubImage(image.Rect(2, 1, 3, 3)))
	img := captureConsoleBitmap_46D9D0(r)
	if img.At(2, 1) != (color.RGBA{248, 0, 0, 255}) || img.At(2, 2) != (color.RGBA{0, 0, 248, 255}) {
		t.Fatalf("visible pixels = %v, %v", img.At(2, 1), img.At(2, 2))
	}
}
