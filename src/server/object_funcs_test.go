package server

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestObjectCreateHandlerReturnsExactRegistration(t *testing.T) {
	const name = "ObjectCreateHandlerTest"
	if _, ok := createFuncs[name]; ok {
		t.Fatalf("test create handler %q is already registered", name)
	}
	var storage byte
	want := unsafe.Pointer(&storage)
	createFuncs[name] = want
	t.Cleanup(func() { delete(createFuncs, name) })

	got, ok := ObjectCreateHandler(name)
	if !ok || got != want {
		t.Fatalf("ObjectCreateHandler(%q) = %p/%t, want %p/true", name, got, ok, want)
	}
	if got, ok := ObjectCreateHandler(name + "Missing"); ok || got != nil {
		t.Fatalf("missing ObjectCreateHandler = %p/%t, want nil/false", got, ok)
	}
}

func TestObjectPickupHandlerReturnsExactRegistration(t *testing.T) {
	const name = "ObjectPickupHandlerTest"
	if _, ok := pickupFuncs[name]; ok {
		t.Fatalf("test pickup handler %q is already registered", name)
	}
	var storage byte
	want := unsafe.Pointer(&storage)
	pickupFuncs[name] = want
	t.Cleanup(func() { delete(pickupFuncs, name) })

	got, ok := ObjectPickupHandler(name)
	if !ok || got.Ptr != want {
		t.Fatalf("ObjectPickupHandler(%q) = %p/%t, want %p/true", name, got.Ptr, ok, want)
	}
	if got, ok := ObjectPickupHandler(name + "Missing"); ok || got.Ptr != nil {
		t.Fatalf("missing ObjectPickupHandler = %p/%t, want nil/false", got.Ptr, ok)
	}
}

func TestObjectUpdateHandlerReturnsExactRegistration(t *testing.T) {
	const name = "ObjectUpdateHandlerTest"
	if _, ok := updateFuncs[name]; ok {
		t.Fatalf("test update handler %q is already registered", name)
	}
	var storage byte
	wantPtr := unsafe.Pointer(&storage)
	wantSize := uintptr(4)
	updateFuncs[name] = objectDefFunc{Func: wantPtr, DataSize: wantSize}
	t.Cleanup(func() { delete(updateFuncs, name) })

	gotPtr, gotSize, ok := ObjectUpdateHandler(name)
	if !ok || gotPtr != wantPtr || gotSize != wantSize {
		t.Fatalf("ObjectUpdateHandler(%q) = %p/%d/%t, want %p/%d/true", name, gotPtr, gotSize, ok, wantPtr, wantSize)
	}
	if gotPtr, gotSize, ok := ObjectUpdateHandler(name + "Missing"); ok || gotPtr != nil || gotSize != 0 {
		t.Fatalf("missing ObjectUpdateHandler = %p/%d/%t, want nil/0/false", gotPtr, gotSize, ok)
	}
}

