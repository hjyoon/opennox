package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type fieldGuideEntry struct {
	name        *uint16
	description *uint16
	thingType   uint32
	cageImage   unsafe.Pointer
	bookImage   unsafe.Pointer
	unitSize    uint8
}

var fieldGuides [server.FieldGuideCount]fieldGuideEntry

func fieldGuideCageImage_427430(id int) unsafe.Pointer {
	if id <= 0 || id >= len(fieldGuides) {
		return nil
	}
	return fieldGuides[id].cageImage
}

const fieldGuideSource = "C:\\NoxPost\\src\\common\\Magic\\ComGuide.c"

func (entry *fieldGuideEntry) setText(creature string, translate func(strman.ID, string) string) {
	entry.name = alloc.InternCString16(translate(strman.ID("creature:"+creature), fieldGuideSource))
	entry.description = alloc.InternCString16(translate(strman.ID("creature_desc:"+creature), fieldGuideSource))
}

func RefreshLocalizedFieldGuides(translate func(strman.ID, string) string) {
	for id := 1; id < len(fieldGuides); id++ {
		entry := &fieldGuides[id]
		if entry.unitSize != 0 {
			entry.setText(server.RewardFieldGuideName4F0D20(id), translate)
		}
	}
}

func loadFieldGuides(typeByID func(string) *client.ObjectType, translate func(strman.ID, string) string, loadImage func(string) *noxrender.Image) bool {
	clear(fieldGuides[:])
	for id := 1; id < len(fieldGuides); id++ {
		creature := server.RewardFieldGuideName4F0D20(id)
		typ := typeByID(creature)
		if typ == nil {
			return false
		}
		entry := &fieldGuides[id]
		entry.setText(creature, translate)
		if typ.ID() != "Bomber" {
			entry.thingType = uint32(typ.Index())
		}
		entry.cageImage = (unsafe.Pointer)(loadImage("CreatureCage" + creature).C())
		entry.bookImage = (unsafe.Pointer)(loadImage("Spellbook" + creature).C())
		switch {
		case typ.ObjSubClass&object.SubClass(object.MonsterSmall) != 0:
			entry.unitSize = 1
		case typ.ObjSubClass&object.SubClass(object.MonsterMedium) != 0:
			entry.unitSize = 2
		default:
			entry.unitSize = 4
		}
		*memmap.PtrUint8(0x5D4594, uintptr(740100+28*id)) = entry.unitSize
	}
	return true
}

func Nox_xxx_loadGuides_427070() int {
	things := &GetClient().Cli().Things
	if !loadFieldGuides(things.TypeByID, GetServer().S().Strings().GetStringInFile, Nox_xxx_gLoadImg) {
		return 0
	}
	return 1
}

func creatureGuideIDFromType(typ uint32) int32 {
	for id := 1; id < len(fieldGuides); id++ {
		if fieldGuides[id].thingType == typ {
			return int32(id)
		}
	}
	return 0
}
func fieldGuideUnitSize(id int32) int32 {
	if id > 0 && int(id) < len(fieldGuides) {
		return int32(fieldGuides[id].unitSize)
	}
	return 0
}
