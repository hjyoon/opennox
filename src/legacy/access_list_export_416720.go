package legacy

/*
#include "GAME1.h"
typedef const char nox_access_serial_char;
*/
import "C"
import "unsafe"

//export nox_access_native_head_416720
func nox_access_native_head_416720(banned C.int) unsafe.Pointer {
	return accessListNativeDefaultHead416720(banned != 0)
}

//export nox_access_allowed_name_4168E0
func nox_access_allowed_name_4168E0(entry *C.nox_access_allowed_entry_t) *C.wchar2_t {
	if entry == nil {
		return nil
	}
	return &entry.name[0]
}

//export nox_access_banned_name_416900
func nox_access_banned_name_416900(entry *C.nox_access_banned_entry_t) *C.wchar2_t {
	if entry == nil {
		return nil
	}
	return &entry.name[0]
}

//export nox_access_banned_serial_416900
func nox_access_banned_serial_416900(entry *C.nox_access_banned_entry_t) *C.char {
	if entry == nil {
		return nil
	}
	return &entry.serial[0]
}

//export sub_416720
func sub_416720() { processBanExpirations_416720() }

//export sub_416770
func sub_416770(minutes C.int, name *C.wchar2_t, serial *C.nox_access_serial_char) *C.int {
	return (*C.int)(addServerBan_416770(int32(minutes), unsafe.Pointer(name), unsafe.Pointer(serial)))
}

//export sub_416820
func sub_416820(index C.int) { removeBannedUserAt_416820(int32(index)) }

//export sub_416860
func sub_416860(index C.int) *C.int { return (*C.int)(removeAllowedUserAt_416860(int32(index))) }

//export sub_4168A0
func sub_4168A0(name *C.wchar2_t) *C.int {
	return (*C.int)(addAllowedUser_4168A0(unsafe.Pointer(name)))
}

//export sub_4168E0
func sub_4168E0() *C.nox_access_allowed_entry_t {
	return (*C.nox_access_allowed_entry_t)(firstAllowedUser_4168E0())
}

//export sub_4168F0
func sub_4168F0(p *C.nox_access_allowed_entry_t) *C.nox_access_allowed_entry_t {
	return (*C.nox_access_allowed_entry_t)(nextAllowedUser_4168F0(unsafe.Pointer(p)))
}

//export sub_416900
func sub_416900() *C.nox_access_banned_entry_t {
	return (*C.nox_access_banned_entry_t)(firstBannedUser_416900())
}

//export sub_416910
func sub_416910(p *C.nox_access_banned_entry_t) *C.nox_access_banned_entry_t {
	return (*C.nox_access_banned_entry_t)(nextBannedUser_416910(unsafe.Pointer(p)))
}

//export sub_416920
func sub_416920() C.int { return C.int(loadServerAccessLists_416920()) }

//export sub_416950
func sub_416950() *C.int { return (*C.int)(saveAndReleaseServerAccessLists_416950()) }
