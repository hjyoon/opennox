package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/client"
)

type smokeBlastFXTypes struct {
	puffType_6F9894  int
	smokeType_6F9898 int
}

type smokeBlastHooks48EA70 struct {
	connected func() bool
	lookup    func(string) int
	spawn     func(typ int, pos image.Point) *client.Drawable
	random    func(min, max int) int
	activate  func(dr *client.Drawable)
}

func (types *smokeBlastFXTypes) resolve_492D39(lookup func(string) int) {
	if types.smokeType_6F9898 == 0 {
		types.smokeType_6F9898 = lookup("Smoke")
		types.puffType_6F9894 = lookup("Puff")
	}
}

func handleSmokeBlastNative48EA70(data []byte, types *smokeBlastFXTypes, hooks smokeBlastHooks48EA70) int {
	if len(data) < 5 {
		return -1
	}
	if !hooks.connected() {
		return 5
	}

	types.resolve_492D39(hooks.lookup)
	pos := readSignedProjectileFXPoint(data[1:5])
	if dr := hooks.spawn(types.smokeType_6F9898, pos); dr != nil {
		dr.Elevation = 20
		hooks.activate(dr)
	}
	for i := 0; i < 6; i++ {
		// GAME.EXE reads each coordinate after its jitter roll, Y first.
		jitterY := hooks.random(-15, 15)
		y := int(int16(binary.LittleEndian.Uint16(data[3:5]))) + jitterY
		jitterX := hooks.random(-15, 15)
		x := int(int16(binary.LittleEndian.Uint16(data[1:3]))) + jitterX
		if dr := hooks.spawn(types.puffType_6F9894, image.Pt(x, y)); dr != nil {
			dr.Elevation = uint16(hooks.random(5, 25))
			hooks.activate(dr)
		}
	}
	return 5
}

func (c *Client) handleSmokeBlastPacketNative48EA70(data []byte) int {
	return handleSmokeBlastNative48EA70(data, &c.smokeBlastTypes, smokeBlastHooks48EA70{
		connected: nox_client_isConnected,
		lookup:    c.Things.IndByID,
		spawn:     c.LoadAndLinkDrawable_45A360,
		random:    c.srv.Rand.Other.Int,
		activate:  c.Objs.LinkEvictableDrawable_45A110,
	})
}
