package server

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestFreeObjectClearsLocalHostBinding_4E38A0(t *testing.T) {
	for _, tc := range []struct {
		name     string
		detached bool
	}{
		{"bound player", false},
		{"unit detached on disconnect", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New(nil, nil, strman.New())
			t.Cleanup(s.Close)
			if !s.Objs.Init(2) {
				t.Fatal("allocate object slots")
			}
			playerType := &ObjectType{class: object.ClassPlayer}
			hostUnit := s.Objs.NewObject(playerType)
			peerUnit := s.Objs.NewObject(playerType)
			if hostUnit == nil || peerUnit == nil {
				t.Fatal("allocate player objects")
			}
			host := s.Players.ResetInd(HostPlayerIndex)
			host.PlayerUnit = hostUnit
			s.Players.SetHost(host, hostUnit)

			if s.Objs.FreeObject(peerUnit) != 1 || s.Players.Host() != host || s.Players.HostUnit() != hostUnit {
				t.Fatal("freeing a peer removed the local host binding")
			}
			if tc.detached {
				host.PlayerUnit = nil // The disconnect path schedules the object for deferred release.
			}
			hostNetCode := hostUnit.NetCode
			if s.Objs.FreeObject(hostUnit) != 0 || hostUnit.NetCode != hostNetCode {
				t.Fatal("freeing the host changed allocator accounting or the reusable network code")
			}
			if s.Players.Host() != nil || s.Players.HostUnit() != nil || s.Players.IsHost(host) || host.PlayerUnit != nil {
				t.Fatal("the recycled host object is still bound to the session")
			}
			for range 2 {
				if s.Objs.NewObject(&ObjectType{}) == nil {
					t.Fatal("reuse a released object slot")
				}
			}
			if s.Players.Host() != nil || s.Players.HostUnit() != nil {
				t.Fatal("reusing the object slot revived the old host binding")
			}
		})
	}
}

func TestObjectTemplateAllocationsReleased_4E38A0(t *testing.T) {
	const mapTools = noxflags.GameMapEditor | noxflags.GameMapGeneration
	previousMode := noxflags.GetGame() & mapTools
	noxflags.UnsetGame(mapTools)
	noxflags.SetGame(noxflags.GameMapGeneration)
	t.Cleanup(func() {
		noxflags.UnsetGame(mapTools)
		noxflags.SetGame(previousMode)
	})

	s := New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	if !s.Objs.Init(1) {
		t.Fatal("allocate object slot")
	}
	t.Cleanup(s.Objs.FreeObjects)
	health := HealthData{Cur: 19, Max: 21, Baseline: 17}
	callbackData := []byte{1, 3, 5, 7, 9}
	template := &ObjectType{
		Weight: 1, health: &health,
		InitData: unsafe.Pointer(&callbackData[0]), InitDataSize: uintptr(len(callbackData)),
		CollideData: unsafe.Pointer(&callbackData[0]), CollideDataSize: uintptr(len(callbackData)),
		UpdateData: unsafe.Pointer(&callbackData[0]), UpdateDataSize: uintptr(len(callbackData)),
		UseData: UseDataPtr{Ptr: unsafe.Pointer(&callbackData[0])}, UseDataSize: uintptr(len(callbackData)),
		DeathData: unsafe.Pointer(&callbackData[0]),
	}
	checkInstance := func(obj *Object) []unsafe.Pointer {
		t.Helper()
		if obj == nil {
			t.Fatal("create object")
		}
		if obj.HealthData == &health || obj.HealthData == nil || *obj.HealthData != health ||
			obj.DeathData != template.DeathData || obj.ExtendedMapData == nil {
			t.Fatalf("creation did not clone health and retain borrowed death data")
		}
		buffers := []unsafe.Pointer{obj.InitData, obj.CollideData, obj.UseData.Ptr, obj.UpdateData}
		for _, buffer := range buffers {
			if buffer == nil || buffer == template.DeathData ||
				!bytes.Equal(unsafe.Slice((*byte)(buffer), len(callbackData)), callbackData) {
				t.Fatalf("creation did not clone callback data at %p", buffer)
			}
		}
		return append(buffers, unsafe.Pointer(obj.HealthData), obj.ExtendedMapData)
	}
	checkReleased := func(buffers []unsafe.Pointer) {
		t.Helper()
		for i, buffer := range buffers {
			if alloc.TryFreePtr(buffer) {
				t.Errorf("instance buffer %d remained allocated after object release", i)
			}
		}
	}

	obj := s.Objs.NewObject(template)
	buffers := checkInstance(obj)
	netCode := obj.NetCode
	borrowed, _ := alloc.New(byte(0))
	borrowedPtr := unsafe.Pointer(borrowed)
	obj.UpdateData = borrowedPtr
	borrowedUse, _ := alloc.New([2]PotionUseData{})
	obj.UseData.Ptr = borrowedUse[1].UseDataPtr()
	s.Objs.FreeObject(obj)
	checkReleased(buffers)
	if !alloc.TryFreePtr(borrowedPtr) {
		t.Error("releasing the object also released its borrowed update record")
	}
	if !alloc.TryFreePtr(unsafe.Pointer(borrowedUse)) {
		t.Error("releasing the object also released its borrowed use record")
	}

	reused := s.Objs.NewObject(template)
	if reused != obj || reused.NetCode != netCode {
		t.Fatal("reused object slot lost its net code")
	}
	buffers = checkInstance(reused)
	s.Objs.FreeObjects()
	checkReleased(buffers)
}

