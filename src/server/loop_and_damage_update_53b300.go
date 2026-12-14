package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
)

// LoopAndDamageUpdateData53B300 is the 16-byte record registered at GAME.EXE
// VA 0x5C90C8, PE32 file offset 0x1C90C8.
type LoopAndDamageUpdateData53B300 struct {
	Arguments [3]int32 // PE32 +0x00, +0x04 and +0x08. Parsed at file offset 0x136580.
	_         [4]byte  // PE32 +0x0C. Allocation tail beyond the parser output.
}

var _ = [1]struct{}{}[16-unsafe.Sizeof(LoopAndDamageUpdateData53B300{})]

// LoopAndDamageUpdate53B300 follows GAME.EXE 0053B300. The callback's byte
// return value is ignored by object-update dispatch; only ObjFlags changes.
//
//go:noinline
func LoopAndDamageUpdate53B300(obj *Object) {
	const (
		loopDisabled = object.Flags(0x1000000)
		loopActive   = object.Flags(0x40)
	)
	if obj.ObjFlags&loopDisabled != 0 {
		obj.ObjFlags &^= loopActive
	} else {
		obj.ObjFlags |= loopActive
	}
}
