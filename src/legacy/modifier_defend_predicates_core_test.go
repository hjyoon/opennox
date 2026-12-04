package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

func TestStockModifierDefendGoDispatch(t *testing.T) {
	var effect server.ModifierEff
	effect.DefendCollide.Callback = InversionEffectPointer4E03D0()
	data := &server.ModifierInitData{Modifiers: [4]*server.ModifierEff{2: &effect}}
	item := &server.Object{ObjClass: object.Class(0x1000), ObjFlags: object.Flags(0x100), InitData: unsafe.Pointer(data)}
	root := &server.Object{InvFirstItem: item}
	target := new(server.Object)
	for _, strength := range []int32{-1, 0, 1, 0x7fffffff} {
		effect.DefendCollide.IntArg = strength
		want := int32(0)
		if strength >= 1 {
			want = 1
		}
		if got := inversionInventoryCore4FA4F0(unsafe.Pointer(root), unsafe.Pointer(target)); got != want {
			t.Fatalf("inversion strength %d returned %d, want %d", strength, got, want)
		}
		effect.DefendCollide.Callback = modifierPredicatesCallback4E03D0(1)
		if got := modifierGripScanNative4E03F0(0, 0, unsafe.Pointer(item), 33); got != want {
			t.Fatalf("grip scan strength %d returned %d, want %d", strength, got, want)
		}
		effect.DefendCollide.Callback = InversionEffectPointer4E03D0()
	}
}
