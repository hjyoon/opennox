//go:build !server

package opennox

import (
	"image"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/prand"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestBubbleSpawnPositionSamplesYBeforeX(t *testing.T) {
	const seed = 4310
	baseServer := &server.Server{}
	baseServer.Rand.Other = prand.New(seed)
	drawClient := &Client{srv: &Server{Server: baseServer}}
	origin := image.Pt(-180, 220)
	const horizontalSpread, verticalSpread = 6, 10

	// GAME.EXE 004751B0 samples Y with the larger range before X at 004751CC.
	reference := prand.New(seed)
	want := origin
	want.Y += reference.Int(-verticalSpread, verticalSpread)
	want.X += reference.Int(-horizontalSpread, horizontalSpread)
	if got := drawClient.bubbleSpawnPosition_4747EE(origin, horizontalSpread, verticalSpread); got != want {
		t.Fatalf("bubble position = %v, want %v", got, want)
	}
}

func TestDrawableMovedUsesPackedCoordinates(t *testing.T) {
	position := image.Pt(-27, -110)
	drawable := &client.Drawable{
		WorldPosition:     position,
		PreviousPositionX: uint32(position.X),
		PreviousPositionY: uint32(position.Y),
	}
	if drawableMoved_47476E(drawable) {
		t.Fatal("unchanged negative coordinates counted as motion")
	}
	drawable.WorldPosition.Y++
	if !drawableMoved_47476E(drawable) {
		t.Fatal("change on the Y axis was missed")
	}
}

func TestCreatureEffectPassesSkipNilDrawable(t *testing.T) {
	drawClient := &Client{}
	drawClient.drawCreatureBackEffects_4746C0(nil, nil)
	drawClient.drawCreatureFrontEffects_474E60(nil, nil)
}

func TestVampirismSparks47524EPreserveColorAndCoordinateWidth(t *testing.T) {
	wasPaused := noxflags.HasGame(noxflags.GamePause)
	t.Cleanup(func() {
		if wasPaused {
			noxflags.SetGame(noxflags.GamePause)
		} else {
			noxflags.UnsetGame(noxflags.GamePause)
		}
	})
	s := &server.Server{}
	s.Rand.Other = prand.New(17)
	r := noxrender.NewRender(nil, s)
	t.Cleanup(r.Part.Free)
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	r.SetData(data)
	pix := noximage.NewImage16(image.Rect(0, 0, 32, 24))
	r.SetPixBuffer(pix)
	data.SetClip(true)
	data.SetImageClipBounds(image.Rect(2, 1, 30, 23))
	data.SetPrimitiveClipBounds(image.Rect(2, 1, 29, 22))
	data.SetColor2Packed(0x12345678)
	r.Part.RenderGlow = false
	c := &Client{srv: &Server{Server: s}, r: NewNoxRender(r)}
	drawable := &client.Drawable{
		WorldPosition: image.Pt(2147483644, 2147483644),
		ZSizeMax:      -0.9,
		Buffs:         1 << server.ENCHANT_VAMPIRISM,
	}
	vp := &noxrender.Viewport{
		Screen: image.Rectangle{Min: image.Pt(22, 22), Max: pix.Rect.Max},
		World:  image.Rectangle{Min: image.Pt(-2147483648, -2147483648)},
	}
	noxflags.SetGame(noxflags.GamePause)
	c.drawCreatureFrontEffects_474E60(vp, drawable)
	if data.Color2Packed() != 0x12345678 || s.Rand.Other.Index() != 17 {
		t.Fatal("paused Vampirism changed the primitive color or sampled the RNG")
	}
	noxflags.UnsetGame(noxflags.GamePause)
	c.drawCreatureFrontEffects_474E60(vp, drawable)

	// GAME.EXE 00475321 writes both halves of the color. The forty draws
	// from the Other RNG produce these visible point pixels.
	if word := data.Color2Packed(); word != 0x7edf7edf || s.Rand.Other.Index() != 57 {
		t.Fatalf("spark color=%#08x RNG=%d", word, s.Rand.Other.Index())
	}
	want := []image.Point{
		{X: 18, Y: 10}, {X: 18, Y: 11}, {X: 19, Y: 11}, {X: 18, Y: 12}, {X: 19, Y: 12},
		{X: 18, Y: 14}, {X: 19, Y: 14}, {X: 18, Y: 15}, {X: 19, Y: 15},
		{X: 18, Y: 16}, {X: 19, Y: 16}, {X: 18, Y: 17}, {X: 18, Y: 18},
	}
	for _, point := range want {
		if color := pix.RGBA5551At(point.X, point.Y); color != 0x7edf {
			t.Errorf("spark pixel at %v = %#04x", point, color)
		}
	}
	var lit int
	for _, pixel := range pix.Pix {
		if pixel != 0 {
			lit++
		}
	}
	if lit != len(want) {
		t.Fatalf("lit spark pixels=%d, want %d", lit, len(want))
	}
}
