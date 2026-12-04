package legacy

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type accessListNode416720 struct {
	Next     *accessListNode416720 // PE32 +0x00. Next link read by GAME.EXE 00425944.
	Prev     *accessListNode416720 // PE32 +0x04. Previous link initialized by 00425766.
	Sentinel *accessListNode416720 // PE32 +0x08. Self-link marks a list head at 0042594A.
}
type accessAllowed416720 struct {
	List accessListNode416720
	Name [26]uint16 // PE32 +0x0C. UTF-16 name copied when the entry is added.
}
type accessBanned416720 struct {
	List            accessListNode416720
	Name            [26]uint16 // PE32 +0x0C. UTF-16 name copied when the entry is added.
	ExpiresAtMillis uint64     // PE32 +0x40. Deadline read by 00416738 and 00416742.
	Serial          [24]byte   // PE32 +0x48. Client serial stored by 004167B2 and 004167B9.
}

var (
	accessListNativeOwnersOnce416720 sync.Once
	accessListHeads416720, _         = alloc.New([2]accessListNode416720{})
	accessListRefreshUI416720        func()
)

func accessListNativeDefaultHead416720(banned bool) unsafe.Pointer {
	accessListNativeOwnersOnce416720.Do(func() {
		for i := range accessListHeads416720 {
			accessListNativeClear416720(&accessListHeads416720[i])
		}
	})
	if banned {
		return unsafe.Pointer(&accessListHeads416720[1])
	}
	return unsafe.Pointer(&accessListHeads416720[0])
}

// GAME.EXE 00416934 passes this path to the access-list loader.
func serverAccessListPath_594408() unsafe.Pointer {
	return memmap.PtrSizeOff(0x587000, 54280, 4)
}

// Diagnostic heads are actual native objects, never four-byte PE cells. All
// hooks are serial/LIFO test seams; nil selects existing production owners.
type accessListNativeHooks416720 struct {
	Allowed, Banned *accessListNode416720
	Allocate        func(uintptr) unsafe.Pointer
	Free            func(unsafe.Pointer)
	Clock           func() uint32
	Refresh         func() unsafe.Pointer
	Load            func(unsafe.Pointer) int32
	Save            func(string)
}
type accessListNativeFrame416720 struct {
	Hooks    *accessListNativeHooks416720
	Previous *accessListNativeFrame416720
}

var accessListNativeTop416720 *accessListNativeFrame416720

