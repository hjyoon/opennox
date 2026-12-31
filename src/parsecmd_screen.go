package opennox

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"sync/atomic"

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
		img, err := noxClient.Screenshot(context.Background())
		if err != nil {
			log.Error("cannot take screenshot", "err", err)
			return
		}
		if err := writeScreenshot(datapath.Data("nox"), img, &screenshotSeq); err != nil {
			log.Error("cannot save screenshot", "err", err)
		}
	}()
}

func writeScreenshot(base string, img image.Image, seq *atomic.Uint32) error {
	for {
		path := fmt.Sprintf("%s%d.png", base, seq.Add(1))
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if err := png.Encode(f, img); err != nil {
			_ = f.Close()
			return fmt.Errorf("encode PNG: %w", err)
		}
		return f.Close()
	}
}
