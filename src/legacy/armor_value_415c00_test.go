package legacy

import (
	"testing"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestArmorValueWithAndWithoutModifierData415C00(t *testing.T) {
	runtime := worldPlayerRuntime40A830{
		ArmorDefinition: func(id uint16) *server.Modifier {
			if id != 0xbeef {
				return nil
			}
			return &server.Modifier{DamageCoefficientOrArmor: 6}
		},
	}
	defer pushWorldPlayerRuntime40A830(&runtime)()
	item := &server.Object{ObjClass: object.ClassArmor}
	check := func(stage string, want float64) {
		t.Helper()
		if got := itemDefendNative415C00(item); got != want {
			t.Errorf("%s: armor = %g, want %g", stage, got, want)
		}
	}
	check("missing definition", 0)
	item.TypeInd = 0xbeef
	check("missing init record", 6)
	_, size, ok := server.ObjectInitHandler("ModifierInit")
	if !ok || size == 0 {
		t.Fatal("missing modifier layout")
	}
	data, free := alloc.Malloc(size)
	defer free()
	item.InitData = data
	attributes := item.InitDataModifier()
	*attributes = server.ModifierInitData{}
	check("empty slot", 6)
	effect := &server.ModifierEff{Defend: server.ModifierEffFnc{FloatArg: 1.5}}
	attributes.Modifiers[0] = effect
	check("no defense effect", 6)
	effect.Defend.Callback = modifierDefendScalarIDs[0]
	check("armor multiplier", 9)
	attributes.Modifiers[1] = effect
	attributes.Modifiers[0] = nil
	check("material does not replace the first slot", 6)
}
