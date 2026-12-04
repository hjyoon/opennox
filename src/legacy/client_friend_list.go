package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type clientFriendNode struct {
	netCode uint32            // PE32 +0x00. Written by 00495A06.
	next    *clientFriendNode // PE32 +0x04. Written by 00495A0E.
}

const clientFriendCapacity = 128 // GAME.EXE 00495980 allocates this many entries.

var (
	_                       = [1]struct{}{}[unsafe.Offsetof(clientFriendNode{}.next)-unsafe.Sizeof(uintptr(0))]
	_                       = [1]struct{}{}[unsafe.Sizeof(clientFriendNode{})-2*unsafe.Sizeof(uintptr(0))]
	clientFriendPool_6FA428 *alloc.Class
	clientFriendHead_6FA42C *clientFriendNode
)

func InitClientFriendList_495980() int {
	clientFriendPool_6FA428 = alloc.NewClass("FriendListClass", unsafe.Sizeof(clientFriendNode{}), clientFriendCapacity)
	return bool2int(clientFriendPool_6FA428 != nil)
}

func ResetClientFriendList_4959B0() {
	clientFriendPool_6FA428.FreeAllObjects()
	clientFriendHead_6FA42C = nil
}

func FreeClientFriendList_4959D0() {
	clientFriendPool_6FA428.Free()
	clientFriendPool_6FA428 = nil
	clientFriendHead_6FA42C = nil
}

func AddClientFriend_4959F0(netCode uint32) unsafe.Pointer {
	node := (*clientFriendNode)(clientFriendPool_6FA428.NewObject())
	if node == nil {
		return nil
	}
	node.netCode, node.next = netCode, clientFriendHead_6FA42C
	clientFriendHead_6FA42C = node
	return unsafe.Pointer(&node.netCode)
}

func RemoveClientFriend_495A20(netCode uint32) {
	for link := &clientFriendHead_6FA42C; *link != nil; link = &(*link).next {
		node := *link
		if node.netCode == netCode {
			*link = node.next
			clientFriendPool_6FA428.FreeObjectFirst(unsafe.Pointer(node))
			return
		}
	}
}

func ClientFriendListed_495A80(netCode uint32) int {
	for node := clientFriendHead_6FA42C; node != nil; node = node.next {
		if node.netCode == netCode {
			return 1
		}
	}
	return 0
}
