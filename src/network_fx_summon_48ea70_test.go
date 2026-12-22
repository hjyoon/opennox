package opennox

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestHandleSummonFXNative48EA70HighAddress(t *testing.T) {
	parent := &client.Drawable{}
	child := &client.Drawable{}
	if unsafe.Sizeof(uintptr(0)) == 8 && (uintptr(unsafe.Pointer(parent)) <= uintptr(^uint32(0)) || uintptr(unsafe.Pointer(child)) <= uintptr(^uint32(0))) {
		t.Skipf("allocator returned a low drawable address: parent=%p child=%p", parent, child)
	}
	packet := []byte{
		byte(netmsg.MSG_FX_SUMMON),
		0x34, 0x12, 0x78, 0x56,
		0xcd, 0xab,
		0x57, 0x13,
		0x21,
		0x68, 0x24,
	}
	got := handleSummonFXNative48EA70(packet, summonFXHooks48EA70{
		connected: func() bool { return true },
		typeID: func(name string) int {
			if name != "SummonEffect" {
				t.Fatalf("type name = %q", name)
			}
			return 77
		},
		spawnParent: func(typ int, pos image.Point) *client.Drawable {
			if typ != 77 || pos != image.Pt(0x1234, 0x5678) {
				t.Fatalf("parent spawn = %d at %v", typ, pos)
			}
			parent.TypeIDVal = uint32(typ)
			parent.WorldPosition = pos
			clear(packet[5:])
			return parent
		},
		newChild: func(typ int) *client.Drawable {
			if typ != 0x1357 {
				t.Fatalf("child type = %#x", typ)
			}
			copy(packet[1:5], []byte{0x44, 0x33, 0x66, 0x55})
			return child
		},
		direction: func(v byte) byte {
			if v != 0x21 {
				t.Fatalf("direction input = %#x", v)
			}
			return 6
		},
		frame: func() uint32 { return 9001 },
	})
	state := parent.UnionSummon()
	if got != 12 || state.Child != child || state.Lifetime != 0x2468 || state.ID != 0xabcd || parent.AnimationStartFrame != 9001 {
		t.Fatalf("summon result=%d state=%+v animStart=%d", got, state, parent.AnimationStartFrame)
	}
	if child.WorldPosition != image.Pt(0x3344, 0x5566) || child.AnimationDirection != 6 || child.AnimationState != 8 {
		t.Fatalf("child state = pos:%v dir:%d anim:%d", child.WorldPosition, child.AnimationDirection, child.AnimationState)
	}
}

func TestHandleSummonCancelFXNative48EA70HighAddress(t *testing.T) {
	decoy := &client.Drawable{TypeIDVal: 77}
	decoy.UnionSummon().ID = 0x1111
	parent := &client.Drawable{TypeIDVal: 77, WorldPosition: image.Pt(44, 55)}
	child := &client.Drawable{}
	parent.UnionSummon().ID = 0xabcd
	parent.UnionSummon().Child = child
	decoy.NextDrawable = parent
	typeCache := memmap.PtrUint32(0x5D4594, 0x715164-0x5D4594)
	oldType := *typeCache
	t.Cleanup(func() { *typeCache = oldType })
	*typeCache = 0
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(child)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low child address: %p", child)
	}
	var spark image.Point
	var deletedChild, deletedParent *client.Drawable
	packet := []byte{byte(netmsg.MSG_FX_SUMMON_CANCEL), 0xcd, 0xab}
	got := handleSummonCancelFXNative48EA70(packet, func() bool { return true }, legacy.SummonCancelHooks4B7EE0{
		TypeID: func(name string) uint32 {
			switch name {
			case "SummonEffect":
				return 77
			case "BlueSpark":
				return 47
			default:
				t.Fatalf("type name = %q", name)
				return 0
			}
		},
		First:        func() *client.Drawable { return decoy },
		PointSpark:   func(_ uint32, pos image.Point) { spark = pos },
		DeleteChild:  func(dr *client.Drawable) { deletedChild = dr },
		DeleteParent: func(dr *client.Drawable) { deletedParent = dr },
	})
	if got != 3 || spark != image.Pt(44, 55) || deletedChild != child || deletedParent != parent || parent.UnionSummon().Child != child {
		t.Fatalf("cancel result=%d spark=%v child=%p parent=%p remaining=%p", got, spark, deletedChild, deletedParent, parent.UnionSummon().Child)
	}
}

func TestHandleSummonFXNative48EA70Guards(t *testing.T) {
	if got := handleSummonFXNative48EA70(make([]byte, 11), summonFXHooks48EA70{}); got != -1 {
		t.Fatalf("short summon consumed %d", got)
	}
	if got := handleSummonCancelFXNative48EA70(make([]byte, 2), nil, legacy.SummonCancelHooks4B7EE0{}); got != -1 {
		t.Fatalf("short cancel consumed %d", got)
	}
	if got := handleSummonFXNative48EA70(make([]byte, 12), summonFXHooks48EA70{connected: func() bool { return false }}); got != 12 {
		t.Fatalf("disconnected summon consumed %d", got)
	}
	if got := handleSummonCancelFXNative48EA70(make([]byte, 3), func() bool { return false }, legacy.SummonCancelHooks4B7EE0{}); got != 3 {
		t.Fatalf("disconnected cancel consumed %d", got)
	}
}
