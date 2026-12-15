package server

import (
	"math"
	"reflect"
	"unsafe"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	extendedMapDataSize_4E375F = 2572
	extendedMapDataClasses     = object.ClassMonster | object.ClassTrigger | object.ClassHole | object.ClassMonsterGenerator
)

// objectInstanceAllocations holds storage owned by the pool instance.
// Keep the base addresses separately from fields that can be rebound.
// The type retains ownership of DeathData.
type objectInstanceAllocations struct {
	mapID        unsafe.Pointer
	health       unsafe.Pointer
	extendedMap  unsafe.Pointer
	init         unsafe.Pointer
	collide      unsafe.Pointer
	use          UseDataPtr
	update       unsafe.Pointer
	updateRecord reflect.Type
}

func (owned objectInstanceAllocations) release(obj *Object) {
	// 004E390B releases the map ID before the instance data at 004E3921.
	for _, data := range [...]unsafe.Pointer{owned.mapID, owned.health, owned.extendedMap, owned.init, owned.collide} {
		if data != nil {
			alloc.FreePtr(data)
		}
	}
	// 004E3979 releases the use record before the update record. The live
	// field can hold a borrowed pointer independently of the owned record.
	owned.use.Free()
	obj.UseData.Ptr = nil
	if owned.update != nil {
		alloc.FreePtr(owned.update)
	}
}

// allocateObjectBlock_4E3566 allocates zeroed storage for a live object.
// GAME.EXE first calls calloc for the health copy at file offset 0x0E3566.
func (s *serverObjects) allocateObjectBlock_4E3566(size uintptr) unsafe.Pointer {
	if s.highAddresses {
		data, _ := alloc.MallocHigh(size)
		return data
	}
	data, _ := alloc.Calloc(1, size)
	return data
}

// NewObject creates an instance from its registered type. GAME.EXE 004E3470,
// PE32 file offset 0x0E3470.
func (s *serverObjects) NewObject(template *ObjectType) *Object {
	if template == nil {
		return nil
	}
	obj := s.alloc.NewObject()
	if obj == nil {
		return nil
	}
	netCode := obj.NetCode
	var owned objectInstanceAllocations
	if !s.initializeObjectInstance_4E348F(obj, template, netCode, &owned) {
		owned.release(obj)
		s.alloc.FreeObjectLast(obj)
		obj.NetCode = netCode
		return nil
	}
	if s.instanceAllocations == nil {
		s.instanceAllocations = make(map[*Object]objectInstanceAllocations)
	}
	s.instanceAllocations[obj] = owned

	// 004E3794 calls Create before reading the editor flag again and
	// assigning the script ID. The counters use the class after Create.
	CallObjectCreate(template.Create, obj)
	if !noxflags.HasGame(noxflags.GameMapEditor) {
		obj.ScriptIDVal = int32(s.NextObjectScriptID())
	}
	if obj.Class().Has(object.ClassSimple) {
		s.CreatedSimple++
	} else if obj.Class().Has(object.ClassImmobile) {
		s.CreatedImmobile++
	}
	s.Created++
	s.Alive++
	s.MaxAlive = max(s.MaxAlive, s.Alive)
	return obj
}

