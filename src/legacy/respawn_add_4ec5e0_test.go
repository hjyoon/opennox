package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestNoxXxxRespawnAdd4EC5E0NativeRecord(t *testing.T) {
	handles.InitHigh()
	t.Cleanup(handles.Release)

	oldAllow := loadItemRespawnRegistration_4EC5E0()
	oldAllocator := respawnAllocatorLoad4ECA60()
	oldHead := loadItemRespawnHead_7532AC()
	oldWeaponFlags := objectNPCWeaponEquipFlags

	class := alloc.NewClassHigh("RespawnAdd4EC5E0Test", unsafe.Sizeof(respawnRecord4EC5E0{}), 3)
	defer func() {
		storeItemRespawnHead_7532AC(oldHead)
		respawnAllocatorStore4ECA60(oldAllocator)
		storeItemRespawnRegistration_4EC5E0(oldAllow)
		objectNPCWeaponEquipFlags = oldWeaponFlags
		class.Free()
	}()

	obj, freeObj := alloc.NewHigh(server.Object{})
	defer freeObj()
	modifier, freeModifier := alloc.NewHigh(server.ModifierEff{})
	defer freeModifier()
	attrs, freeAttrs := alloc.NewHigh(server.ModifierInitData{})
	defer freeAttrs()
	useData, freeUseData := alloc.NewHigh([2]uint8{})
	defer freeUseData()

	attrs.Modifiers[0] = modifier
	attrs.TrailingWord = 0x89abcdef
	useData[0] = 0x34
	useData[1] = 0x56
	obj.TypeInd = 0xfedc
	obj.ObjClass = 0x01001000
	obj.WorldPosition.X = math.Float32frombits(0x7fa54321)
	obj.WorldPosition.Y = math.Float32frombits(0x80000000)
	obj.FacingDirection = server.Dir16(0xf123)
	obj.InitData = unsafe.Pointer(attrs)
	obj.UseData.Ptr = unsafe.Pointer(useData)

	previous := (*respawnRecord4EC5E0)(class.NewObject())
	previous.TypeInd = 0x12345678
	storeItemRespawnRegistration_4EC5E0(1)
	respawnAllocatorStore4ECA60(class.UPtr())
	storeItemRespawnHead_7532AC(previous)

	weaponCalls := 0
	objectNPCWeaponEquipFlags = func(got *server.Object) uint32 {
		weaponCalls++
		if got != obj {
			t.Fatalf("weapon object = %p, want %p", got, obj)
		}
		return 0xffff0082
	}

	Nox_xxx_respawnAdd_4EC5E0(obj)

	rec := loadItemRespawnHead_7532AC()
	if rec == nil || rec == previous {
		t.Fatalf("new head = %p, previous = %p", rec, previous)
	}
	if weaponCalls != 1 {
		t.Fatalf("weapon calls = %d, want 1", weaponCalls)
	}
	if rec.TypeInd != uint32(obj.TypeInd) || rec.Object != obj {
		t.Fatalf("record identity = (%#x, %p), want (%#x, %p)", rec.TypeInd, rec.Object, obj.TypeInd, obj)
	}
	if got := math.Float32bits(rec.X); got != 0x7fa54321 {
		t.Fatalf("x bits = %#x, want %#x", got, uint32(0x7fa54321))
	}
	if got := math.Float32bits(rec.Y); got != 0x80000000 {
		t.Fatalf("y bits = %#x, want %#x", got, uint32(0x80000000))
	}
	if rec.Direction != uint16(obj.FacingDirection) {
		t.Fatalf("direction = %#x, want %#x", rec.Direction, obj.FacingDirection)
	}
	if rec.Reserved18 != 0 || rec.RespawnAt != 0 || rec.Pending != 0 || rec.Reserved50 != 0 {
		t.Fatalf("zero fields = (%#x, %#x, %#x, %#x)", rec.Reserved18, rec.RespawnAt, rec.Pending, rec.Reserved50)
	}
	if rec.Attrs.Modifiers != attrs.Modifiers || rec.Attrs.TrailingWord != attrs.TrailingWord {
		t.Fatalf("attrs = %#v/%#x, want %#v/%#x", rec.Attrs.Modifiers, rec.Attrs.TrailingWord, attrs.Modifiers, attrs.TrailingWord)
	}
	if rec.RemainingAmmoCharges != useData[1] || rec.AmmoCapacityOrReloadCount != useData[0] {
		t.Fatalf("charges = (%#x, %#x), want (%#x, %#x)", rec.RemainingAmmoCharges, rec.AmmoCapacityOrReloadCount, useData[1], useData[0])
	}
	if rec.Prev != nil || rec.Next != previous || previous.Prev != rec {
		t.Fatalf("links = prev:%p next:%p previous.prev:%p", rec.Prev, rec.Next, previous.Prev)
	}
}