func accessListNativeCurrent416720() *accessListNativeHooks416720 {
	if accessListNativeTop416720 == nil {
		return nil
	}
	return accessListNativeTop416720.Hooks
}
func pushAccessListNativeHooks416720(h *accessListNativeHooks416720) func() {
	f := &accessListNativeFrame416720{h, accessListNativeTop416720}
	accessListNativeTop416720 = f
	return func() {
		if accessListNativeTop416720 != f {
			panic("access-list observer pop order")
		}
		accessListNativeTop416720 = f.Previous
	}
}
func accessListNativeHead416720(banned bool) *accessListNode416720 {
	if h := accessListNativeCurrent416720(); h != nil {
		if banned && h.Banned != nil {
			return h.Banned
		}
		if !banned && h.Allowed != nil {
			return h.Allowed
		}
	}
	return (*accessListNode416720)(accessListNativeDefaultHead416720(banned))
}
func accessListNativeClear416720(n *accessListNode416720) { n.Next = n; n.Prev = n; n.Sentinel = n }
func accessListNativeInit416720(n *accessListNode416720)  { n.Next = n; n.Prev = n; n.Sentinel = nil }
func accessListNativeNext416720(n *accessListNode416720) *accessListNode416720 {
	if n == nil {
		return nil
	}
	next := n.Next
	if next != nil && next == next.Sentinel {
		return nil
	}
	return next
}
func accessListNativeAppend416720(head, n *accessListNode416720) {
	if head == nil || n == nil {
		panic("access-list append nil")
	}
	previous := head.Prev
	n.Next = head
	n.Prev = previous
	head.Prev = n
	if previous != nil {
		previous.Next = n
	}
}
func accessListNativeRemove416720(n *accessListNode416720) {
	if n == nil || n.Next == nil || n.Prev == nil {
		return
	}
	n.Prev.Next = n.Next
	n.Next.Prev = n.Prev
	n.Next = n
	n.Prev = n
}
func accessListNativeAlloc416720(size uintptr) unsafe.Pointer {
	if h := accessListNativeCurrent416720(); h != nil && h.Allocate != nil {
		return h.Allocate(size)
	}
	ptr, _ := alloc.Calloc(1, size)
	return ptr
}
func accessListNativeFree416720(p unsafe.Pointer) {
	if h := accessListNativeCurrent416720(); h != nil && h.Free != nil {
		h.Free(p)
		runtime.KeepAlive(p)
		return
	}
	alloc.FreeWithCRT(p)
}
func accessListNativeClock416720() uint32 {
	if h := accessListNativeCurrent416720(); h != nil && h.Clock != nil {
		return h.Clock()
	}
	return uint32(PlatformTicks())
}
func accessListNativeRefresh416720() unsafe.Pointer {
	if h := accessListNativeCurrent416720(); h != nil && h.Refresh != nil {
		return h.Refresh()
	}
	if accessListRefreshUI416720 != nil {
		accessListRefreshUI416720()
	}
	return nil
}
func accessListNativeCopyName416720(dst unsafe.Pointer, src unsafe.Pointer) {
	// The original copy expects a terminated name fitting in 26 UTF-16 code units.
	for i := uintptr(0); ; i += 2 {
		v := *(*uint16)(unsafe.Add(src, i))
		*(*uint16)(unsafe.Add(dst, i)) = v
		if v == 0 {
			break
		}
	}
	runtime.KeepAlive(src)
}
func processBanExpirations_416720() {
	index := int32(0)
	for n := firstBannedUser_416900(); n != nil; {
		next := nextBannedUser_416910(n) // Cache before expiry read/clock/removal.
		expires := (*accessBanned416720)(n).ExpiresAtMillis
		if expires != 0 && uint64(accessListNativeClock416720()) > expires {
			removeBannedUserAt_416820(index)
		}
		index++
		n = next
	}
}
func addServerBan_416770(durationMinutes int32, nameUTF16, serialCString unsafe.Pointer) unsafe.Pointer {
	head := accessListNativeHead416720(true)
	p := accessListNativeAlloc416720(unsafe.Sizeof(accessBanned416720{}))
	if p == nil {
		return nil
	}
	n := (*accessBanned416720)(p)
	accessListNativeInit416720(&n.List)
	accessListNativeCopyName416720(unsafe.Pointer(&n.Name[0]), nameUTF16)
	if serialCString != nil {
		ended := false
		for i := 0; i < 23; i++ {
			var b byte
			if !ended {
				b = *(*byte)(unsafe.Add(serialCString, i))
				ended = b == 0
			}
			n.Serial[i] = b
		}
		n.Serial[23] = 0
	} else {
		n.Serial[0] = 0
	}
	accessListNativeAppend416720(head, &n.List)
	if durationMinutes != 0 {
		n.ExpiresAtMillis = 60000*uint64(durationMinutes) + uint64(accessListNativeClock416720())
	} else {
		n.ExpiresAtMillis = 0
	}
	result := accessListNativeRefresh416720()
	runtime.KeepAlive(nameUTF16)
	runtime.KeepAlive(serialCString)
	return result
}
func removeBannedUserAt_416820(index int32) {
	n := firstBannedUser_416900()
	if n == nil {
		return
	}
	for index != 0 {
		index--
		n = nextBannedUser_416910(n)
		if n == nil {
			return
		}
	}
	accessListNativeRemove416720((*accessListNode416720)(n))
	accessListNativeFree416720(n)
}
func removeAllowedUserAt_416860(index int32) unsafe.Pointer {
	result := firstAllowedUser_4168E0()
	n := result
	if n != nil {
		for index != 0 {
			index--
			result = nextAllowedUser_4168F0(n)
			n = result
			if n == nil {
				return nil
			}
		}
		accessListNativeRemove416720((*accessListNode416720)(n))
		accessListNativeFree416720(n)
	}
	// The old C returns the removed (freed) pointer. Opaque identity only;
	// callers/tests must never dereference it after Free.
	return result
}
func addAllowedUser_4168A0(nameUTF16 unsafe.Pointer) unsafe.Pointer {
	head := accessListNativeHead416720(false)
	p := accessListNativeAlloc416720(unsafe.Sizeof(accessAllowed416720{}))
	if p == nil {
		return nil
	}
	n := (*accessAllowed416720)(p)
	accessListNativeInit416720(&n.List)
	accessListNativeCopyName416720(unsafe.Pointer(&n.Name[0]), nameUTF16)
	accessListNativeAppend416720(head, &n.List)
	result := accessListNativeRefresh416720()
	runtime.KeepAlive(nameUTF16)
	return result
}
func firstAllowedUser_4168E0() unsafe.Pointer {
	return unsafe.Pointer(accessListNativeNext416720(accessListNativeHead416720(false)))
}
func nextAllowedUser_4168F0(p unsafe.Pointer) unsafe.Pointer {
	// The list link is the first field of each entry.
	n := accessListNativeNext416720((*accessListNode416720)(p))
	runtime.KeepAlive(p)
	return unsafe.Pointer(n)
}
func firstBannedUser_416900() unsafe.Pointer {
	return unsafe.Pointer(accessListNativeNext416720(accessListNativeHead416720(true)))
}
func nextBannedUser_416910(p unsafe.Pointer) unsafe.Pointer {
	n := accessListNativeNext416720((*accessListNode416720)(p))
	runtime.KeepAlive(p)
	return unsafe.Pointer(n)
}
func loadServerAccessLists_416920() int32 {
	allowed, banned := accessListNativeHead416720(false), accessListNativeHead416720(true)
	accessListNativeClear416720(allowed)
	accessListNativeClear416720(banned)
	path := serverAccessListPath_594408()
	if h := accessListNativeCurrent416720(); h != nil && h.Load != nil {
		return h.Load(path)
	}
	if loadAccessList4E41B0(GoStringP(path)) {
		return 1
	}
	return 0
}
func saveAndReleaseServerAccessLists_416950() unsafe.Pointer {
	if h := accessListNativeCurrent416720(); h != nil && h.Save != nil {
		h.Save("ban.txt")
	} else {
		saveAccessList4E43F0("ban.txt")
	}
	for n := firstAllowedUser_4168E0(); n != nil; {
		next := nextAllowedUser_4168F0(n)
		accessListNativeRemove416720((*accessListNode416720)(n))
		accessListNativeFree416720(n)
		n = next
	}
	first := firstBannedUser_416900()
	for n := first; n != nil; {
		next := nextBannedUser_416910(n)
		accessListNativeRemove416720((*accessListNode416720)(n))
		accessListNativeFree416720(n)
		n = next
	}
	return first // Old C's first banned allocation, opaque after Free.
}

