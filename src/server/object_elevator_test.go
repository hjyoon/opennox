package server

import (
	"sync/atomic"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func newElevatorStateServer(t *testing.T) *Server {
	t.Helper()
	handle := atomic.AddUintptr(&serverLast, 1)
	s := &Server{handle: handle}
	s.Objs.init(handle)
	servers.Store(handle, s)
	t.Cleanup(func() { servers.Delete(handle) })
	return s
}

func TestElevatorUpdateDataLayoutAndNativeLinkIdentity(t *testing.T) {
	if got := unsafe.Sizeof(ElevatorUpdateData{}); got != 20 {
		t.Fatalf("Elevator update-data size = %d, want 20", got)
	}
	if got := unsafe.Offsetof(ElevatorUpdateData{}.ShaftPointerPE32); got != 4 {
		t.Fatalf("Elevator Field_1 offset = %d, want 4", got)
	}
	if got := unsafe.Offsetof(ElevatorUpdateData{}.ShaftExtent); got != 8 {
		t.Fatalf("Elevator Field_2 offset = %d, want 8", got)
	}
	if got := unsafe.Offsetof(ElevatorUpdateData{}.MovementState); got != 12 {
		t.Fatalf("Elevator Field_3 offset = %d, want 12", got)
	}
	if got := unsafe.Offsetof(ElevatorUpdateData{}.PlatformHeight); got != 16 {
		t.Fatalf("Elevator Field_4 offset = %d, want 16", got)
	}
	if got := unsafe.Sizeof(ElevatorShaftUpdateData{}); got != 16 {
		t.Fatalf("Elevator shaft update-data size = %d, want 16", got)
	}
	if got := unsafe.Offsetof(ElevatorShaftUpdateData{}.ElevatorPointerPE32); got != 4 {
		t.Fatalf("Elevator shaft Field_1 offset = %d, want 4", got)
	}
	if got := unsafe.Offsetof(ElevatorShaftUpdateData{}.ElevatorExtent); got != 8 {
		t.Fatalf("Elevator shaft Field_2 offset = %d, want 8", got)
	}
	if got := unsafe.Offsetof(ElevatorShaftUpdateData{}.PreviousElevatorState); got != 12 {
		t.Fatalf("Elevator shaft Field_3 offset = %d, want 12", got)
	}

	s := newElevatorStateServer(t)
	entryData := &ElevatorUpdateData{
		Reserved00:       0x01020304,
		ShaftPointerPE32: 0xffffffff,
		ShaftExtent:      0x11223344,
		MovementState:    3,
		PlatformHeight:   0x55667788,
	}
	liveData := &ElevatorUpdateData{
		Reserved00:       0x11121314,
		ShaftPointerPE32: 0xeeeeeeee,
		ShaftExtent:      0x99aabbcc,
		MovementState:    1,
		PlatformHeight:   0xddeeff00,
	}
	obj := &Object{UpdateData: unsafe.Pointer(entryData), serverHandle: s.handle}
	target := &Object{serverHandle: s.handle}

	obj.SetElevatorLinkFor(unsafe.Pointer(entryData), target)
	if entryData.ShaftPointerPE32 != 0 || entryData.Reserved00 != 0x01020304 ||
		entryData.ShaftExtent != 0x11223344 || entryData.MovementState != 3 ||
		entryData.PlatformHeight != 0x55667788 {
		t.Fatalf("entry data changed outside PE32 slot: %+v", *entryData)
	}
	if got := obj.ElevatorLinkFor(unsafe.Pointer(entryData)); got != target {
		t.Fatalf("entry link = %p, want %p", got, target)
	}

	obj.UpdateData = unsafe.Pointer(liveData)
	if got := obj.ElevatorLink(); got != nil {
		t.Fatalf("replacement-data link = %p, want nil", got)
	}
	if got := obj.ElevatorLinkFor(unsafe.Pointer(entryData)); got != target {
		t.Fatalf("cached-data link = %p, want %p", got, target)
	}
	obj.SetElevatorLinkFor(unsafe.Pointer(liveData), nil)
	if liveData.ShaftPointerPE32 != 0 || liveData.ShaftExtent != 0x99aabbcc {
		t.Fatalf("live PE32/extent = %#x/%#x, want 0/0x99aabbcc",
			liveData.ShaftPointerPE32, liveData.ShaftExtent)
	}
	if got := obj.ElevatorLinkFor(unsafe.Pointer(entryData)); got != nil {
		t.Fatalf("stale-data link = %p, want nil", got)
	}

	standaloneData := &ElevatorShaftUpdateData{ElevatorPointerPE32: 0xabcdef01, ElevatorExtent: 7}
	standalone := &Object{UpdateData: unsafe.Pointer(standaloneData)}
	standalone.SetElevatorLink(target)
	if standaloneData.ElevatorPointerPE32 != 0 || standaloneData.ElevatorExtent != 7 || standalone.ElevatorLink() != nil {
		t.Fatalf("standalone PE32/extent/link = %#x/%d/%p, want 0/7/nil",
			standaloneData.ElevatorPointerPE32, standaloneData.ElevatorExtent, standalone.ElevatorLink())
	}
}

func TestAttachPendingElevatorKeepsPE32SlotsBesideReciprocalNativeLinks(t *testing.T) {
	s := newElevatorStateServer(t)
	const shaftExtent = uint32(0xf1234567)
	elevatorData := &ElevatorUpdateData{
		Reserved00:       0x01020304,
		ShaftPointerPE32: 0xffffffff,
		ShaftExtent:      shaftExtent,
		MovementState:    1,
		PlatformHeight:   0x55667788,
	}
	shaftData := &ElevatorShaftUpdateData{
		Reserved00:            0x11121314,
		ElevatorPointerPE32:   0xeeeeeeee,
		ElevatorExtent:        0x99aabbcc,
		PreviousElevatorState: 3,
	}
	shaft := &Object{
		ObjClass:     object.ClassElevatorShaft,
		Extent:       shaftExtent,
		UpdateData:   unsafe.Pointer(shaftData),
		serverHandle: s.handle,
	}
	distractor := &Object{
		Extent:       shaftExtent,
		ObjNext:      shaft,
		serverHandle: s.handle,
	}
	elevator := &Object{
		ObjClass:     object.ClassElevator,
		UpdateData:   unsafe.Pointer(elevatorData),
		ObjNext:      distractor,
		serverHandle: s.handle,
	}
	s.Objs.Pending = elevator

	s.AttachPending()

	if got := elevator.ElevatorLink(); got != shaft {
		t.Fatalf("elevator link = %p, want shaft %p", got, shaft)
	}
	if got := shaft.ElevatorLink(); got != elevator {
		t.Fatalf("shaft link = %p, want elevator %p", got, elevator)
	}
	if elevatorData.ShaftPointerPE32 != 0 || elevatorData.ShaftExtent != shaftExtent {
		t.Fatalf("elevator PE32/extent = %#x/%#x, want 0/%#x",
			elevatorData.ShaftPointerPE32, elevatorData.ShaftExtent, shaftExtent)
	}
	if shaftData.ElevatorPointerPE32 != 0 || shaftData.ElevatorExtent != 0x99aabbcc {
		t.Fatalf("shaft PE32/field2 = %#x/%#x, want 0/0x99aabbcc",
			shaftData.ElevatorPointerPE32, shaftData.ElevatorExtent)
	}
}

func TestAttachPendingElevatorDoesNotResolveShaftAsSource(t *testing.T) {
	s := newElevatorStateServer(t)
	const elevatorExtent = uint32(0x12345678)
	shaftData := &ElevatorShaftUpdateData{ElevatorExtent: elevatorExtent}
	elevatorData := &ElevatorUpdateData{ShaftExtent: 0x87654321}
	elevator := &Object{
		ObjClass:     object.ClassElevator,
		Extent:       elevatorExtent,
		UpdateData:   unsafe.Pointer(elevatorData),
		serverHandle: s.handle,
	}
	shaft := &Object{
		ObjClass:     object.ClassElevatorShaft,
		UpdateData:   unsafe.Pointer(shaftData),
		ObjNext:      elevator,
		serverHandle: s.handle,
	}
	s.Objs.Pending = shaft

	s.AttachPending()

	if got := shaft.ElevatorLink(); got != nil {
		t.Fatalf("shaft-source link = %p, want nil", got)
	}
	if got := elevator.ElevatorLink(); got != nil {
		t.Fatalf("unmatched elevator link = %p, want nil", got)
	}
}

func TestAIPathElevatorLinksStayNativeWidth(t *testing.T) {
	tests := []struct {
		name    string
		class   object.Class
		flag    AIMapIndexFlags
		newData func() (unsafe.Pointer, func() uint32)
	}{
		{
			name:  "elevator",
			class: object.ClassElevator,
			flag:  AIIndexElevator,
			newData: func() (unsafe.Pointer, func() uint32) {
				data := &ElevatorUpdateData{ShaftPointerPE32: 0xffffffff, ShaftExtent: 0x76543210}
				return unsafe.Pointer(data), func() uint32 { return data.ShaftPointerPE32 }
			},
		},
		{
			name:  "shaft",
			class: object.ClassElevatorShaft,
			flag:  AIIndexElevatorShaft,
			newData: func() (unsafe.Pointer, func() uint32) {
				data := &ElevatorShaftUpdateData{ElevatorPointerPE32: 0xffffffff, ElevatorExtent: 0x76543210}
				return unsafe.Pointer(data), func() uint32 { return data.ElevatorPointerPE32 }
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newElevatorStateServer(t)
			s.Map.Init()
			t.Cleanup(s.Map.Free)

			const x, y = 4, 5
			pos := types.Ptf(float32(x*23), float32(y*23))
			data, pe32Link := tc.newData()
			unit := &Object{
				ObjClass:      tc.class,
				ObjFlags:      object.FlagActive | object.FlagEnabled,
				WorldPosition: pos,
				NextPosition:  pos,
				UpdateData:    data,
				serverHandle:  s.handle,
			}
			unit.Shape.Kind = ShapeKindCircle
			unit.Shape.Circle.Radius = 1
			target := &Object{WorldPosition: types.Ptf(230, 460), serverHandle: s.handle}
			unit.SetElevatorLink(target)
			if got := pe32Link(); got != 0 {
				t.Fatalf("PE32 link slot = %#x, want 0", got)
			}
			s.Map.AddObjectToIndex(unit)

			paths := serverAIPaths{s: s}
			paths.MapIndex(x, y).Flags = tc.flag
			var out [2]uint16
			if got := paths.TraversalTargetCell_50AC20(&AIVisitNode{CellX: x, CellY: y}, &out); got != 1 {
				t.Fatalf("path link result = %d, want 1", got)
			}
			if want := [2]uint16{10, 20}; out != want {
				t.Fatalf("path destination = %v, want %v", out, want)
			}
		})
	}
}
