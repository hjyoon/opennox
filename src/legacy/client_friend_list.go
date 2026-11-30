package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type clientFriendNode struct {
	code uint32
	next *clientFriendNode
}

var (
	_                = [1]struct{}{}[unsafe.Offsetof(clientFriendNode{}.next)-unsafe.Sizeof(uintptr(0))]
	_                = [1]struct{}{}[unsafe.Sizeof(clientFriendNode{})-2*unsafe.Sizeof(uintptr(0))]
	clientFriendPool *alloc.Class
	clientFriendHead *clientFriendNode
)

func Nox_xxx_allocClassListFriends_495980() int {
	clientFriendPool = alloc.NewClass("FriendListClass", unsafe.Sizeof(clientFriendNode{}), 128)
	return bool2int(clientFriendPool != nil)
}

func Sub_4959B0() {
	clientFriendPool.FreeAllObjects()
	clientFriendHead = nil
}

func Sub_4959D0() {
	clientFriendPool.Free()
	clientFriendPool = nil
	clientFriendHead = nil
}

func Nox_xxx_cliAddObjFriend_4959F0(netCode uint32) unsafe.Pointer {
	node := (*clientFriendNode)(clientFriendPool.NewObject())
	if node == nil {
		return nil
	}
	node.code, node.next = netCode, clientFriendHead
	clientFriendHead = node
	return unsafe.Pointer(&node.code)
}

func Sub_495A20(netCode uint32) {
	for link := &clientFriendHead; *link != nil; link = &(*link).next {
		node := *link
		if node.code == netCode {
			*link = node.next
			clientFriendPool.FreeObjectFirst(unsafe.Pointer(node))
			return
		}
	}
}

func clientFriendContains(netCode uint32) bool {
	for node := clientFriendHead; node != nil; node = node.next {
		if node.code == netCode {
			return true
		}
	}
	return false
}

func friendListHead495980() unsafe.Pointer {
	return unsafe.Pointer(clientFriendHead)
}

func Sub_495A80(netCode uint32) int { return bool2int(clientFriendContains(netCode)) }
