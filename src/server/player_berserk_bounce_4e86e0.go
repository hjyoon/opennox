package server

import "github.com/opennox/opennox/v1/internal/legacycrt"

type playerBerserkBounceHooks4E86E0[O comparable] struct {
	mass     func(O) float32
	velocity func(O, int) float32
	store    func(O, int, float32)
}

// playerBerserkBounce4E86E0 preserves the gameplay x87 precision, live
// velocity loads, binary32 temporaries and store order of GAME.EXE 004E86E0.
func playerBerserkBounce4E86E0[O comparable](
	player, other O,
	hooks playerBerserkBounceHooks4E86E0[O],
) {
	var zero O
	if player == zero || other == zero {
		return
	}

	playerMass := hooks.mass(player)
	otherMass := hooks.mass(other)
	memory := objectForceMemory32_52DF80
	add, sub := objectForceAdd53_52DF80, objectForceSub53_52DF80
	mul, div := objectForceMul53_52DF80, objectForceDiv53_52DF80
	spill := legacycrt.Float32TowardZero
	combinedMass := memory(spill(add(float64(otherMass), memory(playerMass))))
	playerCoeff := div(
		sub(float64(playerMass), memory(otherMass)),
		combinedMass,
	)
	otherTwiceCoeff := spill(div(
		add(float64(otherMass), float64(otherMass)),
		combinedMass,
	))

	playerY := add(
		mul(float64(hooks.velocity(player, 1)), playerCoeff),
		mul(float64(otherTwiceCoeff), memory(hooks.velocity(other, 1))),
	)
	otherCoeff := div(
		sub(float64(otherMass), memory(playerMass)),
		combinedMass,
	)
	playerTwiceCoeff := div(
		add(float64(playerMass), float64(playerMass)),
		combinedMass,
	)

	otherX := spill(add(
		mul(otherCoeff, memory(hooks.velocity(other, 0))),
		mul(playerTwiceCoeff, memory(hooks.velocity(player, 0))),
	))
	otherY := spill(add(
		mul(otherCoeff, memory(hooks.velocity(other, 1))),
		mul(playerTwiceCoeff, memory(hooks.velocity(player, 1))),
	))
	playerX := spill(add(
		mul(float64(hooks.velocity(player, 0)), playerCoeff),
		mul(float64(otherTwiceCoeff), memory(hooks.velocity(other, 0))),
	))

	hooks.store(player, 0, playerX)
	hooks.store(player, 1, spill(playerY))
	hooks.store(other, 1, otherY)
	hooks.store(other, 0, otherX)
}
