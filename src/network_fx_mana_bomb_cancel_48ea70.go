package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/legacycrt"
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

func resolveManaBombCancelTypeNative48EA70(cache *int, lookup func(string) int) int {
	if *cache == 0 {
		*cache = lookup("CyanSpark")
	}
	return *cache
}

func handleManaBombCancelNative48EA70(data []byte, hooks manaBombCancelHooks48EA70) int {
	if len(data) < 5 {
		return -1
	}
	if !hooks.connected() {
		return 5
	}

	center := image.Pt(
		int(int16(binary.LittleEndian.Uint16(data[1:3]))),
		int(int16(binary.LittleEndian.Uint16(data[3:5]))),
	)
	radius := hooks.radius()
	// The PE32 routine stores the conversion in unsigned v252 before shifting.
	innerRadius := int32(uint32(radius) >> 2)
	typeID := hooks.typeID()
	for range manaBombCancelSparkCount48EA70 {
		distance := innerRadius + int32(hooks.random(0, int(radius)))
		if distance > radius {
			distance = radius
		}
		angle := uint8(hooks.random(0, 255))
		dir := sincosTable16[angle]
		pos := image.Pt(
			int(int32(center.X)+distance*int32(dir.X)/16),
			int(int32(center.Y)+distance*int32(dir.Y)/16),
		)
		dr := hooks.spawn(typeID, pos)
		if dr == nil {
			continue
		}

		effect := dr.UnionSpark()
		effect.PositionXFixed12 = uint32(dr.WorldPosition.X) << 12
		effect.PositionYFixed12 = uint32(dr.WorldPosition.Y) << 12
		dr.AngleOrIdleState = 0
		effect.Speed = 0
		lifetime := hooks.random(30, 40)
		effect.ExpireFrame = hooks.frame() + uint32(lifetime)
		effect.StartFrame = hooks.frame()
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
			return resolveManaBombCancelTypeNative48EA70(
				&c.fxManaBombCancelType,
				c.Things.IndByID,
			)
		},
		random:   c.srv.Rand.Other.Int,
		frame:    c.srv.Frame,
		spawn:    c.LoadAndLinkDrawable_45A360,
		activate: c.Objs.LinkEvictableDrawable_45A110,
	})
}
