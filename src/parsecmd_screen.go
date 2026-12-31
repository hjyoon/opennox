package opennox

import (
	"context"
	"fmt"
	"image"
	"os"
	"sync/atomic"

	"golang.org/x/image/bmp"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
)

func init() {
	noxConsole.Register(&console.Command{
		Token:  "image",
		HelpID: "imagehelp",
		Flags:  console.ClientServer,
		Func:   consoleCaptureImage_442120,
	})
}

func consoleCaptureImage_442120(ctx context.Context, c *console.Console, tokens []string) bool {
	makeScreenshot()
	return true
}

var screenshotSeq atomic.Uint32

func makeScreenshot() {
	// Screenshot will wait for the next clean frame, so must run in a goroutine
	go func() {
		log := noxClient.Log
		img, err := noxClient.captureFrame(context.Background(), captureConsoleBitmap_46D9D0)
		if err != nil {
			log.Error("cannot take screenshot", "err", err)
			return
		}
		if err := writeScreenshot(datapath.Data("nox"), img, &screenshotSeq); err != nil {
			log.Error("cannot save screenshot", "err", err)
		}
	}()
}

// GAME.EXE 0046D9D0 ignores bit 15 and shifts the RGB555 channels into
// the high five bits of each byte. The normal screenshot API uses alpha.
func captureConsoleBitmap_46D9D0(r *NoxRender) image.Image {
	src := r.PixBuffer()
	dst := image.NewRGBA(src.Rect)
	for y := range src.Rect.Dy() {
		row := src.Row(src.Rect.Min.Y + y)
		out := dst.Pix[y*dst.Stride:][:dst.Stride]
		for x, v := range row {
			out[4*x+0] = byte(v>>7) & 0xf8
			out[4*x+1] = byte(v>>2) & 0xf8
			out[4*x+2] = byte(v<<3) & 0xf8
			out[4*x+3] = 0xff
		}
	}
	return dst
}

func writeScreenshot(base string, img image.Image, seq *atomic.Uint32) error {
	for {
		path := fmt.Sprintf("%s%d.bmp", base, seq.Add(1))
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if err := bmp.Encode(f, img); err != nil {
			_ = f.Close()
			return fmt.Errorf("encode BMP: %w", err)
		}
		return f.Close()
	}
}
