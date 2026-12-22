package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

type summonFXHooks48EA70 struct {
	connected   func() bool
	typeID      func(string) int
	spawnParent func(int, image.Point) *client.Drawable
	newChild    func(int) *client.Drawable
	direction   func(byte) byte
	frame       func() uint32
}

func handleSummonFXNative48EA70(data []byte, hooks summonFXHooks48EA70) int {
	if len(data) < 12 {
		return -1
	}
	if !hooks.connected() {
		return 12
	}
	readPosition := func() image.Point {
		return image.Pt(int(binary.LittleEndian.Uint16(data[1:3])), int(binary.LittleEndian.Uint16(data[3:5])))
	}
	pos := readPosition()
	id := binary.LittleEndian.Uint16(data[5:7])
	thing := binary.LittleEndian.Uint16(data[7:9])
	direction := data[9]
	lifetime := binary.LittleEndian.Uint16(data[10:12])
	parent := hooks.spawnParent(hooks.typeID("SummonEffect"), pos)
	if parent == nil {
		return 12
	}
	child := hooks.newChild(int(thing))
	if child == nil {
		return 12
	}
	child.WorldPosition = readPosition()
	child.AnimationDirection = hooks.direction(direction)
	child.AnimationState = 8
	state := parent.UnionSummon()
	state.Child = child
	state.Lifetime = lifetime
	state.ID = id
	parent.AnimationStartFrame = hooks.frame()
	return 12
}

func handleSummonCancelFXNative48EA70(data []byte, connected func() bool, hooks legacy.SummonCancelHooks4B7EE0) int {
	if len(data) < 3 {
		return -1
	}
	if !connected() {
		return 3
	}
	legacy.CancelClientSummonEffect_4B7EE0(binary.LittleEndian.Uint16(data[1:3]), hooks)
	return 3
}

func (c *Client) summonFXHooksNative48EA70() summonFXHooks48EA70 {
	return summonFXHooks48EA70{
		connected:   nox_client_isConnected,
		typeID:      c.Things.IndByID,
		spawnParent: c.LoadAndLinkDrawable_45A360,
		newChild:    c.NewDrawableForThing_45A240,
		direction: func(v byte) byte {
			return byte(legacy.Nox_xxx_math_509EA0(int(v)))
		},
		frame: c.srv.Frame,
	}
}

func (c *Client) handleSummonFXPacketNative48EA70(data []byte) int {
	return handleSummonFXNative48EA70(data, c.summonFXHooksNative48EA70())
}

func (c *Client) handleSummonCancelFXPacketNative48EA70(data []byte) int {
	return handleSummonCancelFXNative48EA70(data, nox_client_isConnected, legacy.SummonCancelHooks4B7EE0{
		TypeID:     func(name string) uint32 { return uint32(c.Things.IndByID(name)) },
		First:      c.Objs.FirstDrawable_45A060,
		PointSpark: c.spawnSummonBlueSparks_499610,
		DeleteChild: func(child *client.Drawable) {
			if child != nil {
				c.FreeDrawable_45A4B0(child)
			}
		},
		DeleteParent: c.DeleteDrawable_45A4E0,
	})
}
