package opennox

import (
	"context"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"strconv"
)

type screenshotRequest struct {
	capture func(*NoxRender) image.Image
	out     chan<- image.Image
}

type screenshots struct {
	req chan screenshotRequest
}

func (c *screenshots) Init(cli *Client) {
	c.req = make(chan screenshotRequest)
}

func init() {
	http.HandleFunc("/nox/screenshot", screenshotHandler)
}

func (c *Client) maybeScreenshot() {
	select {
	case req := <-c.screenshots.req:
		defer close(req.out)
		req.out <- req.capture(c.r)
	default:
	}
}

func (c *Client) Screenshot(ctx context.Context) (image.Image, error) {
	return c.captureFrame(ctx, func(r *NoxRender) image.Image { return r.CopyPixBuffer() })
}

func (c *Client) captureFrame(ctx context.Context, capture func(*NoxRender) image.Image) (image.Image, error) {
	out := make(chan image.Image, 1)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case c.screenshots.req <- screenshotRequest{capture: capture, out: out}:
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case img := <-out:
		return img, nil
	}
}

func screenshotHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	img, err := noxClient.Screenshot(ctx)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	} else if img == nil {
		w.WriteHeader(http.StatusNotImplemented)
		return
	}
	qu := r.URL.Query()
	switch qu.Get("f") {
	case "png":
		_ = png.Encode(w, img)
	case "jpg", "jpeg":
		fallthrough
	default:
		var opt *jpeg.Options
		if q, err := strconv.Atoi(qu.Get("q")); err == nil {
			if q >= 1 && q <= 100 {
				opt = &jpeg.Options{Quality: q}
			}
		}
		_ = jpeg.Encode(w, img, opt)
	}
}
