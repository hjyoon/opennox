//go:build !server

package opennox

import (
	"image"
	"math"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

const menuMouseSparkStateOffset_69BAB4 = 0x69BAB4 - 0x5D4594

type menuMouseSparkState struct {
	clickLatch   uint32 // PE32 offset 0x00 (0069BAB4).
	trailOriginX int32  // PE32 offset 0x04 (0069BAB8).
	trailOriginY int32  // PE32 offset 0x08 (0069BABC).
	trailActive  uint32 // PE32 offset 0x0C (0069BAC0).
}

type menuMouseSpark struct {
	position       image.Point
	velocity       image.Point
	radius         int
	resizeInterval int
}

// emitMenuMouseSparks_43E464 runs the shell cursor effect in the order used
// by GAME.EXE 0043E464–0043E6F7. PE32 file offset 0x03E464.
func (c *Client) emitMenuMouseSparks_43E464() {
	if memmap.Uint32(0x5D4594, legacy.MouseSparksDisabledOffset_69BAAC) != 0 {
		return
	}
	state := memmap.PtrT[menuMouseSparkState](0x5D4594, menuMouseSparkStateOffset_69BAB4)
	random := c.srv.Rand.Other
	state.emitTrail_43E48E(c.Inp.GetMousePos, random, spawnMenuMouseSpark)
	state.emitClickBurst_43E5EE(c.Inp.GetMousePos, c.Inp.IsMousePressed(seat.MouseButtonLeft), random, clientPlaySoundSpecial, spawnMenuMouseSpark)
}

func (state *menuMouseSparkState) emitTrail_43E48E(cursorPosition func() image.Point, random *prand.Rand, spawn func(menuMouseSpark)) {
	cursor := cursorPosition()
	dx := int32(cursor.X) - state.trailOriginX
	dy := int32(cursor.Y) - state.trailOriginY
	distanceSquared := dx*dx + dy*dy
	if state.trailActive == 0 {
		if distanceSquared > 64 {
			state.trailActive = 1
		}
		return
	}

	// The squared distance wraps in a signed DWORD. A negative input to
	// FSQRT yields the integer-indefinite value with a zero low DWORD.
	sparkCount := int(math.Sqrt(float64(max(distanceSquared, 0)))) / 4
	for range sparkCount {
		segmentPercent := int32(random.Int(0, 100))
		x := state.trailOriginX + dx*segmentPercent/100
		y := state.trailOriginY + dy*segmentPercent/100
		resizeInterval := random.Int(2, 5)
		radius := random.Int(2, 5)
		velocityY := random.Int(-7, 2)
		velocityX := random.Int(-5, 5)
		spawn(menuMouseSpark{
			position:       image.Pt(int(x), int(y)),
			velocity:       image.Pt(velocityX, velocityY),
			radius:         radius,
			resizeInterval: resizeInterval,
		})
	}
	if distanceSquared < 10 {
		state.trailActive = 0
	}
	cursor = cursorPosition()
	state.trailOriginX = int32(cursor.X)
	state.trailOriginY = int32(cursor.Y)
}

func (state *menuMouseSparkState) emitClickBurst_43E5EE(cursorPosition func() image.Point, leftPressed bool, random *prand.Rand, playSound func(sound.ID, int), spawn func(menuMouseSpark)) {
	if !leftPressed {
		state.clickLatch = 0
		return
	}
	// The original consumes this draw even when the burst is already latched.
	random.Int(0, 2)
	if state.clickLatch != 0 {
		return
	}
	state.clickLatch = 1
	playSound(sound.SoundShellMouseBoom, 100)

	const clickSparkCount = 75
	for range clickSparkCount {
		direction := sincosTable16[random.Int(0, 255)]
		speed := random.Int(6, 12)
		velocity := direction.Mul(speed).Div(16).Add(image.Pt(0, -6))
		resizeInterval := random.Int(2, 5)
		radius := random.Int(2, 5)
		cursor := cursorPosition()
		x := int32(cursor.X) + int32(velocity.X)
		y := int32(cursor.Y) + int32(velocity.Y)
		spawn(menuMouseSpark{
			position:       image.Pt(int(x), int(y)),
			velocity:       velocity,
			radius:         radius,
			resizeInterval: resizeInterval,
		})
	}
}

func spawnMenuMouseSpark(spark menuMouseSpark) {
	legacy.SpawnScreenParticle_431540(4, spark.position.X, spark.position.Y,
		spark.velocity.X, spark.velocity.Y, 1, spark.radius, spark.resizeInterval, 2, 1)
}
