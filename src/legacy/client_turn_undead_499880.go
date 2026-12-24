package legacy

import (
	"image"
	"math"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
)

// UndeadKillerType_6FD978 is the shared client type index read by GAME.EXE 004998AB.
var UndeadKillerType_6FD978 uint32

type TurnUndeadEffectHooks499880 struct {
	Lookup       func(string) int
	Spawn        func(int, image.Point) *client.Drawable
	Frame        func() uint32
	Activate     func(*client.Drawable)
	SightDestroy func(*client.Drawable)
}

// SpawnTurnUndeadEffect_499880 is shared by the packet receiver and the
// original native entry. GAME.EXE reads the origin and type on each attempt.
func SpawnTurnUndeadEffect_499880(origin func() image.Point, hooks TurnUndeadEffectHooks499880) *client.Drawable {
	if UndeadKillerType_6FD978 == 0 {
		UndeadKillerType_6FD978 = uint32(hooks.Lookup("UndeadKiller"))
	}
	var drawable *client.Drawable
	for direction := 0; direction < 256; direction += 6 {
		pos := origin()
		drawable = hooks.Spawn(int(int32(UndeadKillerType_6FD978)), pos)
		if drawable == nil {
			continue
		}
		drawable.EffectDirectionWord = drawable.EffectDirectionWord&0xffff0000 | uint32(direction)
		cosine, sine := server.SinCosDir(byte(direction))
		drawable.PredictionVelocityXBits = math.Float32bits(cosine * 4)
		drawable.PredictionDampingBits = 0
		drawable.PredictionVelocityYBits = math.Float32bits(sine * 4)
		drawable.AnimationStartFrame = hooks.Frame()
		pos = origin()
		drawable.EffectReferenceX, drawable.EffectReferenceY = uint32(pos.X), uint32(pos.Y)
		drawable.SecondaryClientUpdateFuncPtr = Get_nox_xxx_sprite_4CA540()
		hooks.Activate(drawable)
		hooks.SightDestroy(drawable)
	}
	return drawable
}
