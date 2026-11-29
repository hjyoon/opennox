package legacy

/*
#include "GAME1.h"
#include "GAME1_2.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "client__shell__noxworld.h"
*/
import "C"
import (
	"unsafe"
)

func (s *Nox_gui_server_ent_t) C() *C.nox_gui_server_ent_t {
	return (*C.nox_gui_server_ent_t)(unsafe.Pointer(s))
}

//export nox_client_refreshServerList_4378B0
func nox_client_refreshServerList_4378B0() { Nox_client_refreshServerList_4378B0() }

//export sub_438770_waitList
func sub_438770_waitList() { Sub_438770_waitList() }

//export nox_xxx_createSocketLocal_554B40
func nox_xxx_createSocketLocal_554B40(port uint16) int32 {
	if err := Nox_xxx_createSocketLocal(int(port)); err != nil {
		return int32(-1)
	}
	return int32(0)
}

//export sub_554D10
func sub_554D10() int32 { return int32(Sub_554D10()) }

//export sub_4373A0
func sub_4373A0() { Sub_4373A0() }

func Sub_4A0410(addr string, port int) bool {
	cstr := CString(addr)
	defer StrFree(cstr)
	v := C.sub_4A0410(cstr, C.short(port))
	return v != 0
}

func Sub_43B6D0() int {
	return int(C.sub_43B6D0())
}

func Sub_438770() bool {
	return sub_438770() != 0
}

func Sub_4379C0() {
	sub_4379C0()
}

func Sub_4A0360() {
	sub_4A0360()
}
func Sub_49FFA0(a1 int) {
	sub_49FFA0(C.int(a1))
}
func Sub_437860(a1 int, a2 int) int {
	return int(sub_437860(C.int(a1), C.int(a2)))
}
func Nox_xxx_checkSomeFlagsOnJoin_4899C0(a1 *Nox_gui_server_ent_t) int {
	return int(nox_xxx_checkSomeFlagsOnJoin_4899C0(a1.C()))
}
func Nox_wol_servers_addResult_4A0030(a1 *Nox_gui_server_ent_t) {
	nox_wol_servers_addResult_4A0030(a1.C())
}
func Sub_4375C0(a1 int) {
	sub_4375C0(C.int(a1))
}
