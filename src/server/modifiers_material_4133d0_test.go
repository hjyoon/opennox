package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
)

func TestItemHasMaterial7Modifier4133D0(t *testing.T) {
	s := New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	material7Name := []byte("Material7\x00")
	otherName := []byte("Material6\x00")
	material7 := &ModifierEff{name: &material7Name[0], index: 7}
	other := &ModifierEff{name: &otherName[0]}
	s.Modif.effectsByCategory_611C54[1] = material7
	data := &ModifierInitData{}
	item := &Object{serverHandle: s.handle, ObjClass: object.ClassArmor, InitData: unsafe.Pointer(data)}

	data.Modifiers[1] = material7
	if !ItemHasMaterial7Modifier4133D0(item) {
		t.Fatal("Material7 in the material slot was not detected")
	}
	data.Modifiers[1] = other
	if ItemHasMaterial7Modifier4133D0(item) {
		t.Fatal("a different material was detected as Material7")
	}
	data.Modifiers[0], data.Modifiers[1] = material7, nil
	if ItemHasMaterial7Modifier4133D0(item) {
		t.Fatal("Material7 outside the material slot was detected")
	}
	item.ObjClass = object.ClassMonster
	data.Modifiers[1] = material7
	if ItemHasMaterial7Modifier4133D0(item) {
		t.Fatal("an ineligible object class was detected")
	}
	if ItemHasMaterial7Modifier4133D0(nil) {
		t.Fatal("nil item was detected")
	}
	item.ObjClass, item.InitData = object.ClassArmor, nil
	if ItemHasMaterial7Modifier4133D0(item) {
		t.Fatal("an item without Go modifier storage was detected")
	}
}