func TestCheckMapObjectUpdateBindingsUsesLiveCallbacks(t *testing.T) {
	const name = "MapUnboundUpdateFixture"
	unbound := unsafe.Pointer(new(byte))
	RegisterObjectUpdate(name, unbound, 0)
	t.Cleanup(func() { delete(updateFuncs, name) })
	updateData, free := alloc.New(uint32(0))
	t.Cleanup(free)

	var s Server
	for _, tc := range []struct {
		name string
		head **Object
	}{
		{"world", &s.Objs.List},
		{"pending", &s.Objs.Pending},
		{"missile", &s.Objs.MissileList},
	} {
		t.Run(tc.name, func(t *testing.T) {
			obj := &Object{Update: unbound, ObjFlags: object.FlagDestroyed, TypeInd: 12, ScriptIDVal: 44}
			*tc.head = &Object{
				Update:     updateFuncs["HomingProjectileUpdate"].Func,
				UpdateData: unsafe.Pointer(updateData),
				ObjNext:    obj,
			}
			t.Cleanup(func() { *tc.head = nil })
			if err := s.CheckMapObjectUpdateBindings(); err != nil {
				t.Fatalf("bound and destroyed objects: %v", err)
			}

			obj.ObjFlags = 0
			err := s.CheckMapObjectUpdateBindings()
			if objUpdate.HasFallback() {
				if err != nil {
					t.Fatalf("object with a foreign update fallback: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), `object type 12 (script ID 44): update "MapUnboundUpdateFixture" has no native Go binding`) {
				t.Fatalf("active object with an unbound native update: %v", err)
			}
		})
	}
}

func TestCheckMapObjectUpdateBindingsChecksLiveDataSize(t *testing.T) {
	const name = "HomingProjectileUpdate"
	callback := updateFuncs[name].Func
	full, freeFull := alloc.New(uint32(0))
	t.Cleanup(freeFull)
	short, freeShort := alloc.New(uint16(0))
	t.Cleanup(freeShort)

	var s Server
	obj := &Object{Update: callback, UpdateData: unsafe.Pointer(full), ScriptIDVal: 13}
	s.Objs.Pending = obj
	if err := s.CheckMapObjectUpdateBindings(); err != nil {
		t.Fatalf("valid update storage: %v", err)
	}
	obj.UpdateData = unsafe.Pointer(short)
	err := s.CheckMapObjectUpdateBindings()
	if err == nil || !strings.Contains(err.Error(), `update "HomingProjectileUpdate" requires 4 bytes of update data, has 2`) {
		t.Fatalf("short update storage: %v", err)
	}
	obj.UpdateData = nil
	if err := s.CheckMapObjectUpdateBindings(); err == nil {
		t.Fatal("accepted a live callback with missing update data")
	}
}

func TestObjectUpdateRebindingChecksRecordType(t *testing.T) {
	const name = "TestPlayerUpdateRecord"
	var player, observer, monster byte
	playerCallback, observerCallback, monsterCallback := unsafe.Pointer(&player), unsafe.Pointer(&observer), unsafe.Pointer(&monster)
	// A wrong record that passes the size check makes the distinction observable.
	type differentRecord [unsafe.Sizeof(PlayerUpdateData{})]byte
	RegisterObjectUpdateRecordGo[PlayerUpdateData](name, playerCallback, func(*Object) {})
	BindObjectUpdateRecordGo[PlayerUpdateData]("TestObserverUpdateRecord", observerCallback, func(*Object) {})
	BindObjectUpdateRecordGo[differentRecord]("TestDifferentUpdateRecord", monsterCallback, func(*Object) {})
	t.Cleanup(func() {
		delete(updateFuncs, name)
		delete(updateDataLayouts, playerCallback)
		delete(updateDataLayouts, observerCallback)
		delete(updateDataLayouts, monsterCallback)
	})

	s := New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	if !s.Objs.Init(1) {
		t.Fatal("allocate object slot")
	}
	var template ObjectType
	if err := template.parseUpdateCallback_536620(&things.ProcFunc{Name: name}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(template.freeUpdateData)
	unit := s.Objs.NewObject(&template)
	if unit == nil {
		t.Fatal("create unit with player record")
	}
	data := unit.UpdateData
	s.Objs.Pending = unit
	t.Cleanup(func() {
		s.Objs.Pending = nil
		s.Objs.FreeObject(unit)
	})

	unit.SetUpdate(observerCallback)
	if unit.Update != observerCallback || unit.UpdateData != data {
		t.Fatal("observer update did not retain the player record")
	}
	if err := s.CheckMapObjectUpdateBindings(); err != nil {
		t.Fatal(err)
	}
	t.Run("rebind", func(t *testing.T) {
		defer func() {
			if got := recover(); !strings.Contains(fmt.Sprint(got), "instance was created with server.PlayerUpdateData") {
				t.Fatalf("wrong update record panic = %v", got)
			}
		}()
		unit.SetUpdate(monsterCallback)
	})
	if unit.Update != observerCallback || unit.UpdateData != data {
		t.Fatal("rejected update changed the live binding")
	}

	unit.Update = monsterCallback // Raw ABI writes are checked at the map boundary.
	if err := s.CheckMapObjectUpdateBindings(); err == nil || !strings.Contains(err.Error(), "instance was created with server.PlayerUpdateData") {
		t.Fatalf("wrong update record at map load: %v", err)
	}
}

func TestObjectUseReplacementRejectsDifferentEqualSizedRecord(t *testing.T) {
	const name = "TestSpellRewardUseRecord"
	callback := unsafe.Pointer(new(byte))
	RegisterObjectUseRecordGo[SpellRewardUseData](name, callback, func(*Object, *Object) bool { return true })
	t.Cleanup(func() {
		delete(useFuncs, name)
		delete(useRecordsByCallback, callback)
	})
	if useFuncs[name] != useRecordsByCallback[callback] {
		t.Fatal("archive parsing and live replacement use different definitions")
	}
	spell, _ := alloc.New(SpellRewardUseData{})
	ability, freeAbility := alloc.New(AbilityRewardUseData{})
	t.Cleanup(freeAbility)
	var item Object
	item.SetUse(callback, spell)
	t.Cleanup(func() { item.SetUse(nil, nil) })

	t.Run("replace", func(t *testing.T) {
		defer func() {
			if got := recover(); !strings.Contains(fmt.Sprint(got), "requires *server.SpellRewardUseData, got *server.AbilityRewardUseData") {
				t.Fatalf("wrong use record panic = %v", got)
			}
		}()
		item.SetUse(callback, ability)
	})
	if item.Use.Ptr != callback || item.UseDataSpellReward() != spell {
		t.Fatal("rejected use record changed the live binding")
	}
	if _, ok := alloc.AllocationSize(spell.UseDataPtr()); !ok {
		t.Fatal("rejected replacement released the current use record")
	}
}

func TestUseArchiveSeparatesBowAndAmmoRecords_5363F0(t *testing.T) {
	var definition ObjectType
	t.Cleanup(func() { definition.UseData.Free() })
	if err := definition.parseUseCallback_5363F0(&things.ProcFunc{Name: "BowUse"}); err != nil {
		t.Fatal(err)
	}
	if definition.Use.Ptr != nil || definition.UseDataSize != 1 || definition.UseData.AsBow() == nil {
		t.Fatal("BowUse should allocate only the reload byte and leave the callback empty")
	}
	definition.UseData.AsBow().ReloadCount = 2
	if err := definition.parseUseCallback_5363F0(&things.ProcFunc{Name: "AmmoUse"}); err != nil {
		t.Fatal(err)
	}
	ammo := definition.UseData.AsAmmo()
	if definition.Use.Ptr != nil || definition.UseDataSize != 3 || ammo == nil || *ammo != (AmmoUseData{}) {
		t.Fatal("AmmoUse should allocate its own three initialized bytes and leave the callback empty")
	}
}

func TestObjectInitDispatchPreservesNativePointer(t *testing.T) {
	const name = "ObjectInitDispatchTest"
	if _, ok := initFuncs[name]; ok {
		t.Fatalf("test init handler %q is already registered", name)
	}
	callback := unsafe.Pointer(new(byte))
	wantSize := uintptr(12)
	var got *Object
	RegisterObjectInitGo(name, callback, func(obj *Object) {
		got = obj
	}, wantSize)
	t.Cleanup(func() { delete(initFuncs, name) })

	gotCallback, gotSize, ok := ObjectInitHandler(name)
	if !ok || gotCallback != callback || gotSize != wantSize {
		t.Fatalf("ObjectInitHandler(%q) = %p/%d/%t, want %p/%d/true",
			name, gotCallback, gotSize, ok, callback, wantSize)
	}

	owner := new(Object)
	obj := &Object{ObjOwner: owner, Init: callback}
	obj.CallInit()
	if got != obj || got.ObjOwner != owner {
		t.Fatalf("init object = %p owner %p, want %p owner %p", got, got.ObjOwner, obj, owner)
	}
	got = nil
	playerRespawnItemServerDeps4EF750(new(Server), PlayerRespawnItemRuntime4EF750{}).callInit(callback, obj, 0)
	if got != obj {
		t.Fatalf("respawn initializer got %p, want %p", got, obj)
	}

	CallObjectInit(nil, obj)
	if gotCallback, gotSize, ok := ObjectInitHandler(name + "Missing"); ok || gotCallback != nil || gotSize != 0 {
		t.Fatalf("missing ObjectInitHandler = %p/%d/%t, want nil/0/false", gotCallback, gotSize, ok)
	}
}

func TestObjectCollideDispatchPreservesNativePointers(t *testing.T) {
	const name = "ObjectCollideDispatchTest"
	if _, ok := collideFuncs[name]; ok {
		t.Fatalf("test collide handler %q is already registered", name)
	}
	callback := unsafe.Pointer(new(byte))
	wantSize := uintptr(24)
	var gotObject, gotOther *Object
	var gotCollision unsafe.Pointer
	RegisterObjectCollideGo(name, callback, func(obj, other *Object, collision unsafe.Pointer) {
		gotObject = obj
		gotOther = other
		gotCollision = collision
	}, wantSize)
	t.Cleanup(func() { delete(collideFuncs, name) })

	gotCallback, gotSize, ok := ObjectCollideHandler(name)
	if !ok || gotCallback != callback || gotSize != wantSize {
		t.Fatalf("ObjectCollideHandler(%q) = %p/%d/%t, want %p/%d/true",
			name, gotCallback, gotSize, ok, callback, wantSize)
	}

	owner := new(Object)
	obj := &Object{ObjOwner: owner, Collide: callback}
	other := new(Object)
	collision := new(byte)
	CallObjectCollide(obj.Collide, obj, other, unsafe.Pointer(collision))
	if gotObject != obj || gotOther != other || gotCollision != unsafe.Pointer(collision) {
		t.Fatalf("collide args = (%p, %p, %p), want (%p, %p, %p)",
			gotObject, gotOther, gotCollision, obj, other, collision)
	}
	if gotObject.ObjOwner != owner {
		t.Fatalf("object owner = %p, want %p", gotObject.ObjOwner, owner)
	}

	CallObjectCollide(nil, obj, other, unsafe.Pointer(collision))
}

func TestCObjectUpdateTraceIdentifiesRegisteredHandler(t *testing.T) {
	const name = "ObjectUpdateTraceTest"
	var storage byte
	ptr := unsafe.Pointer(&storage)
	updateFuncs[name] = objectDefFunc{Func: ptr}
	t.Cleanup(func() { delete(updateFuncs, name) })
	if got := objectUpdateName(ptr); got != name {
		t.Fatalf("objectUpdateName(%p) = %q, want %q", ptr, got, name)
	}
	var updateData byte
	obj := &Object{TypeInd: 7, Extent: 42, UpdateData: unsafe.Pointer(&updateData)}
	var buf bytes.Buffer
	writeCObjectUpdateTrace(&buf, name, ptr, obj)
	want := fmt.Sprintf("NOX_C_UPDATE name=%q callback=%p object=%p data=%p type=7 extent=42\n",
		name, ptr, obj, obj.UpdateData)
	if got := buf.String(); got != want {
		t.Fatalf("C update trace = %q, want %q", got, want)
	}
}

func TestObjectDeathHandlerReturnsExactRegistration(t *testing.T) {
	const name = "ObjectDeathHandlerTest"
	if _, ok := deathFuncs[name]; ok {
		t.Fatalf("test death handler %q is already registered", name)
	}
	var storage byte
	wantPtr := unsafe.Pointer(&storage)
	wantSize := uintptr(132)
	deathFuncs[name] = objectDefFunc{Func: wantPtr, DataSize: wantSize}
	t.Cleanup(func() { delete(deathFuncs, name) })

	gotPtr, gotSize, ok := ObjectDeathHandler(name)
	if !ok || gotPtr != wantPtr || gotSize != wantSize {
		t.Fatalf("ObjectDeathHandler(%q) = %p/%d/%t, want %p/%d/true", name, gotPtr, gotSize, ok, wantPtr, wantSize)
	}
	if gotPtr, gotSize, ok := ObjectDeathHandler(name + "Missing"); ok || gotPtr != nil || gotSize != 0 {
		t.Fatalf("missing ObjectDeathHandler = %p/%d/%t, want nil/0/false", gotPtr, gotSize, ok)
	}
}
