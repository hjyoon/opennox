package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
)

const manaBombCancelSparkCount48EA70 = 150

type manaBombCancelHooks48EA70 struct {
	connected func() bool
	radius    func() int32
	typeID    func() int
	random    func(min, max int) int
	frame     func() uint32
	spawn     func(typ int, pos image.Point) *client.Drawable
	activate  func(dr *client.Drawable)
}

// manaBombCancelRadius48EA70 preserves the binary32 store and signed FISTP
// in the original receive path under the game's startup rounding mode.
func manaBombCancelRadius48EA70(balance float64) int32 {
	return legacycrt.TruncateSignedDWORD(legacycrt.Float32TowardZero(balance))
}

func handleManaBombCancelNative48EA70(data []byte, hooks manaBombCancelHooks48EA70) int {
	if len(data) < 5 {
		return -1
	}
	if !hooks.connected() {
		return 5
	}

	radius := hooks.radius()
	// The PE32 routine stores the conversion in unsigned v252 before shifting.
	innerRadius := int32(uint32(radius) >> 2)
	for range manaBombCancelSparkCount48EA70 {
		distance := innerRadius + int32(hooks.random(0, int(radius)))
		if distance > radius {
			distance = radius
		}
		angle := uint8(hooks.random(0, 255))
		dir := sincosTable16[angle]
		// GAME.EXE 00492B87 reads the center and 00492BA3 reads the startup type.
		center := readSignedProjectileFXPoint(data[1:5])
		pos := image.Pt(
			int(int32(center.X)+distance*int32(dir.X)/16),
			int(int32(center.Y)+distance*int32(dir.Y)/16),
		)
		dr := hooks.spawn(hooks.typeID(), pos)
		if dr == nil {
			continue
		}

		effect := dr.UnionSpark()
		effect.PositionXFixed12 = uint32(dr.WorldPosition.X) << 12
		effect.PositionYFixed12 = uint32(dr.WorldPosition.Y) << 12
		dr.AngleOrIdleState = 0
		effect.Speed = 0
		setSparkFrames_4996A5(effect, 30, 40, hooks.random, hooks.frame)
		dr.Elevation = 0
		dr.VerticalSpeed = int8(hooks.random(4, 10))
		hooks.activate(dr)
	}
	return 5
}

func (c *Client) handleManaBombCancelPacketNative48EA70(data []byte) int {
	return handleManaBombCancelNative48EA70(data, manaBombCancelHooks48EA70{
		connected: nox_client_isConnected,
		radius: func() int32 {
			return manaBombCancelRadius48EA70(c.srv.Balance.Float("ManaBombOutRadius"))
		},
		typeID: func() int {
			return legacy.ClientPointSparkType_6F981C(legacy.PointSparkCyan)
		},
		random:   c.srv.Rand.Other.Int,
		frame:    c.srv.Frame,
		spawn:    c.LoadAndLinkDrawable_45A360,
		activate: c.Objs.LinkEvictableDrawable_45A110,
	})
}
