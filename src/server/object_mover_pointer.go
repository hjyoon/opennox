package server

import "unsafe"

//go:nocheckptr
func moverWaypointFromPE32(value uint32) *Waypoint {
	if unsafe.Sizeof(uintptr(0)) != 4 {
		return nil
	}
	return (*Waypoint)(unsafe.Pointer(uintptr(value)))
}

//go:nocheckptr
func moverObjectFromPE32(value uint32) *Object {
	if unsafe.Sizeof(uintptr(0)) != 4 {
		return nil
	}
	return (*Object)(unsafe.Pointer(uintptr(value)))
}
