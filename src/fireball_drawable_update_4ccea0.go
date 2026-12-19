package opennox

import (
	"image"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

type fireballDrawableHooks4CCEA0 struct {
	projectileSparkRuntime
	paused    func() bool
	direction func(image.Point) int
}

// All five Fireball callbacks share the Spark cache. Each update captures
// the signed DWORD delta once and reads the current previous position for
// every sample.
func updateFireballDrawable4CCE70(ball *client.Drawable, power int, typeID *int, hooks fireballDrawableHooks4CCEA0) int {
	if ball.FadingFromSight != 0 || hooks.paused() {
		return 1
	}
	cachedProjectileType(typeID, "Spark", hooks.typeID)
	dx, dy := projectileDelta_4CDE1F(ball)
	count := (abs(dx) + abs(dy)) / 7
	for range count {
		fraction := int32(hooks.random(0, 100))
		pos := image.Pt(
			int(int32(ball.PreviousPositionX)+dx*fraction/100),
			int(int32(ball.PreviousPositionY)+dy*fraction/100),
		)
		spark := hooks.spawn(*typeID, pos)
		if spark == nil {
			continue
		}
		effect := spark.UnionSpark()
		effect.PositionXFixed12 = uint32(pos.X) << 12
		effect.PositionYFixed12 = uint32(pos.Y) << 12
		angleJitter := hooks.random(-25, 25)
		spark.AngleOrIdleState = byte(hooks.direction(image.Pt(int(-dx), int(-dy))) + angleJitter)
		effect.Speed = uint32(int32(power) * int32(hooks.random(100, 300)))
		hooks.setProjectileSparkLifetime_4CDB0A(effect, 30, 45)
		spark.Elevation = 28
		spark.SpriteZOffset = 0
		spark.VerticalSpeed = int8(hooks.random(-2, 4))
		hooks.activate(spark)
	}
	return 1
}

func fireballTrailDirection_4CCFCB(vector image.Point) int {
	x := legacycrt.Float32TowardZero(float64(vector.X))
	y := legacycrt.Float32TowardZero(float64(vector.Y))
	return int(server.DirFromVec(types.Ptf(x, y)))
}

func (c *Client) updateFireballDrawable4CCE70(ball *client.Drawable, power int) int {
	return updateFireballDrawable4CCE70(ball, power, &c.projectileTrailTypes.fireballSpark_7482A8, fireballDrawableHooks4CCEA0{
		projectileSparkRuntime: c.projectileSparkRuntime(),
		paused:                 isGamePaused_413A50,
		direction:              fireballTrailDirection_4CCFCB,
	})
}
