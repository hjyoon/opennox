package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
)

type sparkExplosionFXTypes struct {
	spark_6F9868          int
	mediumFireBoom_6F986C int
	fireBoom_6F8AD8       int
}

type sparkExplosionFXState48EA70 struct {
	Pos      image.Point
	Strength byte
}

type sparkExplosionFXHooks48EA70 struct {
	connected func() bool
	lookup    func(string) int
	random    func(min, max int) int
	frame     func() uint32
	spawn     func(typ int, pos image.Point) *client.Drawable
	activate  func(*client.Drawable)
}

func decodeSparkExplosionFXState48EA70(data []byte) (sparkExplosionFXState48EA70, bool) {
	if len(data) < 6 {
		return sparkExplosionFXState48EA70{}, false
	}
	return sparkExplosionFXState48EA70{
		Pos:      readSignedProjectileFXPoint(data[1:5]),
		Strength: data[5],
	}, true
}

func (types *sparkExplosionFXTypes) resolve_492456(lookup func(string) int) {
	if types.spark_6F9868 == 0 {
		types.spark_6F9868 = lookup("Spark")
		types.mediumFireBoom_6F986C = lookup("MediumFireBoom")
		types.fireBoom_6F8AD8 = lookup("FireBoom")
	}
}

func sparkExplosionFXParams48EA70(strength byte) (count, speed, minLife int) {
	v := int(strength)
	return 180*v/255 + 10, 2400*v/255 + 200, 10*v/255 + 5
}

func sparkExplosionBoomType48EA70(strength byte, mediumBoom, fireBoom int) int {
	if strength <= 0xaa {
		return mediumBoom
	}
	return fireBoom
}

func handleSparkExplosionFXNative48EA70(data []byte, types *sparkExplosionFXTypes, hooks sparkExplosionFXHooks48EA70) int {
	if len(data) < 6 {
		return -1
	}

	// The original client resolves all three types before its connection gate.
	types.resolve_492456(hooks.lookup)
	if !hooks.connected() {
		return 6
	}

	burst, _ := decodeSparkExplosionFXState48EA70(data)
	sparkType := types.spark_6F9868
	count, speed, minLife := sparkExplosionFXParams48EA70(burst.Strength)
	for range count {
		dr := hooks.spawn(sparkType, burst.Pos)
		if dr == nil {
			continue
		}
		effect := dr.UnionSpark()
		effect.PositionXFixed12 = uint32(dr.WorldPosition.X) << 12
		effect.PositionYFixed12 = uint32(dr.WorldPosition.Y) << 12
		dr.AngleOrIdleState = byte(hooks.random(0, 255))
		effect.Speed = uint32(hooks.random(1, speed))
		setSparkFrames_4996A5(effect, minLife, 96, hooks.random, hooks.frame)
		dr.Elevation = uint16(hooks.random(5, 15))
		dr.SpriteZOffset = 0
		dr.VerticalSpeed = int8(hooks.random(0, 8))
		hooks.activate(dr)
	}

	// GAME.EXE 004924C1 reloads the packet and the boom types after making the sparks.
	boom, _ := decodeSparkExplosionFXState48EA70(data)
	boomType := sparkExplosionBoomType48EA70(boom.Strength, types.mediumFireBoom_6F986C, types.fireBoom_6F8AD8)
	if dr := hooks.spawn(boomType, boom.Pos); dr != nil {
		hooks.activate(dr)
	}
	return 6
}

func (c *Client) handleSparkExplosionFXPacketNative48EA70(data []byte) int {
	return handleSparkExplosionFXNative48EA70(data, &c.sparkExplosionTypes, sparkExplosionFXHooks48EA70{
		connected: nox_client_isConnected,
		lookup:    c.Things.IndByID,
		random:    c.srv.Rand.Other.Int,
		frame:     c.srv.Frame,
		spawn:     c.LoadAndLinkDrawable_45A360,
		activate:  c.Objs.LinkEvictableDrawable_45A110,
	})
}
