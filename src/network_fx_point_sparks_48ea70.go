package opennox

import (
	"image"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

type pointSparkFXSpec48EA70 struct {
	color   legacy.PointSparkColor
	count   int
	speed   int
	minLife int
}

var bluePointSparkFXSpec_492648 = pointSparkFXSpec48EA70{legacy.PointSparkBlue, 50, 1000, 30}

type pointSparkFXHooks48EA70 struct {
	connected func() bool
	typeID    func(pointSparkFXSpec48EA70) int
	random    func(min, max int) int
	frame     func() uint32
	spawn     func(typ int, pos image.Point) *client.Drawable
	activate  func(*client.Drawable)
}

func pointSparkFXSpecForOp48EA70(op netmsg.Op) (pointSparkFXSpec48EA70, bool) {
	switch op {
	case netmsg.MSG_FX_BLUE_SPARKS:
		return bluePointSparkFXSpec_492648, true
	case netmsg.MSG_FX_YELLOW_SPARKS:
		return pointSparkFXSpec48EA70{legacy.PointSparkYellow, 25, 500, 25}, true
	case netmsg.MSG_FX_CYAN_SPARKS:
		return pointSparkFXSpec48EA70{legacy.PointSparkCyan, 25, 500, 25}, true
	case netmsg.MSG_FX_VIOLET_SPARKS:
		return pointSparkFXSpec48EA70{legacy.PointSparkViolet, 25, 500, 25}, true
	default:
		return pointSparkFXSpec48EA70{}, false
	}
}

func handlePointSparkFXNative48EA70(op netmsg.Op, data []byte, hooks pointSparkFXHooks48EA70) int {
	spec, ok := pointSparkFXSpecForOp48EA70(op)
	if !ok || len(data) < 5 {
		return -1
	}
	if !hooks.connected() {
		return 5
	}
	spawnPointSparkFXNative48EA70(spec, readSignedProjectileFXPoint(data[1:5]), hooks)
	return 5
}

// GAME.EXE 004996A5 rolls the lifetime before reading the expiration frame.
func setSparkFrames_4996A5(effect *client.DrawableUnionSpark, minLife, maxLife int,
	random func(min, max int) int, frame func() uint32,
) {
	lifetime := uint32(random(minLife, maxLife))
	effect.ExpireFrame = frame() + lifetime
	effect.StartFrame = frame()
}

// spawnPointSparkFXNative48EA70 is shared by wire FX packets and local
// effects such as SummonEffect. The legacy helper writes drawable state by
// PE32 byte offsets, so all callers stay on this native-width path.
func spawnPointSparkFXNative48EA70(spec pointSparkFXSpec48EA70, pos image.Point, hooks pointSparkFXHooks48EA70) {
	typ := hooks.typeID(spec)
	for range spec.count {
		dr := hooks.spawn(typ, pos)
		if dr == nil {
			continue
		}
		effect := dr.UnionSpark()
		effect.PositionXFixed12 = uint32(dr.WorldPosition.X) << 12
		effect.PositionYFixed12 = uint32(dr.WorldPosition.Y) << 12
		dr.AngleOrIdleState = byte(hooks.random(0, 255))
		effect.Speed = uint32(hooks.random(1, spec.speed))
		setSparkFrames_4996A5(effect, spec.minLife, 64, hooks.random, hooks.frame)
		dr.Elevation = 0
		dr.VerticalSpeed = int8(hooks.random(2, 10))
		hooks.activate(dr)
	}
}

func (c *Client) handlePointSparkFXPacketNative48EA70(op netmsg.Op, data []byte) int {
	return handlePointSparkFXNative48EA70(op, data, c.pointSparkFXHooksNative48EA70())
}

func (c *Client) spawnPointSparkFXNative48EA70(spec pointSparkFXSpec48EA70, pos image.Point) {
	spawnPointSparkFXNative48EA70(spec, pos, c.pointSparkFXHooksNative48EA70())
}

func (c *Client) pointSparkFXHooksNative48EA70() pointSparkFXHooks48EA70 {
	return pointSparkFXHooks48EA70{
		connected: nox_client_isConnected,
		typeID: func(spec pointSparkFXSpec48EA70) int {
			return legacy.ClientPointSparkType_6F981C(spec.color)
		},
		random:   c.srv.Rand.Other.Int,
		frame:    c.srv.Frame,
		spawn:    c.LoadAndLinkDrawable_45A360,
		activate: c.Objs.LinkEvictableDrawable_45A110,
	}
}
