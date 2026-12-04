package legacy

/*
#include "GAME2_3.h"
#include "common/alloc/classes/alloc_class.h"

*/
import "C"

//export nox_xxx_allocClassListFriends_495980
func nox_xxx_allocClassListFriends_495980() C.int {
	return C.int(InitClientFriendList_495980())
}

//export sub_4959B0
func sub_4959B0() { ResetClientFriendList_4959B0() }

//export sub_4959D0
func sub_4959D0() C.int {
	FreeClientFriendList_4959D0()
	return 0
}

//export nox_xxx_cliAddObjFriend_4959F0
func nox_xxx_cliAddObjFriend_4959F0(netCode C.int) *C.uint32_t {
	return (*C.uint32_t)(AddClientFriend_4959F0(uint32(netCode)))
}

//export sub_495A20
func sub_495A20(netCode C.int) { RemoveClientFriend_495A20(uint32(netCode)) }

//export sub_495A80
func sub_495A80(netCode C.int) C.int { return C.int(ClientFriendListed_495A80(uint32(netCode))) }
