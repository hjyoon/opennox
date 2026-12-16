package noxrender

import (
	"image"
	"testing"
)

func newRenderData(w, h int) *RenderData {
	p := new(RenderData)
	p.Reset()
	p.SetImageClipBounds(image.Rect(0, 0, w, h))
	p.spriteColorMultiplier = RGB{0xff, 0xff, 0xff}
	return p
}

func TestSetRenderClipRectPE32(t *testing.T) {
	oldImageClip := image.Rect(2, 3, 60, 41)
	oldPrimitiveClip := image.Rect(2, 3, 59, 40)
	renderBounds := image.Rect(0, 0, 64, 48)
	for _, tc := range []struct {
		name          string
		origin, size  image.Point
		imageClip     image.Rectangle
		primitiveClip image.Rectangle
		intersects    bool
	}{
		{
			name:   "right-edge-wraps-to-negative",
			origin: image.Pt(1, 5), size: image.Pt(2147483647, 10),
			imageClip: oldImageClip, primitiveClip: oldPrimitiveClip,
		},
		{
			name:   "right-edge-wraps-to-positive",
			origin: image.Pt(-2, 4), size: image.Pt(-2147483648, 9),
			imageClip: image.Rect(0, 4, 64, 13), primitiveClip: image.Rect(0, 4, 63, 12),
			intersects: true,
		},
		{
			name:   "single-pixel",
			origin: image.Pt(63, 47), size: image.Pt(1, 1),
			imageClip: image.Rect(63, 47, 64, 48), primitiveClip: image.Rect(63, 47, 63, 47),
			intersects: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := newRenderData(64, 48)
			data.SetRenderBounds(renderBounds)
			data.SetClipFlag(3)
			data.SetImageClipBounds(oldImageClip)
			data.SetPrimitiveClipBounds(oldPrimitiveClip)
			if got := data.SetRenderClipRect_49F6F0(tc.origin, tc.size); got != tc.intersects {
				t.Fatalf("intersection = %t, want %t", got, tc.intersects)
			}
			if got := data.ImageClipBounds(); got != tc.imageClip {
				t.Fatalf("image clip = %v, want %v", got, tc.imageClip)
			}
			if got := data.PrimitiveClipBounds(); got != tc.primitiveClip {
				t.Fatalf("primitive clip = %v, want %v", got, tc.primitiveClip)
			}
			if data.ClipFlag() != 3 || data.RenderBounds() != renderBounds {
				t.Fatal("clip setup changed the enable flag or the render bounds")
			}
		})
	}
}

type blendConf struct {
	useClip      bool
	multiply14   bool
	flag16       bool
	colorize17   bool
	alphaEnabled bool
	alpha        byte
}

func (c *blendConf) SetTo(p *RenderData) {
	p.SetClip(c.useClip)
	if c.multiply14 {
		p.SetColorMultiplication_4345F0(1)
	} else {
		p.SetColorMultiplication_4345F0(0)
	}
	p.SetColorMultiplierIsWhite(c.flag16)
	if c.colorize17 {
		p.SetColorization_434600(1)
	} else {
		p.SetColorization_434600(0)
	}
	p.SetAlphaEnabled(c.alphaEnabled)
	p.SetAlpha(c.alpha)
}
