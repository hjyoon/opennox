package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
)

type deathRayFXHooks492820 struct {
	connected func() bool
	sparkType func() int
	spawn     func(int, image.Point) *client.Drawable
	random    func(int, int) int
	frame     func() uint32
	activate  func(*client.Drawable)
}

// handleDeathRayFX_492820 places the violet sparks of a received Death Ray.
// GAME.EXE PE32 file offset 0x092820.
func handleDeathRayFX_492820(packet []byte, hooks deathRayFXHooks492820) int {
	if len(packet) < rayFXPacketSize48EA70 {
		return -1
	}
	if !hooks.connected() {
		return rayFXPacketSize48EA70
	}

	originX := packet[1:3]
	originY := packet[3:5]
	dx := int32(binary.LittleEndian.Uint16(packet[5:7])) - int32(binary.LittleEndian.Uint16(originX))
	dy := int32(binary.LittleEndian.Uint16(packet[7:9])) - int32(binary.LittleEndian.Uint16(originY))
	// The signed DWORD sum wraps before FSQRT. A negative sum yields the
	// integer-indefinite QWORD whose low DWORD is zero.
	squaredDistance := dx*dx + dy*dy
	distance := legacycrt.TruncateSignedQWORDLow(legacycrt.Sqrt53TowardZero(float64(squaredDistance))) + 1
	count := distance/2 + 1
	for index := int32(0); index < count; index++ {
		// 004928A8 and 004928BD reread the packet origin for each spark.
		x := int32(binary.LittleEndian.Uint16(originX)) + (2*dx*index)/distance
		typ := hooks.sparkType()
		y := int32(binary.LittleEndian.Uint16(originY)) + (2*dy*index)/distance
		drawable := hooks.spawn(typ, image.Pt(int(x), int(y)))
		if drawable == nil {
			continue
		}

		spark := drawable.UnionSpark()
		spark.PositionXFixed12 = uint32(x) << 12
		spark.PositionYFixed12 = uint32(y) << 12
		drawable.AngleOrIdleState = byte(hooks.random(0, 255))
		spark.Speed = uint32(hooks.random(1, 200))
		lifetime := uint32(hooks.random(20, 40))
		spark.ExpireFrame = hooks.frame() + lifetime
		spark.StartFrame = hooks.frame()
		drawable.Elevation = uint16(hooks.random(15, 30))
		drawable.VerticalSpeed = int8(hooks.random(-4, 4))
		hooks.activate(drawable)
	}
	return rayFXPacketSize48EA70
}

func (c *Client) receiveDeathRayFX_492820(packet []byte) int {
	return handleDeathRayFX_492820(packet, deathRayFXHooks492820{
		connected: nox_client_isConnected,
		sparkType: legacy.ClientVioletSparkType_6F9830,
		spawn:     c.LoadAndLinkDrawable_45A360,
		random:    c.srv.Rand.Other.Int,
		frame:     c.srv.Frame,
		activate:  c.Objs.LinkEvictableDrawable_45A110,
	})
}
