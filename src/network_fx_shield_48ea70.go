package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/client"
)

var sphericalShieldNames48EA70 = [...]string{
	"SphericalShieldNW",
	"SphericalShieldN",
	"SphericalShieldNE",
	"SphericalShieldW",
	"",
	"SphericalShieldE",
	"SphericalShieldSW",
	"SphericalShieldS",
	"SphericalShieldSE",
}

type sphericalShieldFXTypes struct {
	typeIDs_715168     [len(sphericalShieldNames48EA70)]int
	initialized_71518C bool
}

func (types *sphericalShieldFXTypes) initialize_4B7F90(lookup func(string) int) {
	if types.initialized_71518C {
		return
	}
	for i, name := range sphericalShieldNames48EA70 {
		if name != "" {
			types.typeIDs_715168[i] = lookup(name)
		}
	}
	types.initialized_71518C = true
}

type shieldFXHooks48EA70 struct {
	connected func() bool
	byCode    func(uint16) *client.Drawable
	lookup    func(string) int
	eachNear  func(image.Rectangle, func(*client.Drawable))
	spawn     func(int, image.Point) *client.Drawable
}

func handleShieldFXNative48EA70(data []byte, types *sphericalShieldFXTypes, hooks shieldFXHooks48EA70) int {
	if len(data) < 4 {
		return -1
	}
	if !hooks.connected() {
		return 4
	}
	code := binary.LittleEndian.Uint16(data[1:3])
	direction := int(data[3])
	if direction >= len(sphericalShieldNames48EA70) {
		return 4
	}
	types.initialize_4B7F90(hooks.lookup)
	// The direction lookup at 004B80E9 precedes the owner lookup. Allocation
	// at 004B8193 uses the cached type from 004B7F90.
	lookupName := sphericalShieldNames48EA70[direction]
	switch direction {
	case 1:
		lookupName = "ShpericalShieldN" // Original lookup string at 005B2458.
	case 2:
		lookupName = sphericalShieldNames48EA70[0]
	}
	if lookupName != "" {
		hooks.lookup(lookupName)
	}
	target := hooks.byCode(code)
	if target == nil {
		return 4
	}
	// The original scans each intersecting cell through the inclusive end
	// coordinates. Its duplicate callback compares every drawable in a cell.
	bounds := image.Rectangle{
		Min: target.WorldPosition.Sub(image.Pt(10, 10)),
		Max: target.WorldPosition.Add(image.Pt(10, 10)),
	}
	duplicate := false
	hooks.eachNear(bounds, func(dr *client.Drawable) {
		if duplicate || dr == nil {
			return
		}
		for _, typ := range types.typeIDs_715168 {
			if typ != 0 && dr.TypeIDVal == uint32(typ) && *dr.ShieldTargetNetCodeWord() == uint32(code) {
				duplicate = true
				return
			}
		}
	})
	shieldType := types.typeIDs_715168[direction]
	if duplicate || shieldType == 0 {
		return 4
	}
	dr := hooks.spawn(shieldType, target.WorldPosition.Add(image.Pt(0, 3)))
	if dr != nil {
		*dr.ShieldTargetNetCodeWord() = uint32(code)
	}
	return 4
}

func (c *Client) handleShieldFXPacketNative48EA70(data []byte) int {
	return handleShieldFXNative48EA70(data, &c.sphericalShieldTypes, shieldFXHooks48EA70{
		connected: nox_client_isConnected,
		byCode:    c.Objs.ByNetCode,
		lookup:    c.Things.IndByID,
		eachNear:  c.Objs.ForEachDrawableInRect_49AB00,
		spawn:     c.LoadAndLinkDrawable_45A360,
	})
}
