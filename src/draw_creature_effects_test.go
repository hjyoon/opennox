//go:build !server

package opennox

import (
	"image"
	"testing"

	"github.com/opennox/libs/prand"
	"github.com/opennox/opennox/v1/client"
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
