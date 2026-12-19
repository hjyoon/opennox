package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type rayDrawIdentities struct {
	lightning, chain, energy, green, plasma unsafe.Pointer
}

func init() {
	for _, entry := range []struct {
		name    string
		address unsafe.Pointer
		draw    client.DrawableDrawFunc
	}{
		{"LightningDraw", rayDrawIDs.lightning, drawNormalLightning},
		{"ChainLightningBoltDraw", rayDrawIDs.chain, drawNormalLightning},
		{"EnergyBoltDraw", rayDrawIDs.energy, drawEnergyLightning},
		{"GreenBoltDraw", rayDrawIDs.green, drawGreenLightning},
		{"PlasmaDraw", rayDrawIDs.plasma, drawPlasma},
	} {
		client.RegisterDraw(entry.name, entry.address, client.DrawDataNone, nil)
		client.BindDrawGo(entry.address, entry.draw)
	}
}

// rayPoint is the signed pair of 32-bit coordinates used by the native line ABI.
type rayPoint struct {
	x, y int32 // PE32 offsets 0 and 4.
}

func addDrawLinePoints(from, to rayPoint) {
	r := GetClient().R2()
	r.AddPoint(image.Pt(int(from.x), int(from.y)))
	r.AddPoint(image.Pt(int(to.x), int(to.y)))
}

func setRayHaloColor_434040(packedColor uint32) {
	c := noxrender.SplitColor(noxcolor.RGBA5551(packedColor))
	GetClient().R2().Data().SetParticleColor_433F10(noxrender.RGB{R: int(c.R), G: int(c.G), B: int(c.B)})
}

func setRayParticleRadius_434080(radius int32) {
	GetClient().R2().Data().SetParticleRadius_434080(int(radius))
}

func setLineColor_434460(packedColor uint32) {
	GetClient().R2().Data().SetColor2Packed(packedColor)
}

func drawPackedLineFromPoints_49E4B0() bool {
	r := GetClient().R2()
	return r.DrawLineFromPointsPacked(r.Data().Color2Packed())
}

func drawRayHalo_49E4F0(brightness int32) {
	GetClient().R2().DrawGlowLine_49ED80(int(brightness))
}
