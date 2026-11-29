package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type mapAngleRemap struct {
	index, original uint32
	next            *mapAngleRemap
}

var mapAngleRemapHead *mapAngleRemap

func addMapAngleRemap(index, original uint32) *mapAngleRemap {
	ptr, _ := alloc.Calloc(1, unsafe.Sizeof(mapAngleRemap{}))
	if ptr == nil {
		return nil
	}
	p := (*mapAngleRemap)(ptr)
	*p = mapAngleRemap{index: index, original: original, next: mapAngleRemapHead}
	mapAngleRemapHead = p
	return p
}

func clearMapAngleRemaps() *mapAngleRemap {
	head := mapAngleRemapHead
	for p := head; p != nil; {
		next := p.next
		alloc.Free(p)
		p = next
	}
	mapAngleRemapHead = nil
	return head
}
