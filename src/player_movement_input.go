package opennox

import (
	"image"
	"math"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

// playerCursorDirection_42DC88 follows GAME.EXE at PE32 file offset 0x2DC88.
func playerCursorDirection_42DC88(relativeX, relativeY int) uint8 {
	const (
		fullTurn       = float64(float32(2 * math.Pi))   // GAME.EXE 00583514.
		unitsPerRadian = float64(float32(128 / math.Pi)) // GAME.EXE 00583510.
	)
	angle := math.Atan2(float64(relativeY), float64(relativeX))
	angle = legacycrt.Add53TowardZero(angle, fullTurn)
	direction := legacycrt.Mul53TowardZero(angle, unitsPerRadian)
	direction = legacycrt.Add53TowardZero(direction, 0.5) // GAME.EXE 0058350C.
	return uint8(int(direction))
}

// cursorBeyondRunDistance_4F8C4B follows GAME.EXE at PE32 file offset 0xF8C4B.
// FILD reads the integer cursor directly and the comparison uses the retained
// x87 distance. The branch proceeds only for an ordered value above 100².
func cursorBeyondRunDistance_4F8C4B(cursor image.Point, position types.Pointf) bool {
	dx := legacycrt.Add53TowardZero(float64(cursor.X), -float64(position.X))
	dy := legacycrt.Add53TowardZero(float64(cursor.Y), -float64(position.Y))
	ySquared := legacycrt.Mul53TowardZero(dy, dy)
	xSquared := legacycrt.Mul53TowardZero(dx, dx)
	return legacycrt.Add53TowardZero(ySquared, xSquared) > 100*100
}
