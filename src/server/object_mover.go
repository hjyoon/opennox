package server

import "unsafe"

// MoverUpdateData is GAME.EXE's fixed-width 36-byte MoverUpdate record.
// Native builds retain the transient waypoint and target pointers in ObjectExt.
// The PE32 slots stay at their original offsets next to the serialized fields.
type MoverUpdateData struct {
	MovementState                  uint8   // PE32 +0x00. GAME.EXE 0054F7BF loads the movement state for dispatch.
	_                              [3]byte // PE32 +0x01.
	SpeedUnitsBits                 float32 // PE32 +0x04. GAME.EXE 0054F7FD reads the raw bits as a signed dword before scaling.
	StartWaypointIndex             int32   // PE32 +0x08. GAME.EXE 005124E3 sets the first destination for a new route.
	DestinationWaypointPointerPE32 uint32  // PE32 +0x0C. GAME.EXE 0054F8B2 advances the destination pointer.
	DestinationWaypointIndex       uint32  // PE32 +0x10. GAME.EXE 004F580C loads this index from the saved record.
	PreviousWaypointPointerPE32    uint32  // PE32 +0x14. GAME.EXE 0054F8AC stores the waypoint just reached.
	PreviousWaypointIndex          uint32  // PE32 +0x18. GAME.EXE 004F5817 loads this index from the saved record.
	TargetObjectPointerPE32        uint32  // PE32 +0x1C. GAME.EXE 0054F76E caches the object moved by the controller.
	TargetExtent                   uint32  // PE32 +0x20. GAME.EXE 0054F753 reads the extent used to resolve the target.
}

var (
	_ = [1]struct{}{}[36-unsafe.Sizeof(MoverUpdateData{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(MoverUpdateData{}.MovementState)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(MoverUpdateData{}.SpeedUnitsBits)]
	_ = [1]struct{}{}[8-unsafe.Offsetof(MoverUpdateData{}.StartWaypointIndex)]
	_ = [1]struct{}{}[12-unsafe.Offsetof(MoverUpdateData{}.DestinationWaypointPointerPE32)]
	_ = [1]struct{}{}[16-unsafe.Offsetof(MoverUpdateData{}.DestinationWaypointIndex)]
	_ = [1]struct{}{}[20-unsafe.Offsetof(MoverUpdateData{}.PreviousWaypointPointerPE32)]
	_ = [1]struct{}{}[24-unsafe.Offsetof(MoverUpdateData{}.PreviousWaypointIndex)]
	_ = [1]struct{}{}[28-unsafe.Offsetof(MoverUpdateData{}.TargetObjectPointerPE32)]
	_ = [1]struct{}{}[32-unsafe.Offsetof(MoverUpdateData{}.TargetExtent)]
)

func (obj *Object) UpdateDataMover() *MoverUpdateData {
	return (*MoverUpdateData)(obj.UpdateData)
}

func moverWaypointPE32Slot(data *MoverUpdateData, slot int) *uint32 {
	switch slot {
	case 3:
		return &data.DestinationWaypointPointerPE32
	case 5:
		return &data.PreviousWaypointPointerPE32
	default:
		panic("Mover waypoint slot must be 3 or 5")
	}
}

// MoverWaypointFor returns the native waypoint associated with the exact
// update-data pointer cached by the caller. On original-width builds it also
// accepts a pointer left in the PE32 slot by an unported legacy caller.
func (obj *Object) MoverWaypointFor(data *MoverUpdateData, slot int) *Waypoint {
	if data == nil {
		return nil
	}
	pe32 := *moverWaypointPE32Slot(data, slot)
	if obj != nil && obj.serverHandle != 0 {
		ext := obj.GetExt()
		if ext.moverUpdateData == data {
			var waypoint *Waypoint
			switch slot {
			case 3:
				waypoint = ext.moverDestinationWaypoint
			case 5:
				waypoint = ext.moverPreviousWaypoint
			}
			if waypoint != nil || pe32 == 0 {
				return waypoint
			}
		}
	}
	return moverWaypointFromPE32(pe32)
}

// SetMoverWaypointFor associates a native waypoint with an exact update-data
// pointer and keeps the original PE32 pointer slot zero.
func (obj *Object) SetMoverWaypointFor(data *MoverUpdateData, slot int, waypoint *Waypoint) {
	if data == nil {
		return
	}
	*moverWaypointPE32Slot(data, slot) = 0
	if obj == nil || obj.serverHandle == 0 {
		return
	}
	ext := obj.SetExt()
	if ext.moverUpdateData != data {
		ext.moverUpdateData = data
		ext.moverDestinationWaypoint = nil
		ext.moverPreviousWaypoint = nil
		ext.moverTarget = nil
	}
	switch slot {
	case 3:
		ext.moverDestinationWaypoint = waypoint
	case 5:
		ext.moverPreviousWaypoint = waypoint
	}
}

// MoverTargetFor returns the native target associated with the exact update
// data pointer. TargetObjectPointerPE32 remains the fixed-width compatibility slot.
func (obj *Object) MoverTargetFor(data *MoverUpdateData) *Object {
	if data == nil {
		return nil
	}
	if obj != nil && obj.serverHandle != 0 {
		ext := obj.GetExt()
		if ext.moverUpdateData == data {
			if ext.moverTarget != nil || data.TargetObjectPointerPE32 == 0 {
				return ext.moverTarget
			}
		}
	}
	return moverObjectFromPE32(data.TargetObjectPointerPE32)
}

// SetMoverTargetFor associates a native target with an exact update-data
// pointer and keeps the original PE32 pointer slot zero.
func (obj *Object) SetMoverTargetFor(data *MoverUpdateData, target *Object) {
	if data != nil {
		data.TargetObjectPointerPE32 = 0
	}
	if obj == nil || data == nil || obj.serverHandle == 0 {
		return
	}
	ext := obj.SetExt()
	if ext.moverUpdateData != data {
		ext.moverUpdateData = data
		ext.moverDestinationWaypoint = nil
		ext.moverPreviousWaypoint = nil
	}
	ext.moverTarget = target
}

func (obj *Object) MoverTarget() *Object {
	if obj == nil {
		return nil
	}
	return obj.MoverTargetFor(obj.UpdateDataMover())
}

func (obj *Object) SetMoverTarget(target *Object) {
	if obj == nil {
		return
	}
	obj.SetMoverTargetFor(obj.UpdateDataMover(), target)
}
