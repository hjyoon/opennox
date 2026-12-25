package opennox

import (
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	client.RegisterThingParse("PRETTYNAME", parseThingPrettyName_44C480)
	client.RegisterThingParse("DESCRIPTION", parseThingDescription_44C4B0)
}

func parseThingPrettyName_44C480(typ *client.ObjectType, _ *binfile.MemFile, stringID string, _ []byte) error {
	noxClient.Things.SetLocalizedName(typ, strman.ID(stringID))
	return nil
}

func parseThingDescription_44C4B0(typ *client.ObjectType, _ *binfile.MemFile, stringID string, _ []byte) error {
	noxClient.Things.SetLocalizedDescription(typ, strman.ID(stringID))
	return nil
}

func (c *Client) Nox_things_free_44C580() {
	c.Things.Each(func(it *client.ObjectType) {
		if it.DrawData != nil {
			freeDrawableData(it.DrawData, it.DrawFunc)
		}
	})
	c.Things.Nox_things_free_44C580_B()
	c.mapObjectTypeCodes = nil
	c.projectileTrailTypes = projectileTrailTypeCache{}
	c.cloudParticleTypes = cloudParticleTypes{}
	c.vortexSourceCache = vortexSourceCache{}
	if !noxflags.HasGame(noxflags.GameHost) {
		freeMapObjectTypeTOC_42BF80()
	}
}

func freeDrawableData(ptr unsafe.Pointer, fnc unsafe.Pointer) {
	legacy.FreeDrawDataByKind_44C650(ptr, client.DrawableDataKind(fnc))
}