func TestObjectUseDataReplacementReleasesOwnedRecords(t *testing.T) {
	s := New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	if !s.Objs.Init(1) {
		t.Fatal("allocate object slot")
	}
	template := &PotionUseData{Value: 10}
	obj := s.Objs.NewObject(&ObjectType{
		UseData:     UseDataPtr{Ptr: template.UseDataPtr()},
		UseDataSize: unsafe.Sizeof(*template),
	})
	if obj == nil {
		t.Fatal("create object with a use data template")
	}
	clone := obj.UseData.Ptr
	borrowed, _ := alloc.New(PotionUseData{})
	obj.UseData.Ptr = borrowed.UseDataPtr()

	replacement, _ := alloc.New(PotionUseData{})
	*replacement = PotionUseData{Value: 25}
	obj.SetUse(nil, replacement)
	if obj.UseDataPotion() != replacement || obj.UseDataPotion().Value != 25 {
		t.Fatal("replacement is absent from the live object")
	}
	if alloc.TryFreePtr(clone) {
		t.Error("replacing the use record left the original clone allocated")
	}
	if !alloc.TryFreePtr(borrowed.UseDataPtr()) {
		t.Error("replacing the use record released borrowed data")
	}
	obj.SetUse(nil, replacement)
	obj.SetUse(nil, nil)
	if obj.UseData.Ptr != nil || alloc.TryFreePtr(replacement.UseDataPtr()) {
		t.Error("clearing the use record left a live pointer or allocation")
	}

	final, _ := alloc.New(PotionUseData{})
	obj.SetUse(nil, final)
	s.Objs.FreeObjects()
	if alloc.TryFreePtr(final.UseDataPtr()) {
		t.Error("closing the pool left the transferred use record allocated")
	}
}

func TestObjectConstructionReturnsSlotForIncompleteTemplate_4E3470(t *testing.T) {
	s := New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	if !s.Objs.Init(1) {
		t.Fatal("allocate object slot")
	}
	s.Objs.SetLastObjectScriptID(13)
	short, free := alloc.New(uint32(0))
	t.Cleanup(free)
	for _, incomplete := range []*ObjectType{
		{health: &HealthData{Cur: 3}, InitDataSize: 8},
		{InitData: unsafe.Pointer(short), InitDataSize: 8},
		{UpdateData: unsafe.Pointer(short), UpdateDataSize: 8},
	} {
		if got := s.Objs.NewObject(incomplete); got != nil {
			t.Fatalf("created object from incomplete template: %v", got)
		}
	}
	if s.Objs.Alive != 0 || s.Objs.Created != 0 || s.Objs.LastObjectScriptID() != 13 {
		t.Fatal("failed creation changed the live count or next script ID")
	}
	obj := s.Objs.NewObject(&ObjectType{Weight: 0xff})
	if obj == nil || obj.NetCode != 1 || s.Objs.Alive != 1 {
		t.Fatal("failed creation did not return the original slot")
	}
}