func ProcessBanExpirations_416720()           { processBanExpirations_416720() }
func LoadServerAccessLists_416920()           { loadServerAccessLists_416920() }
func SaveAndReleaseServerAccessLists_416950() { saveAndReleaseServerAccessLists_416950() }

func Nox_server_accessAllowedFirst_4168E0() unsafe.Pointer {
	return firstAllowedUser_4168E0()
}

func Nox_server_accessAllowedNext_4168F0(entry unsafe.Pointer) unsafe.Pointer {
	return nextAllowedUser_4168F0(entry)
}

func Nox_server_accessBannedFirst_416900() unsafe.Pointer {
	return firstBannedUser_416900()
}

func Nox_server_accessBannedNext_416910(entry unsafe.Pointer) unsafe.Pointer {
	return nextBannedUser_416910(entry)
}

func Nox_server_accessAllowedName_4168E0(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	return GoWStringP(unsafe.Pointer(&(*accessAllowed416720)(p).Name[0]))
}

func Nox_server_accessBannedName_416900(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	return GoWStringP(unsafe.Pointer(&(*accessBanned416720)(p).Name[0]))
}

func Nox_server_accessBannedSerial_416900(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	return GoStringP(unsafe.Pointer(&(*accessBanned416720)(p).Serial[0]))
}
