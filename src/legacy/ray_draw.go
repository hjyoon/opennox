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
		client.RegisterDraw(entry.name, entry.address, 0, nil)
		client.BindDrawGo(entry.address, entry.draw)
	}
}

// rayPoint is the signed pair of 32-bit coordinates used by the native line ABI.
type rayPoint struct {
	field_0, field_4 int32
}

func addDrawLinePoints(from, to rayPoint) {
	r := GetClient().R2()
	r.AddPoint(image.Pt(int(from.field_0), int(from.field_4)))
	r.AddPoint(image.Pt(int(to.field_0), int(to.field_4)))
}

func setRayHalo(color int32) {
	c := noxrender.SplitColor(noxcolor.RGBA5551(color))
	GetClient().R2().Data().SetColorInt54(noxrender.RGB{R: int(c.R), G: int(c.G), B: int(c.B)})
}

func setRayIntensity(intensity int32) {
	GetClient().R2().Data().SetField262(int(intensity))
}

func setRayColor(color int32) {
	GetClient().R2().Data().SetColor2(noxcolor.RGBA5551(color))
}

func drawRayLine() {
	r := GetClient().R2()
	r.DrawLineFromPoints(r.Data().Color2())
}

func drawRayHalo(extent int32) {
	GetClient().R2().DrawParticles49ED80(int(extent))
}