// initializeObjectInstance_4E348F copies the registered defaults before the
// Create callback. GAME.EXE file offsets 0x0E348F through 0x0E3788.
func (s *serverObjects) initializeObjectInstance_4E348F(
	obj *Object, template *ObjectType, netCode uint32, owned *objectInstanceAllocations,
) bool {
	*obj = Object{
		TypeInd:            template.initialTypeIndex, // 004E34AC. Replaced at 004E3554.
		ObjClass:           template.Class(),
		ObjSubClass:        template.SubClass(),
		ObjFlags:           template.Flags(),
		XStatusFlags:       template.DefaultXStatusFlags,
		Material:           uint16(template.Material()),
		Experience:         template.Experience,
		Worth:              uint32(template.Worth),
		LinearDrag:         template.DefaultLinearDrag,
		Mass:               template.Mass,
		Shape:              template.Shape,
		CollisionHeightMin: template.CollisionHeightMin,
		CollisionHeightMax: template.CollisionHeightMax,
		serverHandle:       s.handle,
	}
	if !obj.Flags().Has(object.FlagNoCollide) {
		obj.UpdateColliderAtCurrentPosition_4E7290()
	}
	obj.Weight = template.Weight
	obj.CarryCapacity = uint16(template.CarryCap)
	obj.MovementSpeed = template.InitialMovementSpeed
	obj.BaseMovementSpeed = template.BaseMovementSpeed
	obj.MovementSpeedBonus = template.MovementSpeedBonus
	obj.PendingSyncMask = math.MaxUint32
	obj.TypeInd = template.ind
	if health := template.Health(); health != nil {
		owned.health = s.allocateObjectBlock_4E3566(unsafe.Sizeof(HealthData{}))
		if owned.health == nil {
			return false
		}
		obj.HealthData = (*HealthData)(owned.health)
		*obj.HealthData = *health
	}

	if !s.copyObjectCallbackBlocks_4E358D(obj, template, owned) {
		return false
	}
	obj.Pickup = template.Pickup
	obj.Drop = template.Drop
	obj.Damage = template.Damage
	obj.DamageSound = template.DamageSound
	obj.Death = template.Death
	obj.DeathData = template.DeathData
	obj.ScriptPickup.Func = -1
	obj.NetCode = netCode // 004E3732 restores the pool's code before Create.

	if noxflags.HasGame(noxflags.GameMapEditor|noxflags.GameMapGeneration) &&
		(obj.Class().HasAny(extendedMapDataClasses) || obj.Weight != 0xff ||
			(s.XFerInvLight != nil && obj.Xfer == s.XFerInvLight)) {
		owned.extendedMap = s.allocateObjectBlock_4E3566(extendedMapDataSize_4E375F)
		if owned.extendedMap == nil {
			return false
		}
		obj.ExtendedMapData = owned.extendedMap
	}
	return true
}

// GAME.EXE 004E358D, PE32 file offset 0x0E358D, starts with the INIT callback.
func (s *serverObjects) copyObjectCallbackBlocks_4E358D(obj *Object, template *ObjectType, owned *objectInstanceAllocations) bool {
	obj.Init = template.Init
	if !s.cloneObjectTypeBlock(&owned.init, template.InitData, template.InitDataSize) {
		return false
	}
	obj.InitData = owned.init
	obj.Collide = template.Collide
	if !s.cloneObjectTypeBlock(&owned.collide, template.CollideData, template.CollideDataSize) {
		return false
	}
	obj.CollideData = owned.collide
	obj.Xfer = template.Xfer
	obj.Use = template.Use
	if !s.cloneObjectTypeBlock(&owned.use.Ptr, template.UseData.Ptr, template.UseDataSize) {
		return false
	}
	obj.UseData = owned.use
	obj.Update = template.Update
	if !s.cloneObjectTypeBlock(&owned.update, template.UpdateData, template.UpdateDataSize) {
		return false
	}
	owned.updateRecord = updateDataLayouts[template.Update].record
	obj.UpdateData = owned.update
	return true
}

// cloneObjectTypeBlock implements the byte copies at 004E35C4, 004E3611,
// 004E366A and 004E36B7 for INIT, COLLIDE, USE and UPDATE data.
func (s *serverObjects) cloneObjectTypeBlock(destination *unsafe.Pointer, source unsafe.Pointer, size uintptr) bool {
	if size == 0 {
		return true
	}
	if source == nil || size > math.MaxInt {
		return false
	}
	if sizeAllocated, known := alloc.AllocationSize(source); known && sizeAllocated < size {
		return false
	}
	data := s.allocateObjectBlock_4E3566(size)
	if data == nil {
		return false
	}
	copy(unsafe.Slice((*byte)(data), size), unsafe.Slice((*byte)(source), size))
	*destination = data
	return true
}

// NewObjectByTypeInd creates the selected archive type at GAME.EXE 004E3450,
// PE32 file offset 0x0E3450.
func (s *Server) NewObjectByTypeInd(index int) *Object {
	return s.Objs.NewObject(s.Types.ByInd(index))
}

// NewObjectByTypeID resolves a name at GAME.EXE 004E3810 (PE32 file offset
// 0x0E3810) before creating the instance.
func (s *Server) NewObjectByTypeID(name string) *Object {
	return s.Objs.NewObject(s.Types.ByID(name))
}
