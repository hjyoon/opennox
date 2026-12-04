package noxrender

import (
	"image"
)

func newRenderData(w, h int) *RenderData {
	p := new(RenderData)
	p.Reset()
	p.SetImageClipBounds(image.Rect(0, 0, w, h))
	p.spriteColorMultiplier = RGB{0xff, 0xff, 0xff}
	return p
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
