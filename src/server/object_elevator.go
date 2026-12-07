package server

import "unsafe"

// ElevatorUpdateData is the 20-byte PE32 record read by GAME.EXE 0053B5D0.
type ElevatorUpdateData struct {
	Reserved00       uint32  // PE32 +0x00.
	ShaftPointerPE32 uint32  // PE32 +0x04. GAME.EXE 0053B650 reads the linked shaft pointer.
	ShaftExtent      uint32  // PE32 +0x08. GAME.EXE 004F5425 transfers the linked shaft extent.
	MovementState    byte    // PE32 +0x0C. GAME.EXE 0053B5DE dispatches on this state and 005154C6 reads it for scripts.
	_                [3]byte // PE32 +0x0D.
	PlatformHeight   uint32  // PE32 +0x10. GAME.EXE 0053B6C3 increases the height during ascent.
}

// ElevatorShaftUpdateData is the 16-byte PE32 record read by GAME.EXE 0053B380.
type ElevatorShaftUpdateData struct {
	Reserved00            uint32  // PE32 +0x00.
	ElevatorPointerPE32   uint32  // PE32 +0x04. GAME.EXE 0053B38C reads the linked elevator pointer.
	ElevatorExtent        uint32  // PE32 +0x08. GAME.EXE 004F54F5 transfers the linked elevator extent.
	PreviousElevatorState byte    // PE32 +0x0C. GAME.EXE 0053B408 caches the state for the next sound check.
	_                     [3]byte // PE32 +0x0D.
}

var (
	_ = [1]struct{}{}[20-unsafe.Sizeof(ElevatorUpdateData{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(ElevatorUpdateData{}.Reserved00)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(ElevatorUpdateData{}.ShaftPointerPE32)]
	_ = [1]struct{}{}[8-unsafe.Offsetof(ElevatorUpdateData{}.ShaftExtent)]
	_ = [1]struct{}{}[12-unsafe.Offsetof(ElevatorUpdateData{}.MovementState)]
	_ = [1]struct{}{}[16-unsafe.Offsetof(ElevatorUpdateData{}.PlatformHeight)]

	_ = [1]struct{}{}[16-unsafe.Sizeof(ElevatorShaftUpdateData{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(ElevatorShaftUpdateData{}.Reserved00)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(ElevatorShaftUpdateData{}.ElevatorPointerPE32)]
	_ = [1]struct{}{}[8-unsafe.Offsetof(ElevatorShaftUpdateData{}.ElevatorExtent)]
	_ = [1]struct{}{}[12-unsafe.Offsetof(ElevatorShaftUpdateData{}.PreviousElevatorState)]
)

func (obj *Object) UpdateDataElevator() *ElevatorUpdateData {
	return (*ElevatorUpdateData)(obj.UpdateData)
}

func (obj *Object) UpdateDataElevatorShaft() *ElevatorShaftUpdateData {
	return (*ElevatorShaftUpdateData)(obj.UpdateData)
}

// ElevatorLinkFor returns the native link associated with the exact update
// data pointer cached by the caller. Both ElevatorUpdate and
// ElevatorShaftUpdate use the PE32 pointer slot at byte offset 4.
func (obj *Object) ElevatorLinkFor(data unsafe.Pointer) *Object {
	if obj == nil || data == nil || obj.serverHandle == 0 {
		return nil
	}
	ext := obj.GetExt()
	if ext.elevatorUpdateData != data {
		return nil
	}
	return ext.elevatorLink
}

// SetElevatorLinkFor associates a native link with an exact update-data
// pointer and keeps the original PE32 pointer slot zero on every architecture.
func (obj *Object) SetElevatorLinkFor(data unsafe.Pointer, link *Object) {
	if data != nil {
		*(*uint32)(unsafe.Add(data, unsafe.Offsetof(ElevatorUpdateData{}.ShaftPointerPE32))) = 0
	}
	if obj == nil || obj.serverHandle == 0 {
		return
	}
	ext := obj.SetExt()
	ext.elevatorUpdateData = data
	ext.elevatorLink = link
}

func (obj *Object) ElevatorLink() *Object {
	if obj == nil {
		return nil
	}
	return obj.ElevatorLinkFor(obj.UpdateData)
}

func (obj *Object) SetElevatorLink(link *Object) {
	if obj == nil {
		return
	}
	obj.SetElevatorLinkFor(obj.UpdateData, link)
}
