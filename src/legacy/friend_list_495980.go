package legacy

/*
#include "GAME2_3.h"
#include "common/alloc/classes/alloc_class.h"

*/
import "C"

//export nox_xxx_allocClassListFriends_495980
func nox_xxx_allocClassListFriends_495980() C.int {
	return C.int(Nox_xxx_allocClassListFriends_495980())
}

//export sub_4959B0
func sub_4959B0() { Sub_4959B0() }

//export sub_4959D0
func sub_4959D0() C.int {
	Sub_4959D0()
	return 0
}

//export nox_xxx_cliAddObjFriend_4959F0
func nox_xxx_cliAddObjFriend_4959F0(code C.int) *C.uint32_t {
	return (*C.uint32_t)(Nox_xxx_cliAddObjFriend_4959F0(uint32(code)))
}

//export sub_495A20
func sub_495A20(code C.int) { Sub_495A20(uint32(code)) }

//export sub_495A80
func sub_495A80(code C.int) C.int { return C.int(bool2int(clientFriendContains(uint32(code)))) }
